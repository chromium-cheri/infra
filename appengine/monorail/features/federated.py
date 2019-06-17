# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Holds logic for external issue tracker references."""

from __future__ import print_function
from __future__ import division
from __future__ import absolute_import

import re

from framework.exceptions import InvalidExternalIssueReference


class FederatedIssue(object):
  """Abstract base class for holding federated issues.

  Each distinct external issue tracker should subclass this class.
  """
  # TODO(CL): change description
  shortlink_re = None

  def __init__(self, shortlink):
    if not self.IsShortlinkValid(shortlink):
      raise InvalidExternalIssueReference(
          'Shortlink does not match any valid tracker: %s' % shortlink)

    # TODO(CL): test this
    self.shortlink = shortlink

  @classmethod
  def IsShortlinkValid(cls, shortlink):
    """Returns whether given shortlink is correctly formatted."""
    if not cls.shortlink_re:
      raise NotImplementedError()
    return re.match(cls.shortlink_re, shortlink)


class GoogleIssueTrackerIssue(FederatedIssue):
  """Holds one Google Issue Tracker issue.

  URL: https://issuetracker.google.com/
  """
  shortlink_re = r'^b\/\d+$'
  url_format = 'https://issuetracker.google.com/{issue_id}'

  def __init__(self, shortlink):
    super(GoogleIssueTrackerIssue, self).__init__(shortlink)
    self.issue_id = int(self.shortlink[2:])

  def to_url(self):
    return self.url_format.format(issue_id=self.issue_id)

  def display_name(self):
    # TODO(CL): documentation
    return self.shortlink

  def summary(self):
    # TODO(CL): documentation
    return 'Buganizer issue %s' % self.issue_id


def shortlink_is_valid(shortlink):
  """Returns whether the given string is valid for any issue tracker."""
  shortlink_regexes = [
      GoogleIssueTrackerIssue.shortlink_re]
  return any(tracker.IsShortlinkValid(shortlink)
      for tracker in shortlink_regexes)


def from_shortlink(shortlink):
  # TODO(CL): expand applicability
  return GoogleIssueTrackerIssue(shortlink)
