# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from libs.structured_object import StructuredObject


class DetectFlakesFromFlakyCQBuildParam(StructuredObject):
  """Inputs of a task to detect a type of flakes from a build."""
  build_id = int
  flake_type_desc = basestring
