# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime
import base64
import json

import webapp2

from testing_utils import testing

from common.pubsub_util import PubsubPush
from model.wf_try_job_data import WfTryJob
from model.wf_try_job_data import WfTryJobData

PUBSUB_VERIFICATION_TOKEN = 'https://goo.gl/yYhr29'

class PubsubUtilTest(testing.AppengineTestCase):
  app_module = webapp2.WSGIApplication([
      ('/pubsub/push', PubsubPush),], debug=True)

  def setUp(self):
    super(PubsubUtilTest, self).setUp()

  # Send well formed notification for job that does not exist
  def testPubsubPushMissingJob(self):
    # We expect a 500 error, and a webtest.webtest.AppError (not in path,
    # catching plain Exception)
    with self.assertRaisesRegexp(Exception, '.*500.*'):
      _ = self.test_app.post('/pubsub/push', params={
          'token': PUBSUB_VERIFICATION_TOKEN,
          'data': json.dumps({
              'message':{
                  'data': base64.b64encode(json.dumps({
                      'build_id': '12345',
                      'user_data': json.dumps({
                          'Message-Type': 'BuildbucketStatusChange',
                      }),
                  })),
              },
          }),
      })

  # ill formed notification (bad token)
  def testPubsubPushBadToken(self):
    # We expect a 400 error, and a webtest.webtest.AppError (not in path,
    # catching plain Exception)
    with self.assertRaisesRegexp(Exception, '.*400.*'):
      _ = self.test_app.post('/pubsub/push', params={
          'token': 'BadTokenString',
          'data': json.dumps({
              'message':{
                  'data': base64.b64encode('Hello World!'), # Shouldn't matter.
              },
          }),
      })

  # Send notification with unsupported message-type
  def testPubsubPushUnsupportedMessageType(self):
    # We expect a 500 error, and a webtest.webtest.AppError (not in path,
    # catching plain Exception)
    with self.assertRaisesRegexp(Exception, '.*500.*'):
      _ = self.test_app.post('/pubsub/push', params={
          'token': PUBSUB_VERIFICATION_TOKEN,
          'data': json.dumps({
              'message':{
                  'data': base64.b64encode(json.dumps({
                      'build_id': '8988270260466361040',
                      'user_data': json.dumps({
                          # Should break beacause of this
                          'Message-Type': 'HyperLoopSpaceJump',
                      }),
                  })),
              },
          }),
      })

  # Send well formed notification
  def testPubsubPush(self):
    try_job_in_progress = WfTryJobData.Create(12345)
    try_job_in_progress.try_job_key = WfTryJob.Create('m', 'b', 1).key
    try_job_in_progress.try_job_type = 'compile'
    try_job_in_progress.start_time = datetime(2016, 5, 4, 0, 0, 1)
    try_job_in_progress.request_time = datetime(2016, 5, 4, 0, 0, 0)
    try_job_in_progress.try_job_url = 'url1'
    try_job_in_progress.callback_url = '/callback?pipeline_id=f9f89162ef32c7fb7'
    try_job_in_progress.last_buildbucket_response = {'status': 'STARTED'}
    try_job_in_progress.put()

    self.test_app.post('/pubsub/push', params={
        'token': PUBSUB_VERIFICATION_TOKEN,
        'data': json.dumps({
            'message':{
                'data': base64.b64encode(json.dumps({
                    'build_id': 12345,
                    'user_data': json.dumps({
                        'Message-Type': 'BuildbucketStatusChange',
                    }),
                })),
            },
        }),
    })

  def testPubsubPushMissingCallback(self):
    try_job_in_progress = WfTryJobData.Create(12345)
    try_job_in_progress.try_job_key = WfTryJob.Create('m', 'b', 1).key
    try_job_in_progress.try_job_type = 'compile'
    try_job_in_progress.start_time = datetime(2016, 5, 4, 0, 0, 1)
    try_job_in_progress.request_time = datetime(2016, 5, 4, 0, 0, 0)
    try_job_in_progress.try_job_url = 'url1'
    # NB That the try_job_data is not associated with a pipeline callback
    try_job_in_progress.last_buildbucket_response = {'status': 'STARTED'}
    try_job_in_progress.put()

    # We expect a 500 error, and a webtest.webtest.AppError (not in path,
    # catching plain Exception)
    with self.assertRaisesRegexp(Exception, '.*500.*'):
      self.test_app.post('/pubsub/push', params={
          'token': PUBSUB_VERIFICATION_TOKEN,
          'data': json.dumps({
              'message':{
                  'data': base64.b64encode(json.dumps({
                      'build_id': 12345,
                      'user_data': json.dumps({
                          'Message-Type': 'BuildbucketStatusChange',
                      }),
                  })),
              },
          }),
      })
# Send well formed and
# Send well formed notification for finalized pipeline
