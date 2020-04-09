# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.
"""Helper functions for project objects."""

from __future__ import print_function
from __future__ import division
from __future__ import absolute_import

from google.appengine.api import app_identity
from framework import gcs_helpers


def ComputeProjectThumbnailUrl(project):
  # type: (proto.project_object.Project) -> str
  """Compute a protorpc project's thumbnail url."""
  bucket_name = app_identity.get_default_gcs_bucket_name()
  gcs_object = project.logo_gcs_id
  return gcs_helpers.SignUrl(bucket_name, gcs_object + '-thumbnail')
