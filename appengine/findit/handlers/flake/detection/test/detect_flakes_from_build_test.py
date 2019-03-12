# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json
import mock
import webapp2

from dto.detect_flakes_from_build_param import DetectFlakesFromBuildParam
from dto.detect_flakes_from_build_param import FlakeBuild
from gae_libs.handlers.base_handler import BaseHandler
from handlers.flake.detection import detect_flakes_from_build
from model.flake.flake_type import FlakeType
from model.flake.flake_type import FLAKE_TYPE_DESCRIPTIONS
from services.flake_detection import detect_flake_occurrences
from waterfall.test.wf_testcase import WaterfallTestCase


class DetectFlakesFromBuildTest(WaterfallTestCase):
  app_module = webapp2.WSGIApplication([
      ('/flake/detection/task/detect-flakes-from-build',
       detect_flakes_from_build.DetectFlakesFromBuild),
  ],
                                       debug=True)

  @mock.patch.object(BaseHandler, 'IsRequestFromAppSelf', return_value=True)
  @mock.patch.object(detect_flake_occurrences, 'ProcessBuildForFlakes')
  def testFlakesDetected(self, mock_detect, _):
    flake_type = FlakeType.CQ_FALSE_REJECTION
    params = DetectFlakesFromBuildParam(
        flake_build=FlakeBuild(
            build_id=123,
            luci_project='luci_project',
            luci_bucket='luci_bucket',
            luci_builder='luci_builder',
            legacy_master_name='leg'
            'acy_master_name',
            legacy_build_number=123,
            gerrit_cl_id=654321),
        flake_type_desc=FLAKE_TYPE_DESCRIPTIONS[flake_type]).ToSerializable()
    response = self.test_app.post(
        '/flake/detection/task/detect-flakes-from-build',
        params=json.dumps(params),
        headers={'X-AppEngine-QueueName': 'task_queue'})
    self.assertEqual(200, response.status_int)

    mock_detect.assert_has_called_once_with(params)
