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
