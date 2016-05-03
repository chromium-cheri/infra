# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb

from handlers import all_flake_occurrences
import main
from model.flake import Flake
from testing_utils import testing


class TestAllFlakeOccurrences(testing.AppengineTestCase):
  def test_filter_none(self):
    self.assertEqual([1, 2], all_flake_occurrences.filterNone([1, None, 2]))


class TestOverrideIssueID(testing.AppengineTestCase):
  app_module = main.app

  def setUp(self):
    super(TestOverrideIssueID, self).setUp()
    self.mock_current_user(user_email='someone@chromium.org')

  def test_only_chromium_users_are_allowed_to_change(self):
    self.mock_current_user(user_email='someone@evil-site.com')
    self.test_app.get('/override_issue_id?key=123&issue_id=0', status=401)

  def test_validates_issue_id(self):
    self.test_app.get('/override_issue_id?issue_id=foobar', status=400)
    self.test_app.get('/override_issue_id?issue_id=-5', status=400)

  def test_404_on_missing_flake(self):
    key = ndb.Key('Flake', 'non-existant-flake').urlsafe()
    self.test_app.get( '/override_issue_id?issue_id=5&key=%s' % key, status=404)

  def test_overrides_issue_id(self):
    key = Flake(name='foobar', issue_id=100).put()
    self.test_app.get(
        '/override_issue_id?key=%s&issue_id=200' % key.urlsafe())
    self.assertEqual(key.get().issue_id, 200)
