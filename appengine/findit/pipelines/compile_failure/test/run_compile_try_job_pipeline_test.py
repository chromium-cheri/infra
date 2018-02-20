# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json
import logging
import mock

from google.appengine.api import taskqueue

from pipelines.compile_failure.run_compile_try_job_pipeline import (
    RunCompileTryJobPipeline)
from waterfall.test import wf_testcase


class RunCompileTryJobPipelineTest(wf_testcase.WaterfallTestCase):

  def testOnTimeout(self):
    pass

  def testRunImpl(self):
    pass

  def testCallbackImpl(self):
    pass
