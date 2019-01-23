# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Fixes builds in the datastore.

This code changes each time something needs to be migrated once.
"""

import logging
import copy

from google.appengine.ext import ndb

from components import utils

import bulkproc

PROC_NAME = 'fix_builds'

bulkproc.register(
    PROC_NAME,
    lambda keys, _payload: _fix_builds(keys),
    keys_only=True,
)


def launch():  # pragma: no cover
  bulkproc.start(PROC_NAME)


def _fix_builds(build_keys):  # pragma: no cover
  res_iter = utils.async_apply(build_keys, _fix_build_async, unordered=True)
  # async_apply returns an iterator. We need to traverse it, otherwise nothing
  # will happen.
  for _ in res_iter:
    pass


@ndb.transactional_tasklet
def _fix_build_async(build_key):  # pragma: no cover
  build = yield build_key.get_async()
  if not build:
    return

  orig = copy.deepcopy(build.proto)
  import api
  tags, gitiles_commit, gerrit_changes = api.parse_v1_tags(build.initial_tags)

  build.proto.ClearField('tags')
  build.proto.input.ClearField('gitiles_commit')
  build.proto.input.ClearField('gerrit_changes')

  build.proto.tags.extend(tags)
  if gitiles_commit:
    build.proto.input.gitiles_commit.CopyFrom(gitiles_commit)
  build.proto.input.gerrit_changes.extend(gerrit_changes)

  if build.proto != orig:
    logging.info(
        'Updating build %s\nOrig: %s\nNew: %s', build.key.id(), orig,
        build.proto
    )
    yield build.put_async()
