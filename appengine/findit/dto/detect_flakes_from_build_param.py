# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from libs.structured_object import StructuredObject


class FlakeBuild(StructuredObject):
  """Represents a build with flake occurrences."""
  
  gerrit_cl_id = int
  luci_project = basestring
  luci_bucket = basestring
  luci_builder = basestring
  build_id = int
  legacy_master_name = basestring
  legacy_build_number = int


class DetectFlakesFromBuildParam(StructuredObject):
  """Inputs of a task to detect a type of flakes from a build."""
  flake_build = FlakeBuild
  flake_type_desc = basestring
