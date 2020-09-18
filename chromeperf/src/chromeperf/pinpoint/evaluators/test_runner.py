# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import dataclasses
import itertools
import json
import logging
import typing

from google.cloud import datastore
from google.protobuf import any_pb2
from google.protobuf import json_format

from chromeperf.engine import combinators
from chromeperf.engine import evaluator
from chromeperf.engine import predicates
from chromeperf.pinpoint import find_isolate_task_payload_pb2
from chromeperf.pinpoint import test_runner_payload_pb2
from chromeperf.pinpoint import change_pb2
from chromeperf.pinpoint.actions import tests
from chromeperf.pinpoint.actions import updates
from chromeperf.pinpoint.evaluators import isolate_finder
from chromeperf.pinpoint.models import task as task_module
from chromeperf.services import request
from chromeperf.services import swarming

# FIXME: Make this an environment variable, or an input.
_TESTER_SERVICE_ACCOUNT = (
    'chrome-tester@chops-service-accounts.iam.gserviceaccount.com')


def _swarming_tags_from_job(job) -> dict:
    return {
        'pinpoint_job_id': job.job_id,
        'url': job.url,
        'comparison_mode': job.comparison_mode,
        'pinpoint_task_kind': 'test',
        'pinpoint_user': job.user,
    }


@dataclasses.dataclass
class ScheduleTestAction(task_module.PayloadUnpackingMixin,
                         updates.ErrorAppendingMixin):
    job: typing.Any
    task: task_module.Task
    datastore_client: datastore.Client

    def __str__(self):
        return 'ScheduleTestAction(job = %s, task = %s)' % (self.job.job_id,
                                                            self.task.id)

    @updates.log_transition_failures
    def __call__(self, _):
        logging.debug('Scheduling a Swarming task to run a test.')
        task_payload = self.unpack(test_runner_payload_pb2.TestRunnerPayload,
                                   self.task.payload)
        # TODO: Figure out whether we can just turn the proto to json directly.
        swarming_request_body = json_format.MessageToDict(
            task_payload.output.swarming_request)

        # Ensure that this thread/process/handler is the first to mark this task
        # 'ongoing'. Only proceed in scheduling a Swarming request if we're the
        # first one to do so.
        updates.update_task(self.datastore_client,
                            self.job,
                            self.task.id,
                            new_state='ongoing',
                            payload=self.task.payload)

        # At this point we know we were successful in transitioning to
        # 'ongoing'.
        try:
            response = swarming.Swarming(
                task_payload.input.swarming_server).Tasks().New(
                    swarming_request_body)
            task_payload.output.swarming_response.task_id = response.get(
                'task_id')
            task_payload.output.tries += 1
        except request.RequestError as e:
            return self.update_task_with_error(
                datastore_client=self.datastore_client,
                job=self.job,
                task=self.task,
                payload=task_payload,
                reason=type(e).__name__,
                message=f'Encountered failure in swarming request: {e}',
            )

        # Update the payload with the task id from the Swarming request. Note
        # that this could also fail to commit.
        self.task.payload.Pack(task_payload)
        return updates.update_task(
            self.datastore_client,
            self.job,
            self.task.id,
            payload=self.task.payload,
        )


