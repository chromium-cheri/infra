# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import unittest

from apiclient.errors import HttpError
from common import mocks

class MocksTestCase(unittest.TestCase):
  def testMockIssueAPI(self):
    database = mocks.MonorailDB()
    chromium_api = mocks.MockIssueTrackerAPI(database)
    webrtc_api = mocks.MockIssueTrackerAPI(database, 'webrtc')

    chromium_api.create(mocks.MockIssue({}))
    self.assertIn('chromium', database.issues)
    self.assertIn(100000, database.issues['chromium'])

    webrtc_api.create(mocks.MockIssue({}))
    self.assertIn('webrtc', database.issues)
    self.assertIn(100001, database.issues['webrtc'])

    chromium_api.postComment(100000, 'chromium comment')
    self.assertEqual(len(database.issues['chromium'][100000].comments), 1)
    self.assertEqual(database.issues['chromium'][100000].comments[0],
                     'chromium comment')
    self.assertEqual(chromium_api.getComments(100000),
                     database.issues['chromium'][100000].comments)

    fake_issue = mocks.MockIssue({'project_id': 'fake_project', 'id': 1})
    webrtc_api.update(fake_issue, 'fake_comment')
    self.assertIn('fake_project', database.issues)
    self.assertIn(1, database.issues['fake_project'])
    self.assertEqual(len(fake_issue.comments), 1)
    self.assertEqual(fake_issue.comments[0].comment, 'fake_comment')

    self.assertEqual(chromium_api.getIssue(1, 'fake_project'), fake_issue)

    self.assertEqual(chromium_api.issues, database.issues['chromium'])
    self.assertEqual(webrtc_api.issues, database.issues['webrtc'])

    with self.assertRaises(HttpError):
      webrtc_api.getIssue(0)
