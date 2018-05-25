# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import base64
import json
import mock

import webapp2
import webtest

from testing_utils.testing import AppengineTestCase
from handlers import completed_build_pubsub_ingestor


class CompletedBuildPubsubIngestorTest(AppengineTestCase):
  app_module = webapp2.WSGIApplication(
      [
          ('/index-isolated-builds',
           completed_build_pubsub_ingestor.CompletedBuildPubsubIngestor),
      ],
      debug=True)

  def testSucessfulPushTryjob(self):
    request_body = json.dumps({
        'message': {
            'data':
                base64.b64encode(
                    json.dumps({
                        'build': {
                            'tags': [
                                'bot_id:build49-m4',
                                'builder:win_chromium_variable_deflake',
                                'user_agent:findit'
                            ],
                            'url':
                                'http://build.chromium.org/p/tryserver.chromium.win/builders/win_chromium_variable_deflake/builds/591',
                            'result_details_json':
                                json.dumps({
                                    'properties': {
                                        'got_revision':
                                            '803cc98e06aab21074f9f400df214e477e725b00',
                                        'builder_id':
                                            'master.tryserver.chromium.win:win_chromium_variable_deflake',
                                        'build_id':
                                            'buildbot/tryserver.chromium.win/win_chromium_variable_deflake/591',
                                        'slavename':
                                            'build49-m4',
                                        'got_revision_cp':
                                            'refs/heads/master@{#561490}',
                                        'branch':
                                            '',
                                        'revision':
                                            '',
                                        'project':
                                            '',
                                        'repository':
                                            '',
                                        'buildername':
                                            'win_chromium_variable_deflake',
                                        'mastername':
                                            'tryserver.chromium.win',
                                        'recipe':
                                            'findit/chromium/flake',
                                        'logdog_project':
                                            'chromium',
                                        'target_mastername':
                                            'chromium.win',
                                        'swarm_hashes_refs/heads/master(at){#561490}': {
                                            'browser_tests':
                                                '3368f94935c83ef12b725823e01f92b13eb3f932'
                                        },
                                        'buildnumber':
                                            591,
                                        'target_testername':
                                            'Win7 Tests (1)',
                                    }
                                }),
                            'bucket':
                                'master.tryserver.chromium.win',
                            'id':
                                '8945610992972640896',
                            'project':
                                'chromium',
                        },
                    })),
            'message_id':
                '100688397924354',
            'messageId':
                '100688397924354',
        },
        'subscription':
            'projects/findit-for-me/subscriptions/build-change-push-to-findit-prod-default'
    })
    response = self.test_app.post(
        '/index-isolated-builds?format=json', params=request_body)
    self.assertEqual(200, response.status_int)
    print response.body
    self.assertEqual(1, len(json.loads(response.body)['created rows']))

  def testSucessfulPushCI(self):
    data = {
        'build': {
            'tags': [
                'build_address:luci.chromium.ci/Linux Builder/102647',
                'builder:Linux Builder',
                'buildset:commit/gitiles/chromium.googlesource.com/chromium/src/+/f85585b37189469ba6c9b53dfea57d88f1a9fe0f',
                'gitiles_ref:refs/heads/master',
                'scheduler_job_id:chromium/Linux Builder',
                'swarming_tag:buildbucket_bucket:luci.chromium.ci',
                'swarming_tag:buildbucket_build_id:8945619226346452944',
                'swarming_tag:builder:Linux Builder',
                'swarming_tag:buildset:commit/gitiles/chromium.googlesource.com/chromium/src/+/f85585b37189469ba6c9b53dfea57d88f1a9fe0f',
                'swarming_tag:luci_project:chromium',
                'swarming_task_id:3dac6b694c235410'
            ],
            'url':
                'https://ci.chromium.org/p/chromium/builders/luci.chromium.ci/Linux Builder/102647',
            'bucket':
                'luci.chromium.ci',
            'result_details_json':
                json.dumps({
                    'properties': {
                        'got_revision':
                            'f85585b37189469ba6c9b53dfea57d88f1a9fe0f',
                        'got_revision_cp':
                            'refs/heads/master@{#561580}',
                        'branch':
                            'refs/heads/master',
                        'swarm_hashes_refs/heads/master(at){#561580}': {
                            'telemetry_unittests':
                                'ac53384ac9ba496f6c8012dfba88f3b63012cfed',
                            'devtools_closure_compile':
                                '8ce82a45cf1a4b349ac68921bf1f851d83a16125',
                            'chromedriver_py_tests':
                                'dd64e5b941773775382df41007c562f14431a10f',
                            'mojo_core_unittests':
                                '49d24faedd1c7c60ea71249b282858130283b9a4',
                            'leveldb_service_unittests':
                                '12f2cb98912582a46e70af5e02fdfcb71a48c28a',
                            'storage_unittests':
                                '01cf69b8f5354feb6eea4d6d05fbad2c59a578e6',
                        },
                        'revision':
                            'f85585b37189469ba6c9b53dfea57d88f1a9fe0f',
                        'repository':
                            'https://chromium.googlesource.com/chromium/src.git',
                        'buildername':
                            'Linux Builder',
                        'mastername':
                            'chromium.linux',
                        'buildbucket': {
                            'hostname': 'cr-buildbucket.appspot.com',
                            'build': {
                                'created_ts':
                                    1527189721691190,
                                'tags': [
                                    'builder:Linux Builder',
                                    'buildset:commit/gitiles/chromium.googlesource.com/chromium/src/+/f85585b37189469ba6c9b53dfea57d88f1a9fe0f',
                                    'gitiles_ref:refs/heads/master',
                                    'scheduler_invocation_id:9111049288564293440',
                                    'scheduler_job_id:chromium/Linux Builder',
                                    'user_agent:luci-scheduler'
                                ],
                                'bucket':
                                    'luci.chromium.ci',
                                'created_by':
                                    'user:luci-scheduler@appspot.gserviceaccount.com',
                                'project':
                                    'chromium',
                                'id':
                                    '8945619226346452944'
                            }
                        },
                        'buildnumber':
                            102647,
                    }
                }),
            'id':
                '8945619226346452944',
            'project':
                'chromium',
            'result':
                'SUCCESS',
        }
    }

    request_body = json.dumps({
        'message': {
            'message_id': 'unique-message-id',
            'data': base64.b64encode(json.dumps(data))
        }
    })
    response = self.test_app.post(
        '/index-isolated-builds?format=json', params=request_body)
    self.assertEqual(200, response.status_int)
    self.assertEqual(6, len(json.loads(response.body)['created rows']))
