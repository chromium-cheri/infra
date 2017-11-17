# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from gae_libs.pipelines import pipeline_handlers
from libs import analysis_status
from libs.gitiles.gitiles_repository import GitilesRepository
from model import result_status
from model.wf_analysis import WfAnalysis
from model.wf_try_job import WfTryJob
from model.wf_try_job_data import WfTryJobData
from pipelines.compile_failure import (identify_compile_try_job_culprit_pipeline
                                       as culprit_pipeline)
from pipelines.compile_failure import (
    revert_and_notify_compile_culprit_pipeline as revert_pipeline)
from services.compile_failure import compile_try_job
from services.parameters import BuildKey
from services.parameters import CLKey
from services.parameters import CulpritActionParameters
from services.parameters import DictOfCLKeys
from services.parameters import ListOfCLKeys
from waterfall.test import wf_testcase


class IdentifyCompileTryJobCulpritPipelineTest(wf_testcase.WaterfallTestCase):
  app_module = pipeline_handlers._APP

  @mock.patch.object(
      compile_try_job, 'IdentifyCompileTryJobCulprit', return_value=({}, []))
  @mock.patch.object(revert_pipeline, 'RevertAndNotifyCompileCulpritPipeline')
  def testIdentifyCulpritForCompileTryJobNoCulprit(self, mock_revert_pipeline,
                                                   _):
    master_name = 'm'
    builder_name = 'b'
    build_number = 1
    try_job_id = '1'

    pipeline = culprit_pipeline.IdentifyCompileTryJobCulpritPipeline(
        master_name, builder_name, build_number, try_job_id, None)
    pipeline.start()
    self.execute_queued_tasks()
    mock_revert_pipeline.assert_not_called()

  @mock.patch.object(compile_try_job, 'IdentifyCompileTryJobCulprit')
  def testIdentifyCulpritForCompileTryJobSuccess(self, mock_fn):
    master_name = 'm'
    builder_name = 'b'
    build_number = 1
    try_job_id = '1'

    compile_result = {
        'report': {
            'result': {
                'rev1': 'passed',
                'rev2': 'failed'
            },
            'culprit': 'rev2'
        },
        'try_job_id': try_job_id,
    }

    culprits_result = {
        'rev2': {
            'revision': 'rev2',
            'commit_position': 2,
            'url': 'url_2',
            'repo_name': 'chromium'
        }
    }
    mock_fn.return_value = culprits_result, ListOfCLKeys()

    culprits = DictOfCLKeys()
    culprits['rev2'] = CLKey(repo_name='chromium', revision='rev2')
    self.MockGeneratorPipeline(
        pipeline_class=revert_pipeline.RevertAndNotifyCompileCulpritPipeline,
        expected_input=CulpritActionParameters(
            build_key=BuildKey(
                master_name=master_name,
                builder_name=builder_name,
                build_number=build_number),
            culprits=culprits,
            heuristic_cls=ListOfCLKeys()),
        mocked_output=False)
    pipeline = culprit_pipeline.IdentifyCompileTryJobCulpritPipeline(
        master_name, builder_name, build_number, try_job_id, compile_result)
    pipeline.start()
    self.execute_queued_tasks()