@dataclasses.dataclass
class PollSwarmingTaskAction(task_module.PayloadUnpackingMixin,
                             updates.ErrorAppendingMixin):
    job: typing.Any
    task: task_module.Task
    datastore_client: datastore.Client

    def __str__(self):
        return 'PollSwarmingTaskAction(job = %s, task = %s)' % (
            self.job.job_id, self.task.id)

    @updates.log_transition_failures
    def __call__(self, _):
        task_payload = self.unpack(
            test_runner_payload_pb2.TestRunnerPayload,
            self.task.payload,
        )
        swarming_task = swarming.Swarming(
            task_payload.input.swarming_server).Task(
                task_payload.output.swarming_response.task_id)
        result = swarming_task.Result()
        required_keys = {'bot_id', 'state', 'failure'}
        missing_required_keys = required_keys - set(result.keys())
        if missing_required_keys:
            return self.update_task_with_error(
                datastore_client=self.datastore_client,
                job=self.job,
                task=self.task,
                payload=task_payload,
                reason='MissingRequiredKeys',
                message=(f'Missing required keys from Swarming response = '
                         f'{missing_required_keys}.'),
            )

        task_payload.output.swarming_response.bot_id = result.get('bot_id')
        task_payload.output.swarming_response.state = result.get('state')
        task_payload.output.swarming_response.failure = result.get(
            'failure', False)
        swarming_task_state = result.get('state')
        if swarming_task_state in {'PENDING', 'RUNNING'}:
            # Commit the task payload still.
            self.task.payload.Pack(task_payload)
            return task_module.update_task(
                datastore_client=self.datastore_client,
                job=self.job,
                task_id=self.task.id,
                payload=self.task.payload)

        if swarming_task_state == 'EXPIRED':
            # TODO(dberris): Do a retry, reset the payload and run an
            # "initiate"?
            return self.update_task_with_error(
                datastore_client=self.datastore_client,
                job=self.job,
                task=self.task,
                payload=task_payload,
                reason='SwarmingExpired',
                message=
                f'Task {task_payload.output.swarming_response.task_id} expired'
            )

        if swarming_task_state != 'COMPLETED':
            return self.update_task_with_error(
                datastore_client=self.datastore_client,
                job=self.job,
                task=self.task,
                payload=task_payload,
                reason='SwarmingFailed',
                message=f'Task state is not "COMPLETED"; response={result}',
            )

        task_payload.output.task_output.isolate_server = result.get(
            'outputs_ref', {}).get('isolatedserver')
        task_payload.output.task_output.isolate_hash = result.get(
            'outputs_ref', {}).get('isolated')

        if result.get('failure', False):
            return self.update_task_with_error(
                datastore_client=self.datastore_client,
                job=self.job,
                task=self.task,
                payload=task_payload,
                reason='RunTestFailed',
                message=
                (f'Running the test failed, see isolate output: '
                 f'https://{task_payload.output.task_output.isolate_server}/'
                 f'browse?digest={task_payload.output.task_output.isolate_hash}'
                 ),
            )

        self.task.payload.Pack(task_payload)
        return updates.update_task(
            datastore_client=self.datastore_client,
            job=self.job,
            task_id=self.task.id,
            new_state='completed',
            payload=self.task.payload,
        )


# Everything after this point aims to define an evaluator for the 'run_test'
# tasks.
@dataclasses.dataclass
class InitiateEvaluator(task_module.PayloadUnpackingMixin):
    job: typing.Any
    datastore_client: datastore.Client

    def __call__(self, task, event, context):
        # Outline:
        #   - Check dependencies to see if they're 'completed', looking for:
        #     - Isolate server
        #     - Isolate hash
        dep_map = {}
        for dep in task.dependencies:
            dep_task_context = context.get(dep)
            if not dep_task_context:
                raise task_module.FatalError(
                    f'Missing dependency "{dep}" for task "{task.id}"')
            dep_map[dep] = dep_task_context

        if not dep_map:
            logging.error(
                'No dependencies for "run_test" task, unlikely to proceed; task = %s',
                task)
            raise task_module.FatalError(
                f'No dependencies for task {task.id}, this task '
                f'is unlikely to complete.')

        dep_context = None
        if len(dep_map) > 1:
            # TODO(dberris): Figure out whether it's a valid use-case to have multiple
            # isolate inputs to Swarming.
            logging.error(('Found multiple dependencies for run_test; '
                           'picking a random input; task = %s'), task)
        dep_context = list(itertools.islice(dep_map.values(), 1))[0]

        if dep_context.state == 'failed':
            return [
                tests.MarkTestFailedAction(
                    datastore_client=self.datastore_client,
                    job=self.job,
                    task=task,
                    reason='BuildIsolateNotFound',
                    message=('The build task this depends on failed, '
                             'so we cannot proceed to running the tests.'))
            ]

        if dep_context.state == 'completed':
            task_payload = self.unpack(
                test_runner_payload_pb2.TestRunnerPayload, task.payload)
            dep_payload = self.unpack(
                find_isolate_task_payload_pb2.FindIsolateTaskPayload,
                dep_context.payload,
            )
            for tag in ('%s:%s' % (k, v)
                        for k, v in _swarming_tags_from_job(self.job).items()):
                task_payload.output.swarming_request.tags.append(tag)
            task_payload.output.swarming_request.pubsub_auth_token = 'UNUSED'
            task_payload.output.swarming_request.pubsub_topic = (
                'projects/chromeperf/topics/pinpoint-swarming-updates')
            task_payload.output.swarming_request.pubsub_userdata = json.dumps({
                'job_id':
                self.job.job_id,
                'task': {
                    'type': 'run_test',
                    'id': task.id,
                },
            })
            task_payload.output.swarming_request.name = 'Pinpoint job'
            task_payload.output.swarming_request.user = 'Pinpoint'
            task_payload.output.swarming_request.priority = '100'
            task_payload.output.swarming_request.task_slices.append(
                test_runner_payload_pb2.TestRunnerPayload.Output.
                SwarmingRequest.TaskSlice(
                    properties=test_runner_payload_pb2.TestRunnerPayload.
                    Output.SwarmingRequest.TaskSlice.Properties(
                        inputs_ref=test_runner_payload_pb2.TestRunnerPayload.
                        Output.SwarmingRequest.TaskSlice.Properties.InputsRef(
                            isolate_server=dep_payload.isolate_server,
                            isolate_hash=dep_payload.isolate_hash,
                        ),
                        extra_args=task_payload.input.extra_args,
                        dimensions=task_payload.input.dimensions,
                        execution_timeout_secs=(
                            task_payload.input.execution_timeout_secs
                            or '2700'),
                        io_timeout_secs=(task_payload.input.io_timeout_secs
                                         or '2700'),
                    ),
                    expiration_secs=(task_payload.input.expiration_secs
                                     or '86400'),
                ))
            task.payload.Pack(task_payload)
            return [
                ScheduleTestAction(
                    job=self.job,
                    task=task,
                    datastore_client=self.datastore_client,
                )
            ]

        if dep_context.state in {'pending', 'ongoing'}:
            # Skip pending/ongoing dependencies.
            return

        raise task_module.FatalError(
            f'Unhandled event ({event}) in {type(self).__name__}; '
            f'unlikely to finish!')


