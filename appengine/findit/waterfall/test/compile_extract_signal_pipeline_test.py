# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json
import mock

from common.waterfall import failure_type
from gae_libs.pipeline_wrapper import pipeline_handlers
from model.wf_analysis import WfAnalysis
from model.wf_step import WfStep
from waterfall import buildbot
from waterfall import compile_extract_signal_pipeline
from waterfall import waterfall_config
from waterfall.compile_extract_signal_pipeline import (
    CompileExtractSignalPipeline)
from waterfall.test import wf_testcase

COMPILE_FAILURE_LOG = json.dumps({
    'failures': [{
        'output_nodes': ['a/b.o'],
        'rule': 'CXX',
        'output': '',
        'dependencies': ['../../b.h', '../../b.c']
    }]
})

COMPILE_FAILURE_INFO = {
    'master_name': 'm',
    'builder_name': 'b',
    'build_number': 123,
    'failed': True,
    'chromium_revision': 'a_git_hash',
    'failure_type': failure_type.COMPILE,
    'failed_steps': {
        'compile': {
            'last_pass': 122,
            'current_failure': 123,
            'first_failure': 123,
        }
    }
}


class CompileExtractSignalPipelineTest(wf_testcase.WaterfallTestCase):
  app_module = pipeline_handlers._APP

  def _CreateAndSaveWfAnanlysis(self, master_name, builder_name, build_number):
    analysis = WfAnalysis.Create(master_name, builder_name, build_number)
    analysis.put()

  @mock.patch.object(buildbot, 'GetStepLog', return_value=COMPILE_FAILURE_LOG)
  def testGetCompileStepSignalFromStepLog(self, _):
    master_name = 'm'
    builder_name = 'b'
    build_number = 123

    self._CreateAndSaveWfAnanlysis(master_name, builder_name, build_number)

    pipeline = CompileExtractSignalPipeline()
    signals = pipeline.run(COMPILE_FAILURE_INFO)

    expected_failed_edges = [{
        'output_nodes': ['a/b.o'],
        'rule': 'CXX',
        'dependencies': ['b.h', 'b.c']
    }]

    self.assertEqual(expected_failed_edges, signals['compile']['failed_edges'])

  def testBailOutIfNotCompileFailure(self):
    failure_info = {
        'failed': True,
        'failure_type': failure_type.TEST,
        'chromium_revision': '00baf00ba',
    }
    expected_signals = {}

    pipeline = CompileExtractSignalPipeline()
    signals = pipeline.run(failure_info)
    self.assertEqual(expected_signals, signals)

  def testGetFailureLogStepHasLog(self):
    master_name = 'm'
    builder_name = 'b'
    build_number = 123

    step = WfStep.Create(master_name, builder_name, build_number, 'compile')
    step.log_data = COMPILE_FAILURE_LOG
    step.put()

    self.assertEqual(COMPILE_FAILURE_LOG,
                     compile_extract_signal_pipeline._GetFailureLog(
                         master_name, builder_name, build_number, 'compile',
                         None))

  @mock.patch.object(buildbot, 'GetStepLog')
  def testGetFailureLogGetNinjaOutputFail(self, mock_log):
    master_name = 'm'
    builder_name = 'b'
    build_number = 123

    mock_log.side_effect = [None, COMPILE_FAILURE_LOG]

    self.assertEqual(COMPILE_FAILURE_LOG,
                     compile_extract_signal_pipeline._GetFailureLog(
                         master_name, builder_name, build_number, 'compile',
                         None))

  @mock.patch.object(buildbot, 'GetStepLog', return_value=COMPILE_FAILURE_LOG)
  @mock.patch.object(waterfall_config, 'GetDownloadBuildDataSettings')
  def testGetFailureLogUseStdout(self, mock_config, _):
    master_name = 'm'
    builder_name = 'b'
    build_number = 123

    mock_config.return_value = {'use_ninja_output_log': False}

    self.assertEqual(COMPILE_FAILURE_LOG,
                     compile_extract_signal_pipeline._GetFailureLog(
                         master_name, builder_name, build_number, 'compile',
                         None))
