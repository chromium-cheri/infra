# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from pipelines import pipeline_inputs_and_outputs
from waterfall.test import wf_testcase


class PipelineInputsAndOutputsTest(wf_testcase.WaterfallTestCase):

  def testBuildKey(self):
    build_key = pipeline_inputs_and_outputs.BuildKey(
        master_name='m', builder_name='b', build_number=1)
    self.assertEqual(('m', 'b', 1), build_key.GetValues())
