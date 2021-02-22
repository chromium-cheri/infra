# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Fixes the legacy status of builds in the datastore."""

from google.appengine.ext import ndb

import bulkproc
import logging
import model

PROC_NAME = 'fix_legacy_status'

bulkproc.register(
    PROC_NAME,
    lambda keys, _payload: _fix_legacy_build_status(keys),
)


def launch():  # pragma: no cover
  bulkproc.start(PROC_NAME)


def _fix_legacy_build_status(builds):  # pragma: no cover
  to_put = []
  for b in builds:
    needUpdate = (
        b.status_legacy == model.BuildStatus.SCHEDULED and b.is_ended()
    )
    if needUpdate:
      b.update_v1_status_fields()
      toUpdate.append(b)

  logging.info('fixing the legacy status of %d builds' % len(to_put))
  yield ndb.put_multi_async(to_put)