@dataclasses.dataclass
class UpdateEvaluator(task_module.PayloadUnpackingMixin):
    job: typing.Any
    datastore_client: datastore.Client

    def __call__(self, task, event, context):
        if not event.target_task or event.target_task != task.id:
            return None

        task_payload = self.unpack(
            test_runner_payload_pb2.TestRunnerPayload,
            task.payload,
        )

        # Check that the task has the required information to poll Swarming. In
        # this handler we're going to look for the 'swarming_task_id' key in
        # the payload.
        # TODO(dberris): Move this out, when we incorporate validation
        # properly.
        if not task_payload.output.swarming_response.task_id:
            return [
                tests.MarkTestFailedAction(
                    job=self.job,
                    task=task,
                    datastore_client=self.datastore_client,
                )
            ]

        return [
            PollSwarmingTaskAction(job=self.job,
                                   task=task,
                                   datastore_client=self.datastore_client)
        ]


class Evaluator(combinators.SequenceEvaluator):
    def __init__(self, job, datastore_client: datastore.Client):
        super(Evaluator, self).__init__(evaluators=(
            combinators.FilteringEvaluator(
                predicate=predicates.All(predicates.TaskTypeEq('run_test'), ),
                delegate=combinators.DispatchByEventTypeEvaluator({
                    'initiate':
                    combinators.FilteringEvaluator(predicate=predicates.Not(
                        predicates.TaskStateIn(
                            {'ongoing', 'failed', 'completed'})),
                                                   delegate=InitiateEvaluator(
                                                       job, datastore_client)),
                    # For updates, we want to ensure that the initiate evaluator
                    # has a chance to run on 'pending' tasks.
                    'update':
                    combinators.SequenceEvaluator([
                        combinators.FilteringEvaluator(
                            predicate=predicates.Not(
                                predicates.TaskStateIn(
                                    {'ongoing', 'failed', 'completed'})),
                            delegate=InitiateEvaluator(job, datastore_client)),
                        combinators.FilteringEvaluator(
                            predicate=predicates.TaskStateIn({'ongoing'}),
                            delegate=UpdateEvaluator(job, datastore_client)),
                    ])
                })),
            combinators.TaskPayloadLiftingEvaluator(),
        ))


