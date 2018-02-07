# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


from services.parameters import CulpritActionParameters
from services.test_failure import test_culprit_action
from waterfall.test import wf_testcase


class TestCulpritActionTest(wf_testcase.WaterfallTestCase):
  def testGetCulpritsShouldBeAutoReverted(self):
    master_name = 'm'
    builder_name = 'b'
    build_number = 123
    parameters_dict = {
        'build_key': {
            'master_name': master_name,
            'builder_name': builder_name,
            'build_number': build_number
        },
        'culprits': {
            'rev1': {
                'repo_name': 'chromium',
                'revision': 'rev1'
            },
            'rev2': {
              'repo_name': 'chromium',
              'revision': 'rev2'
            },
        },
        'heuristic_cls': [
            {
                'repo_name': 'chromium',
                'revision': 'rev1'
            },
            {
                'repo_name': 'chromium',
                'revision': 'rev3'
            }
        ]
    }
    parameters = CulpritActionParameters.FromSerializable(parameters_dict)

    expected_can_revert_culprit_list = [
        {
          'repo_name': 'chromium',
          'revision': 'rev1'
        }
    ]

    self.assertEqual(expected_can_revert_culprit_list,
                     test_culprit_action.GetCulpritsShouldBeAutoReverted(
                        parameters).ToSerializable())