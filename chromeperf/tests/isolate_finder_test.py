# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from deepdiff import DeepDiff
import pytest
import uuid

import collections
from google.cloud import datastore

from chromeperf.engine import evaluator as evaluator_module
from chromeperf.engine import event as event_module
from chromeperf.pinpoint.actions import updates
from chromeperf.pinpoint.evaluators import isolate_finder
from chromeperf.pinpoint.models import task as task_module
from chromeperf.pinpoint.models import isolate as isolate_module
from chromeperf.pinpoint.models import change as change_module
from chromeperf.pinpoint.models import commit as commit_module

MockJob = collections.namedtuple('MockJob', ('key'))


@pytest.fixture
def populate_job_tasks():
  client = datastore.Client()
  job = MockJob(client.key('Job', str(uuid.uuid4())))
  task_module.populate_task_graph(
      client, job,
      isolate_finder.create_graph(
          isolate_finder.TaskOptions(
              builder='Mac Builder',
              target='telemetry_perf_tests',
              bucket='luci.bucket',
              change=change_module.Change(
                  commits=[
                      commit_module.Commit(
                          repository='chromium', git_hash='7c7e90be')
                  ],))))
  return job


@pytest.fixture
def get_build_status(mocker):
  return mocker.patch('chromeperf.services.buildbucket_service.get')


@pytest.fixture
def put_job(mocker):
  return mocker.patch('chromeperf.services.buildbucket_service.put')


def test_IsolateFinder_Initiate_FoundIsolate(mocker, populate_job_tasks):
  # Seed the isolate for this change.
  change = change_module.Change(
      commits=[commit_module.Commit('chromium', '7c7e90be')])
  client = datastore.Client()
  isolate_module.put((('Mac Builder', change, 'telemetry_perf_tests',
                       'https://isolate.server', '7c7e90be'),),
                     datastore_client=client)

  # Ensure that we can find the seeded isolate for the specified revision.
  assert not DeepDiff(
      {
          'find_isolate_chromium@7c7e90be': {
              'bucket': 'luci.bucket',
              'builder': 'Mac Builder',
              'change': mocker.ANY,
              'isolate_hash': '7c7e90be',
              'isolate_server': 'https://isolate.server',
              'status': 'completed',
              'target': 'telemetry_perf_tests',
          },
      },
      evaluator_module.evaluate_graph(
          event_module.Event(
              type='initiate',
              target_task='find_isolate_chromium@7c7e90be',
              payload={}),
          isolate_finder.Evaluator(populate_job_tasks),
          task_module.task_graph_loader(client, populate_job_tasks)
      ))

#   def testInitiate_ScheduleBuild(self, put, _):
#     # We then need to make sure that the buildbucket put was called.
#     put.return_value = {'build': {'id': '345982437987234'}}

#     # This time we don't seed the isolate for the change to force the build.
#     self.assertDictEqual(
#         {
#             'find_isolate_chromium@7c7e90be': {
#                 'bucket': 'luci.bucket',
#                 'buildbucket_result': {
#                     'build': {
#                         'id': '345982437987234'
#                     },
#                 },
#                 'builder': 'Mac Builder',
#                 'change': mock.ANY,
#                 'status': 'ongoing',
#                 'target': 'telemetry_perf_tests',
#                 'tries': 1,
#             },
#         },
#         task_module.Evaluate(
#             self.job,
#             event_module.Event(
#                 type='initiate',
#                 target_task='find_isolate_chromium@7c7e90be',
#                 payload={}), find_isolate.Evaluator(self.job)))
#     self.assertEqual(1, put.call_count)

#   def testUpdate_BuildSuccessful(self, put, get_build_status):
#     # First we're going to initiate so we have a build scheduled.
#     put.return_value = {
#         'build': {
#             'id': '345982437987234',
#             'url': 'https://some.buildbucket/url'
#         }
#     }
#     self.assertDictEqual(
#         {
#             'find_isolate_chromium@7c7e90be': {
#                 'bucket': 'luci.bucket',
#                 'buildbucket_result': {
#                     'build': {
#                         'id': '345982437987234',
#                         'url': 'https://some.buildbucket/url'
#                     },
#                 },
#                 'builder': 'Mac Builder',
#                 'change': mock.ANY,
#                 'status': 'ongoing',
#                 'target': 'telemetry_perf_tests',
#                 'tries': 1,
#             },
#         },
#         task_module.Evaluate(
#             self.job,
#             event_module.Event(
#                 type='initiate',
#                 target_task='find_isolate_chromium@7c7e90be',
#                 payload={}), find_isolate.Evaluator(self.job)))
#     self.assertEqual(1, put.call_count)

