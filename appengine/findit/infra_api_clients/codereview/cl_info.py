# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""An abstraction of a ChangeList's relevant information for reverting."""

class Commit(object):

  def __init__(self, patch_id, revision, timestamp):
    # A string such as '20001'
    self.patch_id = patch_id
    # A commit hash e.g. 'abcd0123abcd0123abcd0123abcd0123abcd0123'
    self.revision = revision
    # The timestamp of the message as stored in the code review issue.
    self.timestamp = timestamp


class Revert(object):

  def __init__(self, patch_id, reverting_cl, user, timestamp):
    # A string such as '20001'
    self.patch_id = patch_id
    # A ClInfo object
    self.reverting_cl = reverting_cl
    # The user who created the revert as parsed from the message.
    self.user = user
    # The message's timestamp.
    self.timestamp = timestamp


class ClInfo(object):

  def __init__(self, issue_url):
    self.url = issue_url
    # A list of Commit objects
    self.commits = []
    # A list of Revert objects
    self.reverts = []
    # Boolean, None for undetermined
    self.closed = None
