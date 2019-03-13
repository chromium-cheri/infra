# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Detects a type of flakes from a flaky CQ build.

Supported flake types:
  - FlakeType.CQ_FALSE_REJECTION
  - FlakeType.RETRY_WITH_PATCH

"""

import json

from dto.detect_flakes_from_build_param import DetectFlakesFromFlakyCQBuildParam
from gae_libs.handlers.base_handler import BaseHandler
from gae_libs.handlers.base_handler import Permission

from services.flake_detection import detect_flake_occurrences


class DetectFlakesFromFlakyCQBuild(BaseHandler):
  PERMISSION_LEVEL = Permission.APP_SELF

  def HandlePost(self):
    params = json.loads(self.request.body)
    detect_flake_occurrences.ProcessBuildForFlakes(
        DetectFlakesFromFlakyCQBuildParam.FromSerializable(params))