#     # Now we send an update event which should cause us to poll the status of
#     # the build on demand.
#     json = """
#     {
#       "properties": {
#           "got_revision_cp": "refs/heads/master@7c7e90be",
#           "isolate_server": "https://isolate.server",
#           "swarm_hashes_refs/heads/master(at)7c7e90be_without_patch":
#               {"telemetry_perf_tests": "192923affe212adf"}
#       }
#     }"""
#     get_build_status.return_value = {
#         'build': {
#             'status': 'COMPLETED',
#             'result': 'SUCCESS',
#             'result_details_json': json,
#         }
#     }
#     self.assertDictEqual(
#         {
#             'find_isolate_chromium@7c7e90be': {
#                 'bucket': 'luci.bucket',
#                 'buildbucket_job_status': mock.ANY,
#                 'buildbucket_result': {
#                     'build': {
#                         'id': '345982437987234',
#                         'url': 'https://some.buildbucket/url'
#                     }
#                 },
#                 'builder': 'Mac Builder',
#                 'build_url': mock.ANY,
#                 'change': mock.ANY,
#                 'isolate_hash': '192923affe212adf',
#                 'isolate_server': 'https://isolate.server',
#                 'status': 'completed',
#                 'target': 'telemetry_perf_tests',
#                 'tries': 1,
#             },
#         },
#         task_module.Evaluate(
#             self.job,
#             event_module.Event(
#                 type='update',
#                 target_task='find_isolate_chromium@7c7e90be',
#                 payload={'status': 'build_completed'}),
#             find_isolate.Evaluator(self.job)))
#     self.assertEqual(1, get_build_status.call_count)
#     self.assertEqual(
#         {
#             'find_isolate_chromium@7c7e90be': {
#                 'completed':
#                     True,
#                 'exception':
#                     None,
#                 'details': [{
#                     'key': 'builder',
#                     'value': 'Mac Builder',
#                     'url': None,
#                 }, {
#                     'key': 'build',
#                     'value': '345982437987234',
#                     'url': mock.ANY,
#                 }, {
#                     'key':
#                         'isolate',
#                     'value':
#                         '192923affe212adf',
#                     'url':
#                         'https://isolate.server/browse?digest=192923affe212adf',
#                 }]
#             }
#         },
#         task_module.Evaluate(
#             self.job,
#             event_module.Event(
#                 type='unimportant', target_task=None, payload={}),
#             find_isolate.Serializer()))


# @mock.patch('dashboard.services.buildbucket_service.GetJobStatus')
# class FindIsolateEvaluatorUpdateTests(FindIsolateEvaluatorBase):

#   def setUp(self):
#     super(FindIsolateEvaluatorUpdateTests, self).setUp()

#     # Here we set up the pre-requisite for polling, where we've already had a
#     # successful build scheduled.
#     with mock.patch('dashboard.services.buildbucket_service.Put') as put:
#       put.return_value = {'build': {'id': '345982437987234'}}
#       self.assertDictEqual(
#           {
#               'find_isolate_chromium@7c7e90be': {
#                   'buildbucket_result': {
#                       'build': {
#                           'id': '345982437987234'
#                       }
#                   },
#                   'status': 'ongoing',
#                   'builder': 'Mac Builder',
#                   'bucket': 'luci.bucket',
#                   'change': mock.ANY,
#                   'target': 'telemetry_perf_tests',
#                   'tries': 1,
#               },
#           },
#           task_module.Evaluate(
#               self.job,
#               event_module.Event(
#                   type='initiate',
#                   target_task='find_isolate_chromium@7c7e90be',
#                   payload={}), find_isolate.Evaluator(self.job)))
#       self.assertEqual(1, put.call_count)

