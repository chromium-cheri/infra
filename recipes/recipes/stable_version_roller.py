# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from PB.recipes.infra import stable_version_roller as stable_version_roller_pb

from collections import defaultdict
import urllib.parse

from recipe_engine import post_process

PYTHON_VERSION_COMPATIBILITY = 'PY3'

DEPS = [
    'depot_tools/git',
    'depot_tools/git_cl',
    'recipe_engine/context',
    'recipe_engine/file',
    'recipe_engine/json',
    'recipe_engine/path',
    'recipe_engine/properties',
    'recipe_engine/step',
    'recipe_engine/raw_io',
    'recipe_engine/url',
]

PROPERTIES = stable_version_roller_pb.Inputs

# Repo and path for recovery_versions.json.
INFRA_CONFIG_REPO = 'https://chrome-internal.googlesource.com/chromeos/infra/config'
RECOVERY_VERSIONS_JSON_PATH = 'lab_platform/android_os/recovery_versions.json'
RECOVERY_VERSIONS_STARLARK_PATH = 'lab_platform/recovery_versions_main.star'

# API scope needed to access the internal Android Build API.
ANDROID_BUILD_API_URL = 'https://androidbuildinternal.googleapis.com/android/internal/build/v3/builds'
ANDROID_BUILD_API_SCOPE = 'https://www.googleapis.com/auth/androidbuild.internal'


def RunSteps(api, props):
  """Finds stable Android versions and updates recovery_versions.json."""
  if not props.roll_tasks:
    raise ValueError('At least one RollTask must be configured.')

  config_checkout_path = api.path.cleanup_dir / 'config_checkout'
  api.git.checkout(INFRA_CONFIG_REPO, dir_path=config_checkout_path, depth=1)

  access_token = api.step(
      name='get luci-auth token for Android Build API',
      cmd=['luci-auth', 'token', '-scopes', ANDROID_BUILD_API_SCOPE],
      stdout=api.raw_io.output_text(),
      step_test_data=lambda: api.raw_io.test_api.stream_output_text(
          'test_token_123\n')).stdout.strip()

  with api.step.nest('find versions to update') as step:
    # A map from board -> pool -> version to update to.
    versions_to_update = defaultdict(lambda: defaultdict(str))

    for task in props.roll_tasks:
      source_type = task.WhichOneof('build_source')

      if source_type == 'android_build_api_source':
        params = {
            'buildType': 'submitted',
            'maxResults': 1,
            'safeLevel': task.android_build_api_source.safe_level,
            'target': task.android_build_api_source.target,
            'branch': task.android_build_api_source.branch
        }
        api_url = f'{ANDROID_BUILD_API_URL}?{urllib.parse.urlencode(params)}'
        headers = {
            'Authorization': f'Bearer {access_token}',
            'Accept': 'application/json',
        }

        build_data = api.url.get_json(
            api_url,
            headers=headers,
            log=True,
            step_name=(
                'find latest safe build for '
                f'{task.android_build_api_source.target} from Android Build API'
            ),
        ).output.get('builds')
        if build_data:
          if len(build_data) > 1:
            raise ValueError(
                'Unexpected response, more than one build found for '
                f'{task.android_build_api_source.target}.')

          build_id = build_data[0]['buildId']
          versions_to_update[task.output_target.board][
              task.output_target.pool] = build_id
          api.step.active_result.presentation.text = (
              f'Found build {build_id} for ' +
              task.android_build_api_source.target)
        else:
          raise ValueError(
              f'No builds found for {task.android_build_api_source.target}. '
              'This could indicate an authentication issue.')
      else:  # pragma: nocover
        # TODO(b/368003385): Implement ChromiumBuilderSource.
        assert source_type == 'chromium_builder_source'
        raise NotImplementedError('ChromiumBuilderSource is not implemented.')

  recovery_file_path = config_checkout_path / RECOVERY_VERSIONS_JSON_PATH
  current_recovery_data = api.file.read_json('read recovery_versions.json',
                                             recovery_file_path)

  for board, pools in versions_to_update.items():
    if board not in current_recovery_data:
      current_recovery_data[board] = {}
    for pool, version in pools.items():
      current_recovery_data[board][pool] = version

  api.file.write_json(
      'write recovery_versions.json',
      recovery_file_path,
      current_recovery_data,
      indent=2)

  with api.context(cwd=config_checkout_path):
    api.step(
        'regenerate configs',
        ['./regenerate_configs.py'],
    )

  with api.context(
      cwd=config_checkout_path), api.step.nest('create CL') as step:
    api.git('add', '.')
    diff_step = api.git(
        'diff',
        '--cached',
        '--exit-code',
        '--quiet',
        name='check for changes',
        ok_ret=(0, 1))
    if diff_step.retcode == 0:
      step.text = 'No changes to commit after running Starlark script. Exiting.'
      return

    cl_description_lines = [
        'Roll Android recovery versions.',
        '',
        'Automated roll based on latest green builds.',
        'Updated versions:',
    ]
    for board, pools in versions_to_update.items():
      for pool, version in pools.items():
        cl_description_lines.append(f'  * {board}, {pool}: {version}')

    cl_description = '\n'.join(cl_description_lines)

    api.git('branch', '-D', 'roll-recovery-versions', ok_ret=(0, 1))
    api.git('checkout', '-t', 'origin/main', '-b', 'roll-recovery-versions')
    api.git('commit', '-m', cl_description)

    upload_args = []
    if props.tbr:
      upload_args.extend(['--reviewers=%s' % r for r in props.tbr])
    if props.commit:
      upload_args.extend(['--set-bot-commit', '--use-commit-queue'])

    api.git_cl.upload(
        cl_description,
        name='upload recovery versions CL',
        upload_args=upload_args)

    # Link to the created CL
    issue_step = api.git_cl(
        'issue',
        ['--json', api.json.output()],
        name='get CL issue link',
        step_test_data=lambda: api.json.test_api.output({
            'issue':
                123456789,
            'issue_url':
                'https://chrome-internal-review.googlesource.com/c/123456789',
        }),
    )
    out = issue_step.json.output
    issue_step.presentation.links[f"Issue {out['issue']}"] = out['issue_url']

    # TODO(b/368003385): Wait for the CL to submit and run auto-repair to update
    # the devices.


