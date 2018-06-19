# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb


class FlakeIssue(ndb.Model):
  """TODO."""

  monorail_project = ndb.StringProperty(required=True)

  # TODO: Write comments for the properties.
  # TODO: Write tests for this model.
  issue_id = ndb.IntegerProperty(required=True)

  last_updated_time = ndb.DateTimeProperty(required=True, auto_now_add=True)

  @staticmethod
  def GetId(monorail_project, issue_id):
    return '%s@%s' % (monorail_project, issue_id)

  @classmethod
  def Create(cls, monorail_project, issue_id):
    """Creates a FlakeIssue entity for a Monorail issue."""
    flake_issue_id = cls.GetId(monorail_project, issue_id)
    return cls(
        monorail_project=monorail_project,
        issue_id=issue_id,
        id=flake_issue_id)
