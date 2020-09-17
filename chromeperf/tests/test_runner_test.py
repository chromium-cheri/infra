# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import functools
import uuid

import pytest

from google.protobuf import empty_pb2

from chromeperf.engine import combinators
from chromeperf.engine import evaluator
from chromeperf.engine import event as event_module
from chromeperf.engine import predicates
from chromeperf.pinpoint import test_runner_payload_pb2
from chromeperf.pinpoint import change_pb2
from chromeperf.pinpoint.evaluators import isolate_finder
from chromeperf.pinpoint.evaluators import test_runner
from chromeperf.pinpoint.models import change as change_module
from chromeperf.pinpoint.models import task as task_module

from . import test_utils
from . import bisection_test_util

DIMENSIONS = [
    test_runner_payload_pb2.TestRunnerPayload.Dimension(
        key='pool', value='Chrome-perf-pinpoint'),
    test_runner_payload_pb2.TestRunnerPayload.Dimension(key='key',
                                                        value='value'),
]


@pytest.fixture
def swarming_tasks_new(mocker):
    return mocker.patch('chromeperf.services.swarming.Tasks.New')


@pytest.fixture
def swarming_task_result(mocker):
    return mocker.patch('chromeperf.services.swarming.Task.Result')


@pytest.fixture
def populated_job(datastore_client, request):
    job = test_utils.MockJob(datastore_client.key('Job', str(uuid.uuid4())))
    git_hash = request.node.get_closest_marker('git_hash')
    if not git_hash:
        git_hash = '7c7e90be'
    else:
        git_hash = git_hash.args[0]

    task_module.populate_task_graph(
        datastore_client, job,
        test_runner.create_graph(
            test_runner.TaskOptions(
                build_options=isolate_finder.TaskOptions(
                    builder='Some Builder',
                    target='telemetry_perf_tests',
                    bucket='luci.bucket',
                    change=change_module.reconstitute_change(
                        {
                            'commits': [{
                                'repository': 'chromium',
                                'git_hash': 'aaaaaaa',
                            }]
                        }, )),
                swarming_server='some_server',
                dimensions=DIMENSIONS,
                extra_args=[],
                attempts=10,
            )))
    return job


