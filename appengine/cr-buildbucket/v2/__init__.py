# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""V2-specific code.

This module contains Buildbucket v2 specific code, while the rest of the
code in this app is v1. In particular, this file implements a function that
converts a v1 Build datastore entity to buildbucket.v2.Build message.
"""

from . import builds
from . import errors
from .builds import build_to_v2_partial
from .steps import parse_steps
import model


def build_to_v2(build, build_ann):  # pragma: no cover
  """Converts a datastore build to a v2 Build message.

  Args:
    build: a model.Build
    build_ann: a model.BuildAnnotation

  Returns:
    proto.build_pb2.Build message.
  """
  build_v2 = build_to_v2_partial(build)
  if build_ann:
    build_v2.steps.extend(parse_steps(build_ann))
  return build_v2
