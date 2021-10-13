# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from PB.recipes.infra.windows_image_builder import (offline_winpe_customization
                                                    as winpe)
from PB.recipes.infra.windows_image_builder import windows_image_builder as wib
from PB.recipes.infra.windows_image_builder import (windows_image_common as
                                                    common)
from PB.recipes.infra.windows_image_builder import sources

from recipe_engine.post_process import DropExpectation, StatusFailure
from recipe_engine.post_process import StatusSuccess, StepCommandRE
from RECIPE_MODULES.infra.windows_scripts_executor import test_helper as t

DEPS = [
    'windows_scripts_executor',
    'recipe_engine/path',
    'recipe_engine/properties',
    'recipe_engine/platform',
    'recipe_engine/json',
]

PROPERTIES = wib.Image


def RunSteps(api, image):
  api.windows_scripts_executor.init(image)
  api.windows_scripts_executor.pin_all_sources()
  api.windows_scripts_executor.gen_cannonical_configs(image)
  api.path.mock_add_paths(
      '[CACHE]\\CIPDPkgs\\resolved-instance_id-of-latest----------' +
      '\\infra\\files\\cipd-1\\windows-amd64')
  api.path.mock_add_paths(
      '[CACHE]\\CIPDPkgs\\resolved-instance_id-of-latest----------' +
      '\\infra\\files\\cipd-2\\windows-amd64')
  api.windows_scripts_executor.download_wib_artifacts()
  api.windows_scripts_executor.execute_wib_config(image)
  api.path.mock_add_paths('[CACHE]\\WinPEImage\\media\\sources\\boot.wim')
  api.windows_scripts_executor.upload_wib_artifacts()


def GenTests(api):
  ACTION_ADD_CIPD_1 = common.Action(
      add_file=common.AddFile(
          name='add cipd-1',
          src=sources.Src(
              cipd_src=sources.CIPDSrc(
                  package='infra/files/cipd-1',
                  refs='latest',
                  platform='windows-amd64',
              ),),
          dst='Windows\\Users\\',
      ))

  ACTION_ADD_CIPD_2 = common.Action(
      add_file=common.AddFile(
          name='add cipd-2',
          src=sources.Src(
              cipd_src=sources.CIPDSrc(
                  package='infra/files/cipd-2',
                  refs='latest',
                  platform='windows-amd64',
              ),),
          dst='Windows\\Users\\',
      ))

  image = 'cipd_test'
  customization = 'cipd_add_file'
  key = '835663538df204d1d6ba072b185850ba502e4520fddbfe2262562596511368af'

  yield (api.test('Test cipd pin and download package', api.platform(
      'win', 64)) + api.properties(
          t.WPE_IMAGE(image, wib.ARCH_X86, customization, 'add pkg from cipd',
                      [ACTION_ADD_CIPD_1])) +
         t.MOCK_WPE_INIT_DEINIT_SUCCESS(api, key, 'x86', image, customization) +
         t.ADD_CIPD_FILE(api, 'infra\\files\\cipd-1', 'windows-amd64', image,
                         customization) + api.post_process(StatusSuccess) +
         api.post_process(DropExpectation))

  yield (api.test(
      'Test cipd pin and download packages in single action',
      api.platform('win', 64)) + api.properties(
          t.WPE_IMAGE(image, wib.ARCH_X86, customization, 'add pkg from cipd',
                      [ACTION_ADD_CIPD_1, ACTION_ADD_CIPD_2])) +
         t.MOCK_WPE_INIT_DEINIT_SUCCESS(api, key, 'x86', image, customization) +
         t.ADD_CIPD_FILE(api, 'infra\\files\\cipd-1', 'windows-amd64', image,
                         customization) +
         t.ADD_CIPD_FILE(api, 'infra\\files\\cipd-2', 'windows-amd64', image,
                         customization) + api.post_process(StatusSuccess) +
         api.post_process(DropExpectation))

  yield (api.test(
      'Test cipd pin and download packages in multiple actions',
      api.platform('win', 64)
  ) + api.properties(
      wib.Image(
          name=image,
          arch=wib.ARCH_X86,
          customizations=[
              wib.Customization(
                  offline_winpe_customization=winpe.OfflineWinPECustomization(
                      name=customization,
                      offline_customization=[
                          common.OfflineAction(
                              name='add files-1',
                              actions=[ACTION_ADD_CIPD_1, ACTION_ADD_CIPD_2]),
                          common.OfflineAction(
                              name='add files-2', actions=[ACTION_ADD_CIPD_1])
                      ]))
          ])) +
         t.MOCK_WPE_INIT_DEINIT_SUCCESS(api, key, 'x86', image, customization) +
         t.ADD_CIPD_FILE(api, 'infra\\files\\cipd-1', 'windows-amd64', image,
                         customization) +
         t.ADD_CIPD_FILE(api, 'infra\\files\\cipd-1', 'windows-amd64 (2)',
                         image, customization) +
         t.ADD_CIPD_FILE(api, 'infra\\files\\cipd-2', 'windows-amd64', image,
                         customization) + api.post_process(StatusSuccess) +
         api.post_process(DropExpectation))