def test_TestRunner_EvaluateToCompletion(
    datastore_client,
    swarming_task_result,
    swarming_tasks_new,
    populated_job,
):
    swarming_tasks_new.return_value = {'task_id': 'task id'}
    test_evaluator = combinators.SequenceEvaluator(evaluators=(
        combinators.FilteringEvaluator(
            predicate=predicates.TaskTypeEq('find_isolate'),
            delegate=combinators.SequenceEvaluator(evaluators=(
                bisection_test_util.FakeFoundIsolate(
                    datastore_client,
                    populated_job,
                ),
                combinators.TaskPayloadLiftingEvaluator(),
            ))),
        test_runner.Evaluator(populated_job, datastore_client),
    ))
    test_event = event_module.build_event(type='initiate',
                                          target_task=None,
                                          payload=empty_pb2.Empty())
    context = evaluator.evaluate_graph(
        test_event,
        test_evaluator,
        task_module.task_graph_loader(datastore_client, populated_job),
    )
    assert set(task.state
               for task in context.values()) == set(['ongoing', 'completed'])

    # Ensure that we've found all the 'test_runner' tasks.
    select_context = evaluator.evaluate_graph(
        event_module.select_event(),
        combinators.Selector(task_type='run_test'),
        task_module.task_graph_loader(datastore_client, populated_job))
    assert select_context == {
        'run_test_chromium@aaaaaaa_%s' % (attempt, ): combinators.TaskContext(
            state='ongoing',
            payload=test_utils.as_any(
                test_runner_payload_pb2.TestRunnerPayload(
                    input=test_runner_payload_pb2.TestRunnerPayload.Input(
                        swarming_server='some_server',
                        dimensions=DIMENSIONS,
                        extra_args=[],
                        change=change_pb2.Change(commits=[
                            change_pb2.Commit(
                                repository='chromium',
                                git_hash='aaaaaaa',
                            )
                        ]),
                    ),
                    output=test_runner_payload_pb2.TestRunnerPayload.Output(
                        swarming_request=test_runner_payload_pb2.
                        TestRunnerPayload.Output.SwarmingRequest(
                            name='something',
                            user='someuser@example.com',
                            priority='100',
                            task_slices=[
                                test_runner_payload_pb2.TestRunnerPayload.
                                Output.SwarmingRequest.TaskSlice(
                                    properties=test_runner_payload_pb2.
                                    TestRunnerPayload.Output.SwarmingRequest.
                                    TaskSlice.Properties(
                                        inputs_ref=test_runner_payload_pb2.
                                        TestRunnerPayload.Output.
                                        SwarmingRequest.TaskSlice.Properties.
                                        InputsRef(
                                            isolate_server='some_server',
                                            isolate_hash='some_hash',
                                        ),
                                        extra_args=[],
                                        dimensions=DIMENSIONS,
                                        execution_timeout_secs='1800',
                                        io_timeout_secs='4400',
                                    )),
                            ],
                            tags=[],
                            pubsub_auth_token='',
                            pubsub_topic='',
                            pubsub_userdata='',
                            service_account='some-service-account@example.com',
                        ),
                        tries=1,
                    ),
                    index=attempt)))
        for attempt in range(10)
    }

    # # Ensure that we've actually made the calls to the Swarming service.
    # swarming_tasks_new.assert_called()
    # self.assertGreaterEqual(swarming_tasks_new.call_count, 10)

    # # Then we propagate an event for each of the test_runner tasks in the graph.
    # swarming_task_result.return_value = {
    #     'bot_id': 'bot id',
    #     'exit_code': 0,
    #     'failure': False,
    #     'outputs_ref': {
    #         'isolatedserver': 'output isolate server',
    #         'isolated': 'output isolate hash',
    #     },
    #     'state': 'COMPLETED',
    # }
    # for attempt in range(10):
    #     self.assertNotEqual(
    #         {},
    #         task_module.Evaluate(
    #             self.job,
    #             event_module.Event(
    #                 type='update',
    #                 target_task='test_runner_chromium@aaaaaaa_%s' %
    #                 (attempt, ),
    #                 payload={}), evaluator), 'Attempt #%s' % (attempt, ))

    # # Ensure that we've polled the status of each of the tasks, and that we've
    # # marked the tasks completed.
    # self.assertEqual(
    #     {
    #         'test_runner_chromium@aaaaaaa_%s' % (attempt, ): {
    #             'status': 'completed',
    #             'swarming_server': 'some_server',
    #             'dimensions': DIMENSIONS,
    #             'extra_args': [],
    #             'swarming_request_body': {
    #                 'name': mock.ANY,
    #                 'user': mock.ANY,
    #                 'priority': mock.ANY,
    #                 'task_slices': mock.ANY,
    #                 'tags': mock.ANY,
    #                 'pubsub_auth_token': mock.ANY,
    #                 'pubsub_topic': mock.ANY,
    #                 'pubsub_userdata': mock.ANY,
    #                 'service_account': mock.ANY,
    #             },
    #             'swarming_task_result': {
    #                 'bot_id': mock.ANY,
    #                 'state': 'COMPLETED',
    #                 'failure': False,
    #             },
    #             'isolate_server': 'output isolate server',
    #             'isolate_hash': 'output isolate hash',
    #             'swarming_task_id': 'task id',
    #             'tries': 1,
    #             'change': mock.ANY,
    #             'index': attempt,
    #         }
    #         for attempt in range(10)
    #     },
    #     task_module.Evaluate(
    #         self.job,
    #         event_module.Event(type='select', target_task=None, payload={}),
    #         combinators.Selector(task_type='test_runner')))

    # # Ensure that we've actually made the calls to the Swarming service.
    # swarming_task_result.assert_called()
    # self.assertGreaterEqual(swarming_task_result.call_count, 10)


#   def testEvaluateFailedDependency(self, *_):
#     evaluator = combinators.SequenceEvaluator(
#         combinators=(
#             combinators.FilteringEvaluator(
#                 predicate=combinators.TaskTypeEq('find_isolate'),
#                 delegate=combinators.SequenceEvaluator(
#                     combinators=(
#                         bisection_test_util.FakeFindIsolateFailed(self.job),
#                         combinators.TaskPayloadLiftingEvaluator()))),
#             test_runner.Evaluator(self.job),
#         ))

#     # When we initiate the test_runner tasks, we should immediately see the tasks
#     # failing because the dependency has a hard failure status.
#     self.assertEqual(
#         dict([('find_isolate_chromium@aaaaaaa', mock.ANY)] +
#              [('test_runner_chromium@aaaaaaa_%s' % (attempt,), {
#                  'status': 'failed',
#                  'errors': mock.ANY,
#                  'dimensions': DIMENSIONS,
#                  'extra_args': [],
#                  'swarming_server': 'some_server',
#                  'change': mock.ANY,
#                  'index': attempt,
#              }) for attempt in range(10)]),
#         task_module.Evaluate(
#             self.job,
#             event_module.Event(type='initiate', target_task=None, payload={}),
#             evaluator))

#   def testEvaluatePendingDependency(self, *_):
#     # Ensure that tasks stay pending in the event of an update.
#     self.assertEqual(
#         dict([('find_isolate_chromium@aaaaaaa', {
#             'builder': 'Some Builder',
#             'target': 'telemetry_perf_tests',
#             'bucket': 'luci.bucket',
#             'change': mock.ANY,
#             'status': 'pending',
#         })] + [('test_runner_chromium@aaaaaaa_%s' % (attempt,), {
#             'status': 'pending',
#             'dimensions': DIMENSIONS,
#             'extra_args': [],
#             'swarming_server': 'some_server',
#             'change': mock.ANY,
#             'index': attempt,
#         }) for attempt in range(10)]),
#         task_module.Evaluate(
#             self.job,
#             event_module.Event(
#                 type='update',
#                 target_task=None,
#                 payload={
#                     'kind': 'synthetic',
#                     'action': 'poll'
#                 }), test_runner.Evaluator(self.job)))

#   @mock.patch('dashboard.services.swarming.Task.Stdout')
#   def testEvaluateHandleFailures_Hard(self, swarming_task_stdout,
#                                       swarming_task_result, swarming_tasks_new):
#     swarming_tasks_new.return_value = {'task_id': 'task id'}
#     evaluator = combinators.SequenceEvaluator(
#         combinators=(
#             combinators.FilteringEvaluator(
#                 predicate=combinators.TaskTypeEq('find_isolate'),
#                 delegate=combinators.SequenceEvaluator(
#                     combinators=(bisection_test_util.FakeFoundIsolate(self.job),
#                                 combinators.TaskPayloadLiftingEvaluator()))),
#             test_runner.Evaluator(self.job),
#         ))
#     self.assertNotEqual({},
#                         task_module.Evaluate(
#                             self.job,
#                             event_module.Event(
#                                 type='initiate', target_task=None, payload={}),
#                             evaluator))

