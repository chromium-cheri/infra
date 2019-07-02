# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from buildbucket_proto.build_pb2 import Build

from findit_v2.services.project_api import ProjectAPI
from findit_v2.services.failure_type import StepTypeEnum
from waterfall.test import wf_testcase


class MockedProjectAPI(ProjectAPI):

  def GetCompileFailures(self, *_):
    return 'compile'

  def ClassifyStepType(self, *_):
    pass

  def GetRerunBuilderId(self, _):
    pass


class ProjectAPITest(wf_testcase.TestCase):

  def testGetFailuresInBuildForCompile(self):
    project_api = MockedProjectAPI()
    self.assertEqual(
        'compile', project_api.GetFailuresInBuild(None, [],
                                                  StepTypeEnum.COMPILE))

  def testGetFailuresInBuildForUnsupportedStep(self):
    project_api = MockedProjectAPI()
    build = Build(id=123)
    self.assertIsNone(
        project_api.GetFailuresInBuild(build, [], StepTypeEnum.INFRA))
