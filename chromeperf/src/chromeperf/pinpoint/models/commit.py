# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# This file was ported from the catapult project, but has been edited down to
# the minimum requirements for the Pinpoint execution engine.

import collections

from chromeperf.engine.pb import change_pb2


class Dep(collections.namedtuple('Dep', ('repository_url', 'git_hash'))):
  __slots__ = ()


class Commit(collections.namedtuple('Commit', ('repository', 'git_hash'))):
  """A git repository pinned to a particular commit."""

  __slots__ = ()

  @classmethod
  def FromProto(cls, proto: change_pb2.Commit):
    return cls(
        repository=proto.repository,
        git_hash=proto.git_hash)

  def ToProto(self) -> change_pb2.Commit:
    return change_pb2.Commit(
        repository=self.repository,
        git_hash=self.git_hash)


  def __str__(self):
    """Returns an informal short string representation of this Commit."""
    return self.repository + '@' + self.git_hash[:7]

  @property
  def id_string(self):
    """Returns a string that is unique to this repository and git hash."""
    return self.repository + '@' + self.git_hash
