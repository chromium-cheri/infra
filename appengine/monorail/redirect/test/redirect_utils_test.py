# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import unittest
from redirect import redirect_utils
from werkzeug.datastructures import MultiDict


class TestRedirectUtils(unittest.TestCase):

  def testNewIssueParams(self):
    params = MultiDict(
        [('summary', 'this is a summary'), ('owner', 'test@google.com')])
    expected = 'title=this+is+a+summary&assignee=test'

    get = redirect_utils.GetNewIssueParams(params)
    self.assertEqual(expected, get)

  def testGetSearchQuery(self):
    params = MultiDict([('q', 'owner%3Ame%20has%3ARollout-Type')])
    expected = 'q=is%3Aopen+assignee%3A%28me%29'

    get = redirect_utils.GetSearchQuery(params)
    self.assertEqual(expected, get)

  def testGetSearchQueryWithCanValue(self):
    params = MultiDict([('can', 4)])
    expected = 'q=is%3Aopen+reporter%3A%28me%29'

    get = redirect_utils.GetSearchQuery(params)
    self.assertEqual(expected, get)
