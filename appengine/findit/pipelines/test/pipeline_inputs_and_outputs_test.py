# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json
import logging
import mock

from pipelines.pipeline_inputs_and_outputs import BuildKey
from pipelines.pipeline_inputs_and_outputs import CLKey
from pipelines.pipeline_inputs_and_outputs import (
    RevertAndNotifyCulpritPipelineInput)
from waterfall.test import wf_testcase


class PipelineInputsAndOutputs(wf_testcase.WaterfallTestCase):

  def testRevertAndNotifyCulpritPipelineInputFromDict(self):
    cl_key_dict = {
        'repo_name': 'chromium'.decode('utf-8'),
        'revision': 'rev1'.decode('utf-8')
    }
    data = {
        'build_key': {
            'master_name': 'm'.decode('utf-8'),
            'builder_name': 'b'.decode('utf-8'),
            'build_number': 123},
        'culprits': {
            'rev1': cl_key_dict
        },
        'heuristic_cls': [cl_key_dict]
    }

    instance = RevertAndNotifyCulpritPipelineInput.FromDict(data)
    self.assertEqual(
        BuildKey(master_name='m'.decode('utf-8'),
                 builder_name='b'.decode('utf-8'),
                 build_number=123),
        instance.build_key)

    cl_key_instance = CLKey(repo_name='chromium'.decode('utf-8'),
                            revision='rev1'.decode('utf-8'))
    self.assertDictEqual({'rev1': cl_key_instance}, instance.culprits)
    self.assertListEqual([cl_key_instance], instance.heuristic_cls)

  @mock.patch.object(logging, 'error')
  def testRevertAndNotifyCulpritPipelineInputFromDictWrongDict(self, mock_log):
    cl_key_dict = {
        'repo_name': 'chromium'.decode('utf-8'),
        'revision': 'rev1'.decode('utf-8')
    }
    data = {
        'build_key': {
            'master_name': 'm'.decode('utf-8'),
            'builder_name': 'b'.decode('utf-8'),
            'build_number': 123},
        'culprits': {
            'rev1': {'repo_name': 'chromium'}
        },
        'heuristic_cls': [cl_key_dict]
    }

    instance = RevertAndNotifyCulpritPipelineInput.FromDict(data)
    self.assertIsNone(instance)
    mock_log.assert_called_once_with(
        '%s cannot be converted to CLKey object.' % json.dumps(
            {'repo_name': 'chromium'}))

  @mock.patch.object(logging, 'error')
  def testRevertAndNotifyCulpritPipelineInputFromListWrongDict(self, mock_log):
    cl_key_dict = {
        'repo_name': 'chromium'.decode('utf-8'),
        'revision': 'rev1'.decode('utf-8')
    }
    data = {
        'build_key': {
            'master_name': 'm'.decode('utf-8'),
            'builder_name': 'b'.decode('utf-8'),
            'build_number': 123},
        'culprits': {
            'rev1': cl_key_dict
        },
        'heuristic_cls': [{'repo_name': 'chromium'}]
    }

    instance = RevertAndNotifyCulpritPipelineInput.FromDict(data)
    self.assertIsNone(instance)
    mock_log.assert_called_once_with(
        '%s cannot be converted to CLKey object.' % json.dumps(
            {'repo_name': 'chromium'}))