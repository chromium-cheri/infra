# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json

from gae_libs.handlers.base_handler import BaseHandler
from gae_libs.handlers.base_handler import Permission
from model.flake.flake_type import DESCRIPTION_TO_FLAKE_TYPE

from services.flake_detection import detect_flake_occurrences


class DetectFlakesFromBuild(BaseHandler):
  PERMISSION_LEVEL = Permission.APP_SELF

  def HandlePost(self):
    body = json.loads(self.request.body)
    build_urlsafe_key = body.get('build_urlsafe_key')
    flake_type = DESCRIPTION_TO_FLAKE_TYPE.get(body.get('flake_type'))
    assert build_urlsafe_key and flake_type, 'No build key to start the task!'

    detect_flake_occurrences.ProcessBuildForFlakes(build_urlsafe_key,
                                                   flake_type)
