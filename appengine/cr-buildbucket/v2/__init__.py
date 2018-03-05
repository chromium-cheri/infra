# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""V2-specific code.

This module contains Buildbucket v2 specific code, while the rest of the
code in this app is v1. In particular, this file implements a function that
converts a v1 Build datastore entity to buildbucket.v2.Build message.
"""

from google.appengine.ext import ndb

from . import builds
from . import errors
from . import steps
from .builds import BUILDER_PARAMETER


@ndb.tasklet
def build_to_v2_async(build):  # pragma: no cover
  """Converts a model.Build to a build_pb.Build.

  Makes RPCs to fetch details, not present in the given model.Build.

  Returns:
    Tuple (build, last_steps) where build is build_pb.Build and last_steps is
    True if the returned steps are the last version; False is steps
    may change in the future.

  Raises errors.UnsupportedBuild if build is not eligible for conversion.
  """
  steps_fut = steps.fetch_steps_async(build)

  ret = builds.build_to_v2_partial(build)

  build_steps, last_steps = yield steps_fut
  ret.steps.extend(build_steps)
  raise ndb.Return(ret, last_steps)
