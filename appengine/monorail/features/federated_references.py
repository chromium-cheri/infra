# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Implementation of the filter rules feature."""
from __future__ import print_function
from __future__ import division
from __future__ import absolute_import

import re


def shortlink_is_valid(shortlink):
  """Returns whether the given string is valid for any issue tracker."""
  return any(tracker.IsShortlinkValid(shortlink)
      for tracker in FEDERATED_TRACKERS)


class FederatedTrackerBase():
  """Abstract class that defines the interface for federated tracker classes.

  A federated tracker class is meant to be a singleton
  """

  def IsShortlinkValid(self, shortlink):
    """TODO"""
    raise NotImplementedError()


class GoogleIssueTracker(FederatedTrackerBase):
  """Handles Google Issue Tracker issues.

  URL: https://issuetracker.google.com/
  """
  shortlink_re = r'b\/\d+'

  def IsShortlinkValid(self, shortlink):
    """TODO"""
    return re.match(self.shortlink_re, shortlink)


FEDERATED_TRACKERS = [GoogleIssueTracker()]