#   def testUpdate_BuildFailed_HardFailure(self, get_build_status):
#     get_build_status.return_value = {
#         'build': {
#             'status': 'COMPLETED',
#             'result': 'FAILURE',
#             'result_details_json': '{}',
#         }
#     }
#     self.assertDictEqual(
#         {
#             'find_isolate_chromium@7c7e90be': {
#                 'bucket': 'luci.bucket',
#                 'buildbucket_result': {
#                     'build': {
#                         'id': '345982437987234'
#                     },
#                 },
#                 'buildbucket_job_status': mock.ANY,
#                 'builder': 'Mac Builder',
#                 'build_url': mock.ANY,
#                 'change': mock.ANY,
#                 'status': 'failed',
#                 'target': 'telemetry_perf_tests',
#                 'errors': [mock.ANY],
#                 'tries': 1,
#             },
#         },
#         task_module.Evaluate(
#             self.job,
#             event_module.Event(
#                 type='update',
#                 target_task='find_isolate_chromium@7c7e90be',
#                 payload={'status': 'build_completed'}),
#             find_isolate.Evaluator(self.job)))
#     self.assertEqual(1, get_build_status.call_count)
#     self.assertEqual(
#         {
#             'find_isolate_chromium@7c7e90be': {
#                 'completed':
#                     True,
#                 'exception':
#                     mock.ANY,
#                 'details': [{
#                     'key': 'builder',
#                     'value': 'Mac Builder',
#                     'url': None,
#                 }, {
#                     'key': 'build',
#                     'value': '345982437987234',
#                     'url': mock.ANY,
#                 }]
#             }
#         },
#         task_module.Evaluate(
#             self.job,
#             event_module.Event(
#                 type='unimportant', target_task=None, payload={}),
#             find_isolate.Serializer()))

#   def testUpdate_BuildFailed_Cancelled(self, get_build_status):
#     get_build_status.return_value = {
#         'build': {
#             'status': 'COMPLETED',
#             'result': 'CANCELLED',
#             'result_details_json': '{}',
#         }
#     }
#     self.assertDictEqual(
#         {
#             'find_isolate_chromium@7c7e90be': {
#                 'bucket': 'luci.bucket',
#                 'builder': 'Mac Builder',
#                 'buildbucket_result': {
#                     'build': {
#                         'id': '345982437987234'
#                     }
#                 },
#                 'buildbucket_job_status': {
#                     'status': 'COMPLETED',
#                     'result': 'CANCELLED',
#                     'result_details_json': '{}',
#                 },
#                 'build_url': mock.ANY,
#                 'change': mock.ANY,
#                 'errors': [mock.ANY],
#                 'status': 'cancelled',
#                 'target': 'telemetry_perf_tests',
#                 'tries': 1,
#             },
#         },
#         task_module.Evaluate(
#             self.job,
#             event_module.Event(
#                 type='update',
#                 target_task='find_isolate_chromium@7c7e90be',
#                 payload={'status': 'build_completed'}),
#             find_isolate.Evaluator(self.job)))
#     self.assertEqual(1, get_build_status.call_count)

#   def testUpdate_MissingIsolates_Server(self, get_build_status):
#     json = """
#     {
#       "properties": {
#           "got_revision_cp": "refs/heads/master@7c7e90be",
#           "swarm_hashes_refs/heads/master(at)7c7e90be_without_patch":
#               {"telemetry_perf_tests": "192923affe212adf"}
#       }
#     }"""
#     get_build_status.return_value = {
#         'build': {
#             'status': 'COMPLETED',
#             'result': 'SUCCESS',
#             'result_details_json': json,
#         }
#     }
#     self.assertDictEqual(
#         {
#             'find_isolate_chromium@7c7e90be': {
#                 'bucket': 'luci.bucket',
#                 'buildbucket_result': {
#                     'build': {
#                         'id': '345982437987234'
#                     }
#                 },
#                 'buildbucket_job_status': mock.ANY,
#                 'change': mock.ANY,
#                 'builder': 'Mac Builder',
#                 'build_url': mock.ANY,
#                 'status': 'failed',
#                 'errors': mock.ANY,
#                 'tries': 1,
#                 'target': 'telemetry_perf_tests',
#             },
#         },
#         task_module.Evaluate(
#             self.job,
#             event_module.Event(
#                 type='update',
#                 target_task='find_isolate_chromium@7c7e90be',
#                 payload={'status': 'build_completed'}),
#             find_isolate.Evaluator(self.job)))
#     self.assertEqual(1, get_build_status.call_count)

