# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import unittest
from mock import patch

from redirect import redirect_utils
from werkzeug.datastructures import MultiDict


class TestRedirectUtils(unittest.TestCase):

  @patch("redirect.redirectprojecttemplate.RedirectProjectTemplate.Get")
  def testNewIssueParams(self, fake_redirectProjectTemplate):
    fake_redirectProjectTemplate.return_value = None, None
    params = MultiDict(
        [('summary', 'this is a summary'), ('owner', 'test@google.com')])
    expected = 'title=this+is+a+summary&assignee=test'

    get = redirect_utils.GetNewIssueParams(params, 'project')
    self.assertEqual(expected, get)

  @patch("redirect.redirectprojecttemplate.RedirectProjectTemplate.Get")
  def testNewIssueParamsWithComponent(self, fake_redirectProjectTemplate):
    fake_redirectProjectTemplate.return_value = '1', '2'
    params = MultiDict(
        [('summary', 'this is a summary'), ('owner', 'test@google.com')])
    expected = 'component=1&template=2&title=this+is+a+summary&assignee=test'

    get = redirect_utils.GetNewIssueParams(params, 'project')
    self.assertEqual(expected, get)