#     # We set it up so that when we poll the swarming task, that we're going to
#     # get an error status. We're expecting that hard failures are detected.
#     swarming_task_stdout.return_value = {
#         'output':
#             """Traceback (most recent call last):
#   File "../../testing/scripts/run_performance_tests.py", line 282, in <module>
#     sys.exit(main())
#   File "../../testing/scripts/run_performance_tests.py", line 226, in main
#     benchmarks = args.benchmark_names.split(',')
# AttributeError: 'Namespace' object has no attribute 'benchmark_names'"""
#     }
#     swarming_task_result.return_value = {
#         'bot_id': 'bot id',
#         'exit_code': 1,
#         'failure': True,
#         'outputs_ref': {
#             'isolatedserver': 'output isolate server',
#             'isolated': 'output isolate hash',
#         },
#         'state': 'COMPLETED',
#     }
#     for attempt in range(10):
#       self.assertNotEqual({},
#                           task_module.Evaluate(
#                               self.job,
#                               event_module.Event(
#                                   type='update',
#                                   target_task='test_runner_chromium@aaaaaaa_%s' %
#                                   (attempt,),
#                                   payload={
#                                       'kind': 'pubsub_message',
#                                       'action': 'poll'
#                                   }), evaluator), 'Attempt #%s' % (attempt,))
#     self.assertEqual(
#         {
#             'test_runner_chromium@aaaaaaa_%s' % (attempt,): {
#                 'status': 'failed',
#                 'swarming_server': 'some_server',
#                 'dimensions': DIMENSIONS,
#                 'errors': mock.ANY,
#                 'extra_args': [],
#                 'swarming_request_body': {
#                     'name': mock.ANY,
#                     'user': mock.ANY,
#                     'priority': mock.ANY,
#                     'task_slices': mock.ANY,
#                     'tags': mock.ANY,
#                     'pubsub_auth_token': mock.ANY,
#                     'pubsub_topic': mock.ANY,
#                     'pubsub_userdata': mock.ANY,
#                     'service_account': mock.ANY,
#                 },
#                 'swarming_task_result': {
#                     'bot_id': mock.ANY,
#                     'state': 'COMPLETED',
#                     'failure': True,
#                 },
#                 'isolate_server': 'output isolate server',
#                 'isolate_hash': 'output isolate hash',
#                 'swarming_task_id': 'task id',
#                 'tries': 1,
#                 'change': mock.ANY,
#                 'index': attempt,
#             } for attempt in range(10)
#         },
#         task_module.Evaluate(
#             self.job,
#             event_module.Event(type='select', target_task=None, payload={}),
#             combinators.Selector(task_type='test_runner')))

#   def testEvaluateHandleFailures_Expired(self, swarming_task_result,
#                                          swarming_tasks_new):
#     swarming_tasks_new.return_value = {'task_id': 'task id'}
#     evaluator = combinators.SequenceEvaluator(
#         combinators=(
#             combinators.FilteringEvaluator(
#                 predicate=combinators.TaskTypeEq('find_isolate'),
#                 delegate=combinators.SequenceEvaluator(
#                     combinators=(bisection_test_util.FakeFoundIsolate(self.job),
#                                 combinators.TaskPayloadLiftingEvaluator()))),
#             test_runner.Evaluator(self.job),
#         ))
#     self.assertNotEqual({},
#                         task_module.Evaluate(
#                             self.job,
#                             event_module.Event(
#                                 type='initiate', target_task=None, payload={}),
#                             evaluator))
#     swarming_task_result.return_value = {
#         'state': 'EXPIRED',
#     }
#     for attempt in range(10):
#       self.assertNotEqual({},
#                           task_module.Evaluate(
#                               self.job,
#                               event_module.Event(
#                                   type='update',
#                                   target_task='test_runner_chromium@aaaaaaa_%s' %
#                                   (attempt,),
#                                   payload={
#                                       'kind': 'pubsub_message',
#                                       'action': 'poll'
#                                   }), evaluator), 'Attempt #%s' % (attempt,))

#     self.assertEqual(
#         {
#             'test_runner_chromium@aaaaaaa_%s' % (attempt,): {
#                 'status': 'failed',
#                 'swarming_server': 'some_server',
#                 'dimensions': DIMENSIONS,
#                 'errors': [{
#                     'reason': 'SwarmingExpired',
#                     'message': mock.ANY
#                 },],
#                 'extra_args': [],
#                 'swarming_request_body': {
#                     'name': mock.ANY,
#                     'user': mock.ANY,
#                     'priority': mock.ANY,
#                     'task_slices': mock.ANY,
#                     'tags': mock.ANY,
#                     'pubsub_auth_token': mock.ANY,
#                     'pubsub_topic': mock.ANY,
#                     'pubsub_userdata': mock.ANY,
#                     'service_account': mock.ANY,
#                 },
#                 'swarming_task_result': {
#                     'state': 'EXPIRED',
#                 },
#                 'swarming_task_id': 'task id',
#                 'tries': 1,
#                 'change': mock.ANY,
#                 'index': attempt,
#             } for attempt in range(10)
#         },
#         task_module.Evaluate(
#             self.job,
#             event_module.Event(type='select', target_task=None, payload={}),
#             combinators.Selector(task_type='test_runner')))

