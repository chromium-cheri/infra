# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""An example of using Remote API to query datastore on live App Engine."""

import os
import sys

# Append path of Findit root directory to import remote_api.
_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
sys.path.insert(0, _FINDIT_DIR)

# During importing, sys.path will be setup appropriately.
from local_libs import remote_api  # pylint: disable=W
# Set up the Remote API to use services on the live App Engine.
remote_api.EnableFinditRemoteApi()

from libs.list_of_basestring import ListOfBasestring
from pipelines.flake_failure.run_flake_try_job_pipeline import RunFlakeTryJobParameters
from services.flake_failure import flake_try_job

dimensions = ListOfBasestring()
for i in ["os:Windows","cpu:x86-64","pool:luci.chromium.findit"]:
  dimensions.append(i)
parameters = RunFlakeTryJobParameters(
    analysis_urlsafe_key='ag9zfmZpbmRpdC1mb3ItbWVy-AELEhdNYXN0ZXJGbGFrZUFuYWx5c2lzUm9vdCLBAWNocm9taXVtLndpbi9XaW4xMCBUZXN0cyB4NjQvMjc0NzMvYnJvd3Nlcl90ZXN0cyBvbiBXaW5kb3dzLTEwLTE1MDYzL1EyaHliMjFsVFdsdFpVaGhibVJzWlhKV2FXVjNRbkp2ZDNObGNsQnNkV2RwYmxOamNtOXNiRlJsYzNRdVQzWmxjbk5qY205c2JFTnZiblJ5YjJ4c1pYSlRaV1Z6UTI5dWMzVnRaV1JUWTNKdmJHeHpTVzVIZFdWemRBPT0MCxITTWFzdGVyRmxha2VBbmFseXNpcxgBDA',
    revision='87be4f7a88fe416a185f3869509693142b0e80e0',
    flake_cache_name='builder_a7f1bdf3de403ac166f5d3269d364ca0fdde71a28e380ee635895406d4bbf887_flake',
    dimensions=dimensions,
    isolate_target_name='base_unittests',
    urlsafe_try_job_key='ag9zfmZpbmRpdC1mb3ItbWVy9gELEgtGbGFrZVRyeUpvYiLkAWNocm9taXVtLndpbi9XaW4xMCBUZXN0cyB4NjQvYnJvd3Nlcl90ZXN0cyBvbiBXaW5kb3dzLTEwLTE1MDYzL1EyaHliMjFsVFdsdFpVaGhibVJzWlhKV2FXVjNRbkp2ZDNObGNsQnNkV2RwYmxOamNtOXNiRlJsYzNRdVQzWmxjbk5qY205c2JFTnZiblJ5YjJ4c1pYSlRaV1Z6UTI5dWMzVnRaV1JUWTNKdmJHeHpTVzVIZFdWemRBPT0vODdiZTRmN2E4OGZlNDE2YTE4NWYzODY5NTA5NjkzMTQyYjBlODBlMAw',
)

print flake_try_job.ScheduleFlakeTryJob(parameters, None)
