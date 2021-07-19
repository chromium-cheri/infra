# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from PB.recipes.infra.windows_image_builder import windows_image_builder as wib

from recipe_engine.post_process import DropExpectation

DEPS = [
    'windows_scripts_executor',
    'recipe_engine/properties',
    'recipe_engine/json',
]

PROPERTIES = wib.Image


def RunSteps(api, image):
  api.windows_scripts_executor.execute_wib_config(image)


def GenTests(api):
  yield (
      api.test('Fail win image folder creation') + api.properties(
          wib.Image(
              name='win10_2013_x64',
              offline_winpe_customization=wib.OfflineCustomization(
                  name='offline_winpe_2013_x64',
                  winpe_arch=wib.ARCH_X86,
                  offline_customization=[
                      wib.OfflineAction(
                          name='network_setup',
                          files=[
                              wib.AddFile(
                                  name='add_startnet_file',
                                  src='cipd_startnet_path>',
                                  dst='C:\\Windows\\System32\\startnet.cmd',
                              )
                          ])
                  ]))) +
      api.step_data(
          'execute config win10_2013_x64.offline winpe ' +
          'customization offline_winpe_2013_x64.generate ' +
          'windows image folder for x86 in ' +
          '[CACHE]/WinPEImage.Mount wim for ' +
          'modification.PowerShell> Mount wim to ' + '[CACHE]/WinPEImage/mount',
          stdout=api.json.output({
              'Success': False,
              'Command': 'powershell',
              'ErrorInfo': {
                  'Message': 'Failed step'
              }
          })) + api.post_process(DropExpectation))

  yield (api.test('Fail add file step') + api.properties(
      wib.Image(
          name='win10_2020_x64',
          offline_winpe_customization=wib.OfflineCustomization(
              name='offline_winpe_2020_x64',
              winpe_arch=wib.ARCH_AMD64,
              offline_customization=[
                  wib.OfflineAction(
                      name='network_setup',
                      files=[
                          wib.AddFile(
                              name='add_startnet_file',
                              src='cipd_startnet_path>',
                              dst='C:\\Windows\\System32\\startnet.cmd',
                          )
                      ])
              ]))) + api.step_data(
                  'execute config win10_2020_x64.offline ' +
                  'winpe customization offline_winpe_2020_x64.PowerShell> ' +
                  'Add file cipd_startnet_path>',
                  retcode=1,
                  stdout=api.json.output({
                      'stdout_stderr': {
                          'Success': False,
                          'Command': 'powershell',
                          'ErrorInfo': {
                              'Message': 'Failed step',
                          },
                      }
                  })) +
         api.step_data(
             'execute config win10_2020_x64.offline winpe ' +
             'customization offline_winpe_2020_x64.Unmount wim.PowerShell> ' +
             'Unmount wim at [CACHE]/WinPEImage/mount',
             retcode=0,
             stdout=api.json.output({
                 'stdout_stderr': {
                     'Success': True
                 },
             })) + api.post_process(DropExpectation))

  yield (api.test('Happy path') + api.properties(
      wib.Image(
          name='win10_2020_x64',
          offline_winpe_customization=wib.OfflineCustomization(
              name='offline_winpe_2020_x64',
              winpe_arch=wib.ARCH_AMD64,
              offline_customization=[
                  wib.OfflineAction(
                      name='network_setup',
                      files=[
                          wib.AddFile(
                              name='add_startnet_file',
                              src='cipd_startnet_path>',
                              dst='C:\\Windows\\System32\\startnet.cmd',
                          )
                      ])
              ]))) + api.step_data(
                  'execute config win10_2020_x64.offline ' +
                  'winpe customization offline_winpe_2020_x64.PowerShell> ' +
                  'Add file cipd_startnet_path>',
                  retcode=0,
                  stdout=api.json.output({
                      'stdout_stderr': {
                          'Success': True,
                      },
                  })) +
         api.step_data(
             'execute config win10_2020_x64.offline winpe ' +
             'customization offline_winpe_2020_x64.Unmount wim.PowerShell> ' +
             'Unmount wim at [CACHE]/WinPEImage/mount',
             retcode=0,
             stdout=api.json.output({
                 'stdout_stderr': {
                     'Success': True
                 },
             })) + api.post_process(DropExpectation))