def GenTests(api):
  yield api.test(
      'basic_android_api_roll',
      api.properties(
          stable_version_roller_pb.Inputs(
              roll_tasks=[
                  stable_version_roller_pb.RollTask(
                      android_build_api_source=stable_version_roller_pb
                      .AndroidBuildApiSource(
                          target='target1',
                          branch='git_main-throttled',
                          safe_level='safe1',
                      ),
                      output_target=stable_version_roller_pb.OutputTarget(
                          board='target1',
                          pool='poolA',
                      )),
                  stable_version_roller_pb.RollTask(
                      android_build_api_source=stable_version_roller_pb
                      .AndroidBuildApiSource(
                          target='target2',
                          branch='git_main-throttled',
                          safe_level='safe0',
                      ),
                      output_target=stable_version_roller_pb.OutputTarget(
                          board='target2',
                          pool='poolB',
                      )),
              ],
              tbr=['test-user1@google.com', 'test-user2@google.com'],
              commit=True,
              batch_size=5,
          )),
      api.url.json(
          'find versions to update.find latest safe build for target1 from '
          'Android Build API',
          {'builds': [{
              'buildId': '12345678'
          }]},
      ),
      api.url.json(
          'find versions to update.find latest safe build for target2 from '
          'Android Build API',
          {'builds': [{
              'buildId': '87654321'
          }]},
      ),
      api.step_data(
          'read recovery_versions.json',
          api.file.read_json({
              "target1": {
                  "poolA": "11111111"
              },
              "target2": {
                  "poolB": "22222222"
              },
          })), api.step_data('create CL.check for changes', retcode=1))

  yield api.test(
      'android_api_no_builds_found',
      api.properties(
          stable_version_roller_pb.Inputs(
              roll_tasks=[
                  stable_version_roller_pb.RollTask(
                      android_build_api_source=stable_version_roller_pb
                      .AndroidBuildApiSource(
                          target='nonexistent-target',
                          branch='git_main-throttled',
                          safe_level='safe1',
                      ),
                      output_target=stable_version_roller_pb.OutputTarget(
                          board='nonexistent-target',
                          pool='poolA',
                      )),
              ],)),
      api.url.json(
          'find versions to update.find latest safe build for '
          'nonexistent-target from Android Build API', {}),
      api.expect_exception('ValueError'),
      api.post_process(
          post_process.SummaryMarkdownRE,
          r"Uncaught Exception: ValueError\('No builds found for "
          r"nonexistent-target\. This could indicate an authentication "
          r"issue\.'\)"),
      api.post_process(post_process.DropExpectation),
  )

  yield api.test(
      'no_changes_to_json',
      api.properties(
          stable_version_roller_pb.Inputs(
              roll_tasks=[
                  stable_version_roller_pb.RollTask(
                      android_build_api_source=stable_version_roller_pb
                      .AndroidBuildApiSource(
                          target='target1',
                          branch='git_main-throttled',
                          safe_level='safe1',
                      ),
                      output_target=stable_version_roller_pb.OutputTarget(
                          board='target1',
                          pool='poolA',
                      )),
              ],)),
      api.url.json(
          'find versions to update.find latest safe build for target1 from '
          'Android Build API',
          {'builds': [{
              'buildId': '11111111'
          }]},
      ),
      api.step_data(
          'read recovery_versions.json',
          api.file.read_json({"target1": {
              "poolA": "11111111"
          }}),
      ),
      api.step_data('create CL.check for changes', retcode=0),
  )

  yield api.test(
      'no_roll_tasks',
      api.properties(stable_version_roller_pb.Inputs(roll_tasks=[])),
      api.expect_exception('ValueError'),
      api.post_process(post_process.DropExpectation),
  )

  yield api.test(
      'android_api_multiple_builds_found',
      api.properties(
          stable_version_roller_pb.Inputs(
              roll_tasks=[
                  stable_version_roller_pb.RollTask(
                      android_build_api_source=stable_version_roller_pb
                      .AndroidBuildApiSource(
                          target='target1',
                          branch='git_main-throttled',
                          safe_level='safe1',
                      ),
                      output_target=stable_version_roller_pb.OutputTarget(
                          board='target1',
                          pool='poolA',
                      )),
              ],)),
      api.url.json(
          'find versions to update.find latest safe build for target1 from '
          'Android Build API',
          {'builds': [{
              'buildId': '123'
          }, {
              'buildId': '456'
          }]},
      ),
      api.expect_exception('ValueError'),
      api.post_process(post_process.DropExpectation),
  )

  yield api.test(
      'new_board_in_json',
      api.properties(
          stable_version_roller_pb.Inputs(
              roll_tasks=[
                  stable_version_roller_pb.RollTask(
                      android_build_api_source=stable_version_roller_pb
                      .AndroidBuildApiSource(
                          target='newboard_target',
                          branch='git_main-throttled',
                          safe_level='safe1',
                      ),
                      output_target=stable_version_roller_pb.OutputTarget(
                          board='newboard',
                          pool='poolNew',
                      )),
              ],
              tbr=['test-user@google.com'],
              commit=False,
          )),
      api.url.json(
          'find versions to update.find latest safe build for newboard_target '
          'from Android Build API',
          {'builds': [{
              'buildId': 'new_build_789'
          }]},
      ),
      api.step_data(
          'read recovery_versions.json',
          api.file.read_json({"existing_board": {
              "poolOld": "old_build_123"
          }}),
      ),
      api.step_data('create CL.check for changes', retcode=1),
  )
