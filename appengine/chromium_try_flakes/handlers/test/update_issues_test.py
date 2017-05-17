# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from collections import defaultdict
import datetime
import httplib
import json
import mock
import urllib2

from google.appengine.datastore import datastore_stub_util
from google.appengine.ext import ndb

from apiclient.errors import HttpError
import gae_ts_mon
from common import data_interface
import main
from model.flake import Issue, FlakeType
import handlers.update_issues
from testing_utils import testing
from time_functions.testing import mock_datetime_utc


class MockIssue(object):
  def __init__(self, issue_entry):
    self.project_id = issue_entry.get('project')
    self.created = issue_entry.get('created')
    self.summary = issue_entry.get('summary')
    self.description = issue_entry.get('description')
    self.status = issue_entry.get('status')
    self.labels = issue_entry.get('labels', [])
    self.components = issue_entry.get('components', [])
    self.owner = issue_entry.get('owner', {}).get('name')
    self.open = True
    self.updated = datetime.datetime.utcnow()
    self.comments = []
    self.cc = []
    self.merged_into = None
    self.merged_into_project = None


class MockIssueTrackerAPI(object):
  def __init__(self, project='chromium'):
    self.project = project
    self.issues = defaultdict(dict)
    self.next_issue_id = 100000

  def create(self, issue, project=None):
    project = project or self.project
    issue.id = self.next_issue_id
    issue.project_id = project or self.project
    self.next_issue_id += 1
    self.issues[project][issue.id] = issue
    return issue

  def postComment(self, issue_id, comment):
    project = self.project
    self.issues[project][issue_id].comments.append(comment)

  def getIssue(self, issue_id, project=None):
    project = project or self.project
    return self.issues[project][issue_id]


class UpdateIssuesTestCase(testing.AppengineTestCase):
  app_module = main.app

  # This is needed to be able to test handlers using cross-group transactions.
  datastore_stub_consistency_policy = (
      datastore_stub_util.PseudoRandomHRConsistencyPolicy(probability=1))

  # Needed to read queues from queue.yaml in the root of the app.
  taskqueue_stub_root_path = '.'

  def setUp(self):
    super(UpdateIssuesTestCase, self).setUp()
    gae_ts_mon.reset_for_unittest(disable=True)
    self.mock_api = MockIssueTrackerAPI()
    self.patchers = [
        mock.patch('common.monorail_interface.IssueTrackerAPI',
                   lambda *args, **kwargs: self.mock_api),
        mock.patch('common.monorail_interface.MonorailIssue', MockIssue),
    ]
    for patcher in self.patchers:
      patcher.start()

  def tearDown(self):
    super(UpdateIssuesTestCase, self).tearDown()
    for patcher in self.patchers:
      patcher.stop()

  def _desanitize_row(self, row):
    desanitized_row = {'f': []}
    for column in row:
      if isinstance(column, list):
        column = [
            {'v': self._desanitize_row(sub_column)}
            for sub_column in column
        ]
      desanitized_row['f'].append({'v': column})
    return desanitized_row

  def _get_duplicated_issue(self, flake_type_keys):
    issue1 = self.mock_api.create(MockIssue({}))
    issue2 = self.mock_api.create(MockIssue({}))
    issue3 = self.mock_api.create(MockIssue({}))
    issue1.open = False
    issue1.status = 'Duplicate'
    issue1.merged_into = issue2.id
    issue1.merged_into_project = issue2.project_id
    issue2.open = False
    issue2.status = 'Duplicate'
    issue2.merged_into = issue3.id
    issue2.merged_into_project = issue3.project_id
    return Issue(issue_id=issue1.id, project=issue1.project_id,
                 flake_type_keys=flake_type_keys).put()


  def _get_duplicated_issue(self, flake_type_keys):
    issue1 = self.mock_api.create(MockIssue({}))
    issue2 = self.mock_api.create(MockIssue({}))
    issue3 = self.mock_api.create(MockIssue({}))
    issue1.open = False
    issue1.status = 'Duplicate'
    issue1.merged_into = issue2.id
    issue1.merged_into_project = issue2.project_id
    issue2.open = False
    issue2.status = 'Duplicate'
    issue2.merged_into = issue3.id
    issue2.merged_into_project = issue3.project_id
    return Issue(issue_id=issue1.id, project=issue1.project_id,
                 flake_type_keys=flake_type_keys).put()


  def test_updates_issues_id(self):
    now = datetime.datetime(2015, 10, 10, 1, 1, 1)
    fake_flake_type_keys = [
        FlakeType(project='webrtc',
                  step_name='some_step',
                  test_name='some_test',
                  config='some_config',
                  last_updated=now).put(),
        FlakeType(project='webrtc',
                  step_name='some_step',
                  test_name='some_test',
                  last_updated=now).put(),
        FlakeType(project='webrtc',
                  step_name='compile',
                  last_updated=now).put(),
        FlakeType(project='webrtc',
                  step_name='some_other_step',
                  config='fake_config',
                  last_updated=now).put(),
    ]
    issue_keys = [self._get_duplicated_issue(fake_flake_type_keys)]
    handlers.update_issues.update_issue_ids(issue_keys)
