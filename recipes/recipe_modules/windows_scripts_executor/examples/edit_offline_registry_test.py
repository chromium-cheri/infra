# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from PB.recipes.infra.windows_image_builder import windows_image_builder as wib

from recipe_engine.post_process import DropExpectation, StatusFailure
from recipe_engine.post_process import StatusSuccess, StepCommandRE

DEPS = [
    'windows_scripts_executor',
    'recipe_engine/properties',
    'recipe_engine/platform',
    'recipe_engine/json',
]

PROPERTIES = wib.EditOfflineRegistry


def RunSteps(api, a_file):
  api.windows_scripts_executor.edit_offline_registry(a_file)


def GenTests(api):
  ACTION_EDIT_OFFLINE_REGISTRY_TAMPER_PROTECTION = wib.Action(
      edit_registry=wib.EditOfflineRegistry(
        name='edit tamper protection',
        reg_hive_file='Windows\System32\Config\software',
        reg_key_path='Microsoft\Windows Defender\Features',
        property_name='TamperProtection',
        property_value='0',
        property_type='DWord',
      )
    )

  EDIT_OFFLINE_REGISTRY_TAMPER_PROTECTION_PASS = api.step_data(
      'Edit Offline Registry Key Features and Property TamperProtection',
      stdout=api.json.output({
          'results': {
              'Success': True
          },
      })
    )

  EDIT_OFFLINE_REGISTRY_TAMPER_PROTECTION_FAIL = api.step_data(
      'Edit Offline Registry Key Features and Property TamperProtection',
      stdout=api.json.output({
          'results': {
              'Success': False,
              'Command': 'powershell',
              'ErrorInfo': {
                  'Message': 'Failed step'
              },
          }
      })
    )

  edit_offline_registry_action_fail_list = [
    # name of the test
    api.test('Edit Offline Registry Action Fail', api.platform('win', 64)),

    # properties to pass the test
    api.properties(wib.EditOfflineRegistry(
      ACTION_EDIT_OFFLINE_REGISTRY_TAMPER_PROTECTION)
    ),

    # expected stdout of the test
    EDIT_OFFLINE_REGISTRY_TAMPER_PROTECTION_FAIL,

    # expected recipe status
    api.post_process(StatusFailure),

    # additional test options
    api.post_process(DropExpectation),
  ]
  yield (edit_offline_registry_action_fail_list)

  edit_offline_registry_action_pass_list = [
    # name of the test
    api.test('Edit Offline Registry Action Success', api.platform('win', 64)),

    # properties to pass the test
    api.properties(wib.EditOfflineRegistry(
      ACTION_EDIT_OFFLINE_REGISTRY_TAMPER_PROTECTION)
    ),

    # expected stdout of the test
    EDIT_OFFLINE_REGISTRY_TAMPER_PROTECTION_PASS,

    # expected recipe status
    api.post_process(StatusSuccess),

    # additional test options
    api.post_process(DropExpectation),
  ]
  yield (edit_offline_registry_action_pass_list)