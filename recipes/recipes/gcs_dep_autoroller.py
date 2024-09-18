# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine import post_process

from PB.recipes.infra import gcs_dep_autoroller as gcs_dep_autoroller_pb

DEPS = [
    'recipe_engine/file',
    'recipe_engine/path',
    'recipe_engine/raw_io',
    'recipe_engine/step',
    'recipe_engine/properties',
    'depot_tools/bot_update',
    'depot_tools/gclient',
    'depot_tools/git',
    'depot_tools/depot_tools',
]

PROPERTIES = gcs_dep_autoroller_pb.Inputs


def RunSteps(api, inputs):
  source_dir = api.path.cleanup_dir / 'source_repo'
  destination_dir = api.path.cleanup_dir / 'destination_repo'

  api.git.checkout(
      inputs.source_url,
      submodules=False,
      file_name='DEPS',
      ref='refs/heads/main',
      depth=1,
      dir_path=source_dir)

  api.git.checkout(
      inputs.destination_url,
      submodules=False,
      file_name='DEPS',
      ref='refs/heads/main',
      depth=1,
      dir_path=destination_dir)

  source_packages = inputs.source_packages.split(',')
  source_packages_command_input = []
  destination_packages = inputs.destination_packages.split(',')
  destination_packages_command_input = []
  assert len(source_packages) == len(destination_packages)
  for i in range(len(source_packages)):
      source_packages_command_input.append('--source-package')
      source_packages_command_input.append(source_packages[i])
      destination_packages_command_input.append('--destination-package')
      destination_packages_command_input.append(destination_packages[i])

  api.step('roll_downstream_gcs_deps_script', [
      api.depot_tools.roll_downstream_gcs_deps_path,
      '--source-deps',
      source_dir / '/DEPS',
      '--destination-deps',
      destination_dir / '/DEPS',
      *source_packages_command_input,
      *destination_packages_command_input,
  ])

  def step_test_data():
    destination_rel_path = api.path.relpath(destination_dir / '/DEPS')
    return api.raw_io.test_api.stream_output_text(
        f'diff --git a/{destination_rel_path}'
        f' b/{destination_rel_path}')

  diff_step = api.git(
      'diff', stdout=api.raw_io.output_text(), step_test_data=step_test_data)
  diff_step.presentation.logs['stdout'] = diff_step.stdout


def GenTests(api):
  yield api.test(
      'basic',
      api.properties(
          source_url='https://chromium.googlesource.com/chromium/src.git',
          destination_url='https://pdfium.googlesource.com/pdfium.git',
      ),
      api.post_process(post_process.DropExpectation),
  )