#   def testEvaluateHandleFailures_Retry(self, *_):
#     self.skipTest('Deferring implementation pending design.')

# class ValidatorTest(test.TestCase):

#   def setUp(self):
#     super(ValidatorTest, self).setUp()
#     self.maxDiff = None

#   def testMissingDependency(self):
#     job = job_module.Job.New((), ())
#     task_module.PopulateTaskGraph(
#         job,
#         task_module.TaskGraph(
#             vertices=[
#                 task_module.TaskVertex(
#                     id='test_runner_bbbbbbb_0',
#                     vertex_type='test_runner',
#                     payload={
#                         'swarming_server': 'some_server',
#                         'dimensions': DIMENSIONS,
#                         'extra_args': [],
#                     }),
#             ],
#             edges=[]))
#     self.assertEqual(
#         {
#             'test_runner_bbbbbbb_0': {
#                 'errors': [{
#                     'cause': 'DependencyError',
#                     'message': mock.ANY
#                 }]
#             }
#         },
#         task_module.Evaluate(
#             job,
#             event_module.Event(type='validate', target_task=None, payload={}),
#             test_runner.Validator()))

#   def testMissingDependencyInputs(self):
#     job = job_module.Job.New((), ())
#     task_module.PopulateTaskGraph(
#         job,
#         task_module.TaskGraph(
#             vertices=[
#                 task_module.TaskVertex(
#                     id='find_isolate_chromium@aaaaaaa',
#                     vertex_type='find_isolate',
#                     payload={
#                         'builder': 'Some Builder',
#                         'target': 'telemetry_perf_tests',
#                         'bucket': 'luci.bucket',
#                         'change': {
#                             'commits': [{
#                                 'repository': 'chromium',
#                                 'git_hash': 'aaaaaaa',
#                             }]
#                         }
#                     }),
#                 task_module.TaskVertex(
#                     id='test_runner_chromium@aaaaaaa_0',
#                     vertex_type='test_runner',
#                     payload={
#                         'swarming_server': 'some_server',
#                         'dimensions': DIMENSIONS,
#                         'extra_args': [],
#                     }),
#             ],
#             edges=[
#                 task_module.Dependency(
#                     from_='test_runner_chromium@aaaaaaa_0',
#                     to='find_isolate_chromium@aaaaaaa')
#             ],
#         ))

#     # This time we're fine, there should be no errors.
#     self.assertEqual({},
#                      task_module.Evaluate(
#                          job,
#                          event_module.Event(
#                              type='validate', target_task=None, payload={}),
#                          test_runner.Validator()))

#     # Send an initiate message then catch that we've not provided the required
#     # payload in the task when it's ongoing.
#     self.assertEqual(
#         {
#             'find_isolate_chromium@aaaaaaa': mock.ANY,
#             'test_runner_chromium@aaaaaaa_0': {
#                 'errors': [{
#                     'cause': 'MissingDependencyInputs',
#                     'message': mock.ANY
#                 }]
#             }
#         },
#         task_module.Evaluate(
#             job,
#             event_module.Event(type='initiate', target_task=None, payload={}),
#             combinators.FilteringEvaluator(
#                 predicate=combinators.TaskTypeEq('find_isolate'),
#                 delegate=combinators.SequenceEvaluator(
#                     combinators=(
#                         functools.partial(
#                             bisection_test_util.FakeNotFoundIsolate, job),
#                         combinators.TaskPayloadLiftingEvaluator(),
#                     )),
#                 alternative=test_runner.Validator()),
#         ))

#   def testMissingExecutionOutputs(self):
#     self.skipTest('Not implemented yet.')
