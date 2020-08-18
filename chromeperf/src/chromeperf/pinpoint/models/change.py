# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# This file was ported from the catapult project, but has been edited down to
# the minimum requirements for the Pinpoint execution engine.

import collections

from chromeperf.pinpoint.models import commit


class Change(collections.namedtuple('Change', ('commits', 'patch'))):
  """A particular set of Commits with or without an additional patch applied.

  For example, a Change might sync to src@9064a40 and catapult@8f26966,
  then apply patch 2423293002.
  """

  __slots__ = ()

  def __str__(self):
    """Returns an informal short string representation of this Change."""
    string = ' '.join(str(commit) for commit in self.commits)
    if self.patch:
      string += ' + ' + str(self.patch)
    return string

  @property
  def id_string(self):
    """Returns a string that is unique to this set of commits and patch.

    This method treats the commits as unordered. chromium@a v8@b is the same as
    v8@b chromium@a. This is useful for looking up a build with this Change.
    """
    string = ' '.join(commit.id_string for commit in sorted(self.commits))
    if self.patch:
      string += ' + ' + self.patch.id_string
    return string

  @property
  def base_commit(self):
    return self.commits[0]

  @property
  def last_commit(self):
    return self.commits[-1]

  @property
  def deps(self):
    return tuple(self.commits[1:])


def reconstitute_change(change):
  return Change(
      commits=[
          commit.Commit(
              repository=c.get('repository'), git_hash=c.get('git_hash'))
          for c in change.get('commits')
      ],
      patch=change.get('patch'))