#   def testUpdate_MissingIsolates_Revision(self, get_build_status):
#     json = """
#     {
#       "properties": {
#           "isolate_server": "https://isolate.server",
#           "swarm_hashes_refs/heads/master(at)7c7e90be_without_patch":
#               {"telemetry_perf_tests": "192923affe212adf"}
#       }
#     }"""
#     get_build_status.return_value = {
#         'build': {
#             'status': 'COMPLETED',
#             'result': 'SUCCESS',
#             'result_details_json': json,
#         }
#     }
#     self.assertDictEqual(
#         {
#             'find_isolate_chromium@7c7e90be': {
#                 'bucket': 'luci.bucket',
#                 'builder': 'Mac Builder',
#                 'build_url': mock.ANY,
#                 'buildbucket_result': {
#                     'build': {
#                         'id': '345982437987234'
#                     }
#                 },
#                 'buildbucket_job_status': mock.ANY,
#                 'change': mock.ANY,
#                 'status': 'failed',
#                 'target': 'telemetry_perf_tests',
#                 'tries': 1,
#                 'errors': mock.ANY,
#             },
#         },
#         task_module.Evaluate(
#             self.job,
#             event_module.Event(
#                 type='update',
#                 target_task='find_isolate_chromium@7c7e90be',
#                 payload={'status': 'build_completed'}),
#             find_isolate.Evaluator(self.job)))
#     self.assertEqual(1, get_build_status.call_count)

#   def testUpdate_MissingIsolates_Hashes(self, get_build_status):
#     json = """
#     {
#       "properties": {
#           "got_revision_cp": "refs/heads/master@7c7e90be",
#           "isolate_server": "https://isolate.server"
#       }
#     }"""
#     get_build_status.return_value = {
#         'build': {
#             'status': 'COMPLETED',
#             'result': 'SUCCESS',
#             'result_details_json': json,
#         }
#     }
#     self.assertDictEqual(
#         {
#             'find_isolate_chromium@7c7e90be': {
#                 'bucket': 'luci.bucket',
#                 'builder': 'Mac Builder',
#                 'build_url': mock.ANY,
#                 'buildbucket_result': {
#                     'build': {
#                         'id': '345982437987234'
#                     }
#                 },
#                 'buildbucket_job_status': mock.ANY,
#                 'change': mock.ANY,
#                 'status': 'failed',
#                 'errors': mock.ANY,
#                 'target': 'telemetry_perf_tests',
#                 'tries': 1,
#             },
#         },
#         task_module.Evaluate(
#             self.job,
#             event_module.Event(
#                 type='update',
#                 target_task='find_isolate_chromium@7c7e90be',
#                 payload={'status': 'build_completed'}),
#             find_isolate.Evaluator(self.job)))
#     self.assertEqual(1, get_build_status.call_count)

#   def testUpdate_MissingIsolates_InvalidJson(self, get_build_status):
#     json = '{ invalid }'
#     get_build_status.return_value = {
#         'build': {
#             'status': 'COMPLETED',
#             'result': 'SUCCESS',
#             'result_details_json': json,
#         }
#     }
#     self.assertDictEqual(
#         {
#             'find_isolate_chromium@7c7e90be': {
#                 'bucket': 'luci.bucket',
#                 'build_url': mock.ANY,
#                 'buildbucket_result': {
#                     'build': {
#                         'id': '345982437987234'
#                     }
#                 },
#                 'buildbucket_job_status': mock.ANY,
#                 'builder': 'Mac Builder',
#                 'change': mock.ANY,
#                 'status': 'failed',
#                 'errors': mock.ANY,
#                 'target': 'telemetry_perf_tests',
#                 'tries': 1,
#             },
#         },
#         task_module.Evaluate(
#             self.job,
#             event_module.Event(
#                 type='update',
#                 target_task='find_isolate_chromium@7c7e90be',
#                 payload={'status': 'build_completed'}),
#             find_isolate.Evaluator(self.job)))
#     self.assertEqual(1, get_build_status.call_count)

#   def testUpdate_BuildFailed_ScheduleRetry(self, *_):
#     self.skipTest('Not implemented yet.')
