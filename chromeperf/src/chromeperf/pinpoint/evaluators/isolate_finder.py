# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Evaluators for finding isolates.

This module includes evaluators that follow the contract defined by
chromeperf.engine.evaluator.evaluate_graph.
"""

import logging
import dataclasses

from chromeperf.engine import combinators
from chromeperf.engine import predicates
from chromeperf.engine import evaluator
from chromeperf.pinpoint.actions import builds
from chromeperf.pinpoint.actions import updates
from chromeperf.pinpoint.models import change as change_module
from chromeperf.pinpoint.models import commit as commit_module
from chromeperf.pinpoint.models import task as task_module
from chromeperf.pinpoint.models import isolate as isolate_module


class InitiateEvaluator(object):
    def __init__(self, job, datastore_client):
        """Creates an InitiateEvaluator.

    Args:
    - job: a Pinpoint Job.
    """
        self._job = job
        self._datastore_client = datastore_client

    @updates.log_transition_failures
    def __call__(self, task, _, change):
        # TODO(abennetts): Port this part to use Pinpoint Task protobufs.
        if task.state == 'ongoing':
            logging.warning(
                'Ignoring an initiate event on an ongoing task; task = %s',
                task.id)
            return None

        # Outline:
        #   - Check if we can find the isolate for this revision.
        #     - If found, update the payload of the task and update accumulator with
        #       result for this task.
        #     - If not found, schedule a build for this revision, update the task
        #       payload with the build details, wait for updates.
        try:
            change = change_module.Change(commits=[
                commit_module.Commit(c['repository'], c['git_hash'])
                for c in task.payload.get('change', {}).get('commits', [])
            ],
                                          patch=task.payload.get('patch'))
            logging.debug('Looking up isolate for change = %s', change)
            isolate_server, isolate_hash = isolate_module.get(
                task.payload.get('builder'), change,
                task.payload.get('target'), self._datastore_client)
            task.payload.update({
                'isolate_server': isolate_server,
                'isolate_hash': isolate_hash,
            })

            # At this point we've found an isolate from a previous build, so we mark
            # the task 'completed' and allow tasks that depend on the isolate to see
            # this information.
            @updates.log_transition_failures
            def _complete_with_cached_isolate(_):
                updates.update_task(self._datastore_client,
                                    self._job,
                                    task.id,
                                    new_state='completed',
                                    payload=task.payload)

            return [_complete_with_cached_isolate]
        except KeyError as e:
            logging.error('Failed to find isolate for task = %s;\nError: %s',
                          task.id, e)
            return [
                builds.ScheduleBuildBucketBuild(self._job, task, change,
                                                self._datastore_client)
            ]
        return None


class UpdateEvaluator(object):
    def __init__(self, job, datastore_client):
        self._job = job
        self._datastore_client = datastore_client

    def __call__(self, task, event, _):
        # Outline:
        #   - Check build state payload.
        #     - If successful, update the task payload with state and relevant
        #       information, propagate information into the accumulator.
        #     - If unsuccessful:
        #       - Retry if the failure is a retryable error (update payload with
        #         retry information)
        #       - Fail if failure is non-retryable or we've exceeded retries.
        if event.type == 'update':
            change = change_module.reconstitute_change(
                task.payload.get('change'))
            return [
                builds.UpdateBuildStatus(self._datastore_client, self._job,
                                         task, change, event)
            ]
        return None


class Evaluator(combinators.SequenceEvaluator):
    def __init__(self, job, datastore_client):
        super(Evaluator, self).__init__(evaluators=(
            combinators.TaskPayloadLiftingEvaluator(),
            combinators.FilteringEvaluator(predicate=predicates.All(
                predicates.TaskTypeEq('find_isolate'),
                predicates.TaskIsEventTarget(),
                predicates.Not(
                    predicates.TaskStateIn(
                        {'completed', 'failed', 'cancelled'})),
            ),
                                           delegate=combinators.
                                           DispatchByEventTypeEvaluator({
                                               'initiate':
                                               InitiateEvaluator(
                                                   job, datastore_client),
                                               'update':
                                               UpdateEvaluator(
                                                   job, datastore_client),
                                           })),
        ))

def BuildSerializer(task, _, context):
    results = context.get(task.id, {})
    results.update({
        'completed':
            task.state in {'completed', 'failed', 'cancelled'},
        'exception':
            ','.join(e.get('reason') for e in task.payload.get('errors', [])) or
            None,
        'details': [{
            'key': 'builder',
            'value': task.payload.get('builder'),
            'url': task.payload.get('build_url'),
        }]
    })

    buildbucket_result = task.payload.get('buildbucket_result')
    if buildbucket_result:
        build = buildbucket_result.get('build')
        if build:
            results.get('details').append({
                'key': 'build',
                'value': build.get('id'),
                'url': build.get('url'),
            })

    if {'isolate_server', 'isolate_hash'} & set(task.payload):
        results.get('details').append({
            'key':
                'isolate',
            'value':
                task.payload.get('isolate_hash'),
            'url':
                '%s/browse?digest=%s' % (task.payload.get('isolate_server'),
                                         task.payload.get('isolate_hash'))
        })

    context.update({task.id: results})


class Serializer(combinators.FilteringEvaluator):

    def __init__(self):
        super(Serializer, self).__init__(
            predicate=predicates.TaskTypeEq('find_isolate'),
            delegate=BuildSerializer)

@dataclasses.dataclass
class TaskOptions:
    builder: str
    target: str
    bucket: str
    change: change_module.Change


def create_graph(options: TaskOptions) -> evaluator.TaskGraph:
    change_id = '_'.join(options.change.id_string.split(' '))
    return evaluator.TaskGraph(vertices=[
        evaluator.TaskVertex(id=f'find_isolate_{change_id}',
                             vertex_type='find_isolate',
                             payload=dataclasses.asdict(options))
    ],
                               edges=[])
