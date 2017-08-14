# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from gae_libs.pipeline_wrapper import pipeline_handlers
from model.wf_analysis import WfAnalysis
from waterfall import buildbot
from waterfall import base_extract_signal_pipeline
from waterfall.base_extract_signal_pipeline import BaseExtractSignalPipeline
from waterfall.test import wf_testcase

ABC_TEST_FAILURE_LOG = """
    ...
    ../../content/common/gpu/media/v4l2_video_encode_accelerator.cc:306:12:
    ...
"""


class BaseExtractSignalPipelineTest(wf_testcase.WaterfallTestCase):
  app_module = pipeline_handlers._APP

  def _CreateAndSaveWfAnanlysis(self, master_name, builder_name, build_number):
    analysis = WfAnalysis.Create(master_name, builder_name, build_number)
    analysis.put()

  def testExtractStorablePortionOfLogWithSmallLogData(self):
    self.mock(BaseExtractSignalPipeline, 'LOG_DATA_BYTE_LIMIT', 500)
    lines = [str(i) * 99 for i in range(3)]
    log_data = '\n'.join(lines)
    expected_result = log_data
    result = base_extract_signal_pipeline.ExtractStorablePortionOfLog(log_data)
    self.assertEqual(expected_result, result)

  def testExtractStorablePortionOfLogWithBigLogData(self):
    self.mock(BaseExtractSignalPipeline, 'LOG_DATA_BYTE_LIMIT', 500)
    lines = [str(9 - i) * 99 for i in range(9)]
    log_data = '\n'.join(lines)
    expected_result = '\n'.join(lines[-5:])
    result = base_extract_signal_pipeline.ExtractStorablePortionOfLog(log_data)
    self.assertEqual(expected_result, result)

  def testExtractStorablePortionOfNinjaInfoLogWithBigLogData(self):
    self.mock(BaseExtractSignalPipeline, 'LOG_DATA_BYTE_LIMIT', 500)
    lines = [str(9 - i) * 99 for i in range(9)]
    log_data = '\n'.join(lines)
    result = base_extract_signal_pipeline.ExtractStorablePortionOfLog(
        log_data, True)
    self.assertEqual('', result)

  @mock.patch.object(buildbot, 'GetStepLog', return_value=ABC_TEST_FAILURE_LOG)
  def testGetStdoutLog(self, _):
    master_name = 'm'
    builder_name = 'b'
    build_number = 123
    step_name = 'abc_test'

    self.assertEqual(ABC_TEST_FAILURE_LOG,
                     base_extract_signal_pipeline.GetStdoutLog(
                         master_name, builder_name, build_number, step_name,
                         None))

  def testSaveSignalInAnalysis(self):
    master_name = 'm'
    builder_name = 'b'
    build_number = 123
    self._CreateAndSaveWfAnanlysis(master_name, builder_name, build_number)
    signals = {'a': 'b'}
    base_extract_signal_pipeline.SaveSignalInAnalysis(master_name, builder_name,
                                                      build_number, signals)
    analysis = WfAnalysis.Get(master_name, builder_name, build_number)
    self.assertEqual(signals, analysis.signals)

  def testCanRunPipeline(self):
    failure_info = {'failed': True, 'chromium_revision': 'rev'}

    pipeline = BaseExtractSignalPipeline()
    self.assertTrue(pipeline._CanRunPipeline(failure_info))