def ReportError(task, _, accumulator):
    # TODO(dberris): Factor this out into smaller pieces?
    task_errors = []
    logging.debug('Validating task: %s', task)
    if len(task.dependencies) != 1:
        task_errors.append({
            'cause':
            'DependencyError',
            'message':
            'Task must have exactly 1 dependency; has %s' %
            (len(task.dependencies), )
        })

    if task.status == 'ongoing':
        required_payload_keys = {'swarming_task_id', 'swarming_server'}
        missing_keys = required_payload_keys - (set(task.payload)
                                                & required_payload_keys)
        if missing_keys:
            task_errors.append({
                'cause':
                'MissingRequirements',
                'message':
                'Missing required keys %s in task payload.' % missing_keys
            })
    elif task.status == 'pending' and task.dependencies and all(
            accumulator.get(dep, {}).get('status') == 'completed'
            for dep in task.dependencies):
        required_dependency_keys = {'isolate_server', 'isolate_hash'}
        dependency_keys = set(
            itertools.chain(
                *[accumulator.get(dep, []) for dep in task.dependencies]))
        missing_keys = required_dependency_keys - (dependency_keys
                                                   & required_dependency_keys)
        if missing_keys:
            task_errors.append({
                'cause':
                'MissingDependencyInputs',
                'message':
                'Missing keys from dependency payload: %s' % (missing_keys, )
            })

    if task_errors:
        accumulator.update({task.id: {'errors': task_errors}})


class Validator(combinators.FilteringEvaluator):
    def __init__(self):
        super(Validator,
              self).__init__(predicate=predicates.TaskTypeEq('run_test'),
                             delegate=ReportError)


def TestSerializer(task, _, accumulator):
    results = accumulator.setdefault(task.id, {})
    results.update({
        'completed':
        task.status in {'completed', 'failed', 'cancelled'},
        'exception':
        ','.join(e.get('reason') for e in task.payload.get('errors', []))
        or None,
        'details': []
    })

    swarming_task_result = task.payload.get('swarming_task_result', {})
    swarming_server = task.payload.get('swarming_server')
    bot_id = swarming_task_result.get('bot_id')
    if bot_id:
        results['details'].append({
            'key': 'bot',
            'value': bot_id,
            'url': swarming_server + '/bot?id=' + bot_id
        })
    task_id = task.payload.get('swarming_task_id')
    if task_id:
        results['details'].append({
            'key':
            'task',
            'value':
            task_id,
            'url':
            swarming_server + '/task?id=' + task_id
        })
    isolate_hash = task.payload.get('isolate_hash')
    isolate_server = task.payload.get('isolate_server')
    if isolate_hash and isolate_server:
        results['details'].append({
            'key':
            'isolate',
            'value':
            isolate_hash,
            'url':
            '%s/browse?digest=%s' % (isolate_server, isolate_hash)
        })


class Serializer(combinators.FilteringEvaluator):
    def __init__(self):
        super(Serializer,
              self).__init__(predicate=predicates.TaskTypeEq('run_test'),
                             delegate=TestSerializer)


def task_id(change, attempt):
    return 'run_test_%s_%s' % (change, attempt)


@dataclasses.dataclass
class TaskOptions:
    build_options: isolate_finder.TaskOptions
    swarming_server: str
    dimensions: list
    extra_args: list
    attempts: int


def create_graph(options: TaskOptions) -> evaluator.TaskGraph:
    if not isinstance(options, TaskOptions):
        raise ValueError('options is not an instance of run_test.TaskOptions')
    subgraph = isolate_finder.create_graph(options.build_options)
    find_isolate_tasks = [
        task for task in subgraph.vertices
        if task.vertex_type == 'find_isolate'
    ]
    assert len(find_isolate_tasks) == 1
    find_isolate_task = find_isolate_tasks[0]

    def _create_payload(index):
        test_runner_payload = test_runner_payload_pb2.TestRunnerPayload(
            input=test_runner_payload_pb2.TestRunnerPayload.Input(
                swarming_server=options.swarming_server,
                extra_args=options.extra_args,
                change=change_pb2.Change(
                    commits=[
                        change_pb2.Commit(repository=c.repository,
                                          git_hash=c.git_hash)
                        for c in options.build_options.change.commits
                    ],
                    patch=(change_pb2.GerritPatch(
                        server=options.build_options.change.patch.server,
                        change=options.build_options.change.patch.change,
                        revision=options.build_options.change.patch.revision)
                           if options.build_options.change.patch else None),
                ),
                dimensions=options.dimensions,
            ),
            index=index)
        encoded_payload = any_pb2.Any()
        encoded_payload.Pack(test_runner_payload)
        return encoded_payload

    subgraph.vertices.extend([
        evaluator.TaskVertex(
            id=task_id(
                isolate_finder.change_id(options.build_options.change),
                attempt,
            ),
            vertex_type='run_test',
            payload=_create_payload(attempt),
        ) for attempt in range(options.attempts)
    ])
    subgraph.edges.extend([
        evaluator.Dependency(from_=task.id, to=find_isolate_task.id)
        for task in subgraph.vertices if task.vertex_type == 'run_test'
    ])
    return subgraph
