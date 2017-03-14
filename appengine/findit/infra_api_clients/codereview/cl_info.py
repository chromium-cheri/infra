# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""An abstraction of a ChangeList's relevant information for reverting."""


class Commit(object):  # pragma: no cover

  def __init__(self, patchset_id, revision, timestamp):
    # A string such as '20001'.
    self.patchset_id = patchset_id
    # A commit hash e.g. 'abcd0123abcd0123abcd0123abcd0123abcd0123'.
    self.revision = revision
    # The timestamp of the message as stored in the code review issue.
    self.timestamp = timestamp

  def serialize(self):
    return {
        'patchset_id': self.patchset_id,
        'revision': self.revision,
        'timestamp': self.timestamp
    }


class Revert(object):  # pragma: no cover

  def __init__(self, patchset_id, reverting_cl, user, timestamp):
    # A string such as '20001'
    self.patchset_id = patchset_id
    # A ClInfo object
    self.reverting_cl = reverting_cl
    # The user who created the revert as parsed from the message.
    self.user = user
    # The message's timestamp.
    self.timestamp = timestamp

  def serialize(self):
    result = {
        'patchset_id': self.patchset_id,
        'user': self.user,
        # Time of reverting patch creation.
        'timestamp': self.timestamp,
    }
    if self.reverting_cl:
        result['reverting_cl'] = self.reverting_cl.serialize()
    return result


class ClInfo(object):  # pragma: no cover

  def __init__(self, issue_url):
    self.url = issue_url
    # A list of Commit objects.
    self.commits = []
    # A list of Revert objects.
    self.reverts = []
    # Boolean, None for undetermined.
    self.closed = None

  def serialize(self):
    return {
        'url': self.url,
        'commits': [x.serialize() for x in self.commits],
        'reverts': [x.serialize() for x in self.reverts],
        'closed': self.closed
    }
