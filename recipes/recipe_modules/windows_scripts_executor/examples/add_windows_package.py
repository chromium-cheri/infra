# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from PB.recipes.infra.windows_image_builder import windows_image_builder as wib
from PB.recipes.infra.windows_image_builder import (windows_image_common as
                                                    common)
from PB.recipes.infra.windows_image_builder import (offline_winpe_customization
                                                    as winpe)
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
  api.windows_scripts_executor.download_wib_artifacts()
  api.windows_scripts_executor.execute_wib_config(image)
  api.path.mock_add_paths('[CACHE]\\WinPEImage\\media\\sources\\boot.wim')
  api.windows_scripts_executor.upload_wib_artifacts()


def GenTests(api):

  INSTALL_FILE_NO_ARGS = common.Action(
      add_windows_package=common.AddWindowsPackage(
          name='add cipd',
          src=sources.Src(
              cipd_src=sources.CIPDSrc(
                  package='infra/files/cipd-1',
                  refs='latest',
                  platform='windows-amd64',
              ),),
      ))

  INSTALL_FILE_ARGS = common.Action(
      add_windows_package=common.AddWindowsPackage(
          name='add cipd',
          src=sources.Src(
              cipd_src=sources.CIPDSrc(
                  package='infra/files/cipd-1',
                  refs='latest',
                  platform='windows-amd64',
              ),),
          args=['-IgnoreCheck']))

  key = '82db41f183c1addbd1b7a2f9ec5a5e2cac46744a5a68f153dbf7ee76327cc491'
  image = 'win10_2013_x64'
  customization = 'offline_winpe_2013_x64'

  yield (api.test('Test Add-WindowsPackage no args', api.platform('win', 64)) +
         api.properties(
             t.WPE_IMAGE(image, wib.ARCH_X86, customization, 'add pkg no args',
                         [INSTALL_FILE_NO_ARGS])) +
         t.INSTALL_FILE(api, 'add cipd', image, customization) +
         t.MOCK_WPE_INIT_DEINIT_SUCCESS(api, key, 'x86', image, customization) +
         api.post_process(StatusSuccess) +  # Check if it is success
         api.post_process(DropExpectation))

  yield (api.test('Test Add-WindowsPackage with args', api.platform(
      'win', 64)) + api.properties(
          t.WPE_IMAGE(image, wib.ARCH_X86, customization, 'add pkg no args',
                      [INSTALL_FILE_ARGS])) +
         t.MOCK_WPE_INIT_DEINIT_SUCCESS(api, key, 'x86', image, customization) +
         t.INSTALL_FILE(api, 'add cipd', image, customization) +
         api.post_process(StatusSuccess) +  # Check if it is success
         api.post_process(DropExpectation))

  yield (api.test('Test Add-WindowsPackage with args (Failure)',
                  api.platform('win', 64)) + api.properties(
                      t.WPE_IMAGE(image, wib.ARCH_X86, customization,
                                  'add pkg no args', [INSTALL_FILE_ARGS])) +
         t.MOCK_WPE_INIT_DEINIT_FAILURE(api, 'x86', image, customization) +
         t.INSTALL_FILE(api, 'add cipd', image, customization, success=False) +
         api.post_process(StatusFailure) +  # Assert failure
         api.post_process(DropExpectation))
