# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from libs.structured_object import StructuredObject


class FlakeTryJobReport(StructuredObject):
  """Represents output of a flake try job."""
  # The isolate sha of the compiled binaries.
  isolated_tests = basestring

  # Info about the try job itself.
  metadata = dict
  previously_cached_revision = basestring
  previously_checked_out_revision = basestring

  # Legacy field returned in try job results.
  # TODO(crbug.com/786518): Remove after switching to merged pipeline.
  result = dict
