# Copyright 2025 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from PB.recipes.infra import stable_version_roller as stable_version_roller_pb

PYTHON_VERSION_COMPATIBILITY = 'PY3'

DEPS = [
    'depot_tools/git',
    'depot_tools/git_cl',
    'recipe_engine/context',
    'recipe_engine/file',
    'recipe_engine/json',
    'recipe_engine/path',
    'recipe_engine/properties',
    'recipe_engine/url',
    # infra_checkout is removed as it's not strictly needed for this recipe's core task
]

PROPERTIES = stable_version_roller_pb.Inputs

# Path to the recovery_versions.json file in the config repo.
RECOVERY_VERSIONS_PATH = 'chromeos/recovery_versions.json'
CONFIG_REPO_URL = 'https://chrome-internal.googlesource.com/chromeos/infra/config'


def RunSteps(api, props):
  """Rolls stable Android versions for Clank devices."""
  # Checkout the config repo where recovery_versions.json is stored.
  config_checkout_path = api.path.cache_dir / 'config_checkout'
  api.git.checkout(
      CONFIG_REPO_URL, ref='main', dir_path=config_checkout_path)

  versions_to_update = {} # Store board -> pool -> version

  for task in props.roll_tasks:
    build_id = None
    source_details = task.build_source
    output_target = task.output_target

    if source_details.HasField('android_build_api_source'):
      api_source = source_details.android_build_api_source
      # Construct the Android Build API URL
      # Example: 'https://androidbuildinternal.googleapis.com/android/internal/build/v3/builds?buildType=submitted&maxResults=1&safeLevel=safe1&target=brya-trunk_staging-userdebug'
      # Note: API key and auth are typically handled by the environment/LUCI.
      api_url = (
          'https://androidbuildinternal.googleapis.com/android/internal/build/v3/builds?'
          'buildType=submitted&maxResults=1&safeLevel={}&target={}&branch={}'
      ).format(api_source.safe_level, api_source.target, api_source.branch)

      step_name = 'fetch build_id for {} {} from Android Build API'.format(
          output_target.board, output_target.pool)
      try:
        # TODO(b/336493078): Add test_data for api.url.get_json
        build_data = api.url.get_json(api_url, step_name=step_name)
        if build_data and build_data.get('builds'):
          build_id = build_data['builds'][0]['buildId']
          api.step.active_result.presentation.logs['build_id'] = build_id
        else:
          api.step.active_result.presentation.status = api.step.WARNING
          api.step.active_result.presentation.logs['warning'] = (
              'No builds found or unexpected API response.')
          continue # Move to the next task
      except api.url.HTTPError as e:
        api.step.active_result.presentation.status = api.step.EXCEPTION
        api.step.active_result.presentation.logs['error'] = str(e)
        # Potentially raise to stop the build or continue with other tasks
        # For now, let's continue.
        continue

    elif source_details.HasField('chromium_builder_source'):
      # TODO(b/336493078): Implement logic for ChromiumBuilderSource
      api.step('TODO: Implement ChromiumBuilderSource for {} {}'.format(
          output_target.board, output_target.pool), cmd=None)
      continue
    else:
      # Should not happen if proto is validated
      api.step('Unknown build source for {} {}'.format(
          output_target.board, output_target.pool), cmd=None).presentation.status = api.step.EXCEPTION
      continue

    if build_id:
      if output_target.board not in versions_to_update:
        versions_to_update[output_target.board] = {}
      versions_to_update[output_target.board][output_target.pool] = build_id

  if not versions_to_update:
    api.step('No versions to update. Exiting.', cmd=None)
    return

  # Update recovery_versions.json
  recovery_file_path = config_checkout_path / RECOVERY_VERSIONS_PATH
  current_recovery_data = {}
  try:
    current_recovery_data = api.file.read_json(
        'read recovery_versions.json',
        recovery_file_path,
        test_data={} # Provide empty test data for when file might not exist
    )
  except api.file.Error:
    # File might not exist, or is not valid JSON. Start with empty.
    api.step.active_result.presentation.status = api.step.WARNING
    api.step.active_result.presentation.logs['warning'] = (
        'recovery_versions.json not found or invalid. Creating new one.')


  # Merge updates
  # This is a simple merge; more sophisticated merging might be needed
  # if the structure is more complex or has comments to preserve.
  changed = False
  for board, pools in versions_to_update.items():
    if board not in current_recovery_data:
      current_recovery_data[board] = {}
      changed = True
    for pool, version in pools.items():
      if current_recovery_data[board].get(pool) != version:
        current_recovery_data[board][pool] = version
        changed = True

  if changed:
    api.file.write_json(
        'write recovery_versions.json',
        recovery_file_path,
        current_recovery_data
    )

    # Create and send CL
    cl_description_lines = [
        '[AlOS Clank] Roll recovery versions for stable channel.',
        '',
        'Automated roll based on latest green builds.',
        'Updated versions:',
    ]
    for board, pools in versions_to_update.items():
      for pool, version in pools.items():
        cl_description_lines.append('  * {}.{}: {}'.format(board, pool, version))

    cl_description = '\n'.join(cl_description_lines)

    with api.context(cwd=config_checkout_path):
      api.git('branch', '-D', 'roll-alos-recovery-versions', ok_ret=(0, 1))
      api.git('checkout', '-t', 'origin/main', '-b', 'roll-alos-recovery-versions')
      api.git('add', RECOVERY_VERSIONS_PATH)
      api.git('commit', '-m', cl_description)

      upload_args = [
          '--bypass-hooks', # In case hooks are not runnable in this checkout
          '--force',        # Skip description prompt
      ]
      if props.tbr:
        upload_args.extend(['--reviewers=%s' % r for r in props.tbr])
      if props.commit:
        upload_args.extend(['--set-bot-commit', '--use-commit-queue'])

      api.git_cl.upload(cl_description, name='upload recovery versions CL', upload_args=upload_args)

      # Link to the CL
      issue_step = api.git_cl(
          'issue', ['--json', api.json.output()],
          name='get CL issue link',
          step_test_data=lambda: api.json.test_api.output({
              'issue': 123456789,
              'issue_url': 'https://chrome-internal-review.googlesource.com/c/123456789',
          }),
      )
      out = issue_step.json.output
      if out and out.get('issue_url'):
        issue_step.presentation.links['Issue %s' % out['issue']] = out['issue_url']
      else:
        issue_step.presentation.status = api.step.WARNING
        issue_step.presentation.logs['warning'] = 'Could not retrieve CL issue URL.'

  else:
    api.step('No changes to recovery_versions.json. Exiting.', cmd=None)

  # TODO(b/336493078): Implement device update logic using props.batch_size


