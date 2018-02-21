# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb

class FlakeIssue(ndb.Model):
  """Tracks an issue that was filed for a particular Flake."""

  # The issue id.
  id = ndb.StringProperty(indexed=True)

  # The project which this issue belongs (e.g. chromium).
  project_id = ndb.StringProperty(indexed=True)

  # Track the last time this issue was updated.
  last_update_time = ndb.DateTimeProperty(indexed=False)

  def FromMonorailIssue(self, issue):
    """Read fields from third_party.monorail_api.issue into a FlakeIssue."""
    assert issue.issueId
    self.id = issue.issueId

    assert issue.projectId
    self.project_id = issue.projectId

    assert issue.updated
    self.last_update_time = issue.updated
