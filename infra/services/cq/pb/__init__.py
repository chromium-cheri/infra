# Copyright (c) 2012 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Protobufs used by CQ."""


import os
import sys


# Hack because generated protobuf .py files use
#   from go.chromium.org.... import
# instead of
#   from .go.chromium.org.... import
this_dir = os.path.dirname(os.path.abspath(__file__))
if this_dir not in sys.path:
  sys.path.append(this_dir)


# TODO(tandrii): rename to config.
from .go.chromium.org.luci.cq.api.config.v2 import cq_pb2

from .go.chromium.org.luci.cq.api.recipe.v1 import cq_pb2 as cq_recipe_pb2
from .go.chromium.org.luci.buildbucket.proto import common_pb2 as bb_common_pb2