def GenTests(api):
  yield (
      api.test('basic_android_api_roll') +
      api.properties(
          stable_version_roller_pb.Inputs(
              roll_tasks=[
                  stable_version_roller_pb.RollTask(
                      android_build_api_source=stable_version_roller_pb.AndroidBuildApiSource(
                          target='brya-trunk_staging-userdebug',
                          branch='git_main-throttled',
                          safe_level='safe1',
                      ),
                      output_target=stable_version_roller_pb.OutputTarget(
                          board='brya',
                          pool='chrome.tests',
                      )
                  ),
                  stable_version_roller_pb.RollTask(
                      android_build_api_source=stable_version_roller_pb.AndroidBuildApiSource(
                          target='nissa-master-userdebug', # Example, might not be real
                          branch='git_main-throttled',
                          safe_level='safe0',
                      ),
                      output_target=stable_version_roller_pb.OutputTarget(
                          board='nissa',
                          pool='chrome.tests.osnext',
                      )
                  ),
              ],
              tbr=['test-user1@google.com', 'test-user2@google.com'],
              commit=True,
              batch_size=5,
          )
      ) +
      api.step_data(
          'fetch build_id for brya chrome.tests from Android Build API',
          api.url.get_json({'builds': [{'buildId': '12345678'}]})
      ) +
      api.step_data(
          'fetch build_id for nissa chrome.tests.osnext from Android Build API',
          api.url.get_json({'builds': [{'buildId': '87654321'}]})
      ) +
      api.step_data(
          'read recovery_versions.json',
          api.file.read_json({
              "brya": {"chrome.tests": "11111111"},
              "corsola": {"chrome.tests": "22222222"},
          })
      )
  )

  yield (
      api.test('android_api_no_builds_found') +
      api.properties(
          stable_version_roller_pb.Inputs(
              roll_tasks=[
                  stable_version_roller_pb.RollTask(
                      android_build_api_source=stable_version_roller_pb.AndroidBuildApiSource(
                          target='nonexistent-target-userdebug',
                          branch='git_main-throttled',
                          safe_level='safe1',
                      ),
                      output_target=stable_version_roller_pb.OutputTarget(
                          board='brya',
                          pool='chrome.tests',
                      )
                  ),
              ],
          )
      ) +
      api.step_data(
          'fetch build_id for brya chrome.tests from Android Build API',
          api.url.get_json({}) # Simulate no builds found
      )
  )

  yield (
      api.test('android_api_http_error') +
      api.properties(
          stable_version_roller_pb.Inputs(
              roll_tasks=[
                  stable_version_roller_pb.RollTask(
                      android_build_api_source=stable_version_roller_pb.AndroidBuildApiSource(
                          target='brya-trunk_staging-userdebug',
                          branch='git_main-throttled',
                          safe_level='safe1',
                      ),
                      output_target=stable_version_roller_pb.OutputTarget(
                          board='brya',
                          pool='chrome.tests',
                      )
                  ),
              ],
          )
      ) +
      api.step_data(
          'fetch build_id for brya chrome.tests from Android Build API',
          api.url.HTTPError('Simulated HTTP 500 error')
      )
  )

  yield (
      api.test('no_changes_to_json') +
      api.properties(
          stable_version_roller_pb.Inputs(
              roll_tasks=[
                  stable_version_roller_pb.RollTask(
                      android_build_api_source=stable_version_roller_pb.AndroidBuildApiSource(
                          target='brya-trunk_staging-userdebug',
                          branch='git_main-throttled',
                          safe_level='safe1',
                      ),
                      output_target=stable_version_roller_pb.OutputTarget(
                          board='brya',
                          pool='chrome.tests',
                      )
                  ),
              ],
          )
      ) +
      api.step_data(
          'fetch build_id for brya chrome.tests from Android Build API',
          api.url.get_json({'builds': [{'buildId': '11111111'}]})
      ) +
      api.step_data(
          'read recovery_versions.json',
          api.file.read_json({"brya": {"chrome.tests": "11111111"}})
      )
  )