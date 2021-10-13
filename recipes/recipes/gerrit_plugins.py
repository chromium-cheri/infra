# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import glob

DEPS = [
    'zip',
    'recipe_engine/buildbucket',
    'recipe_engine/file',
    'recipe_engine/platform',
    'recipe_engine/step',
    'recipe_engine/path',
    'recipe_engine/cipd',
    'recipe_engine/context',
    'depot_tools/bot_update',
    'depot_tools/gclient',
    'depot_tools/gsutil',
]

PYTHON_VERSION_COMPATIBILITY = 'PY3'


def RunSteps(api):
  assert api.platform.is_linux, 'Unsupported platform, only Linux is supported.'
  cl = api.buildbucket.build.input.gerrit_changes[0]
  project_name = cl.project
  assert project_name.startswith('infra/gerrit-plugins/'), (
      'unknown project: "%s"' % project_name)
  plugin = project_name[len('infra/gerrit-plugins/'):]
  test_name = 'gerrit_plugins_%s' % plugin.replace('-', '_')
  api.gclient.set_config(test_name)
  api.bot_update.ensure_checkout(patch_root=project_name)

  # Check if the plugin uses JavaScript or TypeScript.
  if len(glob.glob('**/**/*.ts')) > 0:
    packages_dir = api.path['start_dir'].join('packages')
    ensure_file = api.cipd.EnsureFile()
    ensure_file.add_package('infra/nodejs/nodejs/${platform}',
                            'node_version:12.13.0')
    api.cipd.ensure(packages_dir, ensure_file)
    node_path = api.path['start_dir'].join('packages', 'bin')

    # TypeScript plugin tests require that the plugin be located within the
    # Gerrit repo. Clone the repo and move the plugin over.
    gerrit_dir = api.path.mkdtemp(prefix='gerrit_dir')
    plugins_dir = gerrit_dir.join('gerrit', 'plugins')
    with api.context(cwd=gerrit_dir):
      gerrit_repo = 'https://gerrit.googlesource.com/gerrit'
      api.step('clone gerrit repo',
          ['git', 'clone', '--single-branch', '--depth', '1', gerrit_repo])
      api.step('edit thing',
          ['sed', '-i', 's/base: \'ChromeHeadless/base: \'ChromiumHeadless/g', './gerrit/polygerrit-ui/karma.conf.js'])

    api.step('move test repo',
        ['mv', api.path['start_dir'].join(test_name), plugins_dir])
    api.step('reanme test repo',
        ['mv', plugins_dir.join(test_name), plugins_dir.join(plugin)])

    # Get bazel from Google Storage.
    gs_bazel = api.path.mkdtemp(prefix='bzl')
    bazel_path = gs_bazel.join('bazel')
    api.gsutil.download(
        'bazel', '4.2.1/release/bazel-4.2.1-linux-x86_64', bazel_path)
    api.step('make bazel executable', ['chmod', '+x', bazel_path])

    # Get the latest version of Chrome from Google Storage.
    gs_chrome = api.path.mkdtemp(prefix='chrome')
    gs_bucket = 'chromium-browser-snapshots'
    gs_path = 'Linux_x64'
    version_file = 'LAST_CHANGE'
    chrome_zip = 'chrome-linux.zip'
    api.gsutil.download(gs_bucket, '%s/%s' % (gs_path, version_file), gs_chrome)
    version = api.file.read_text('read latest chrome version',
                                gs_chrome.join(version_file))
    api.gsutil.download(gs_bucket, '%s/%s/%s' % (gs_path, version, chrome_zip),
                        gs_chrome)
    api.zip.unzip('unzip chrome', gs_chrome.join(chrome_zip), gs_chrome.join('zip'))
    api.step('rename to chromium', ['mv', gs_chrome.join('zip', 'chrome-linux', 'chrome'), gs_chrome.join('zip', 'chrome-linux', 'chromium')])
    chrome_path = gs_chrome.join('zip', 'chrome-linux', 'chromium')
    api.step('make chrome executable', ['chmod', '+x', chrome_path])

    env = {
        'PATH': api.path.pathsep.join([str(gs_bazel), str(node_path), str(gs_chrome.join('zip', 'chrome-linux')), '%(PATH)s']),
        'CHROMIUM_BIN': str(chrome_path),
    }

    with api.context(env=env, cwd=gerrit_dir.join('gerrit', 'plugins', plugin)):
      api.step('run karma tests', ['bazel', 'test', '--test_output=all', 'web:karma_test'])
  else:
    api.step('ls javascript', ['ls'])
    # Get node from CIPD.
    """
    karma start --single-run
    --root 'plugins/landingwidget/web/_bazel_ts_out_tests/'
    --test-files '*_test.js'

    packages_dir = api.path['start_dir'].join('packages')
    ensure_file = api.cipd.EnsureFile()
    ensure_file.add_package('infra/nodejs/nodejs/${platform}',
                            'node_version:12.13.0')
    api.cipd.ensure(packages_dir, ensure_file)
    node_path = api.path['start_dir'].join('packages', 'bin')

    # Get the latest version of Chrome from Google Storage.
    gs_bucket = 'chromium-browser-snapshots'
    gs_path = 'Linux_x64'
    version_file = 'LAST_CHANGE'
    chrome_zip = 'chrome-linux.zip'
    api.gsutil.download(gs_bucket, '%s/%s' % (gs_path, version_file), gs_dir)
    version = api.file.read_text('read latest chrome version',
                                gs_dir.join(version_file))
    api.gsutil.download(gs_bucket, '%s/%s/%s' % (gs_path, version, chrome_zip),
                        gs_dir)
    api.zip.unzip('unzip chrome', gs_dir.join(chrome_zip), gs_dir.join('zip'))
    chrome_path = gs_dir.join('zip', 'chrome-linux', 'chrome')

    env = {
        'LAUNCHPAD_CHROME': chrome_path,
        'PATH': api.path.pathsep.join([str(node_path), '%(PATH)s'])
    }

    with api.context(env=env, cwd=api.path['start_dir'].join(test_name)):
      api.step('npm install', ['npm', 'install'])
      api.step('run wct tests', ['npx', 'wct', '--expanded'])
    """


def GenTests(api):
  for plugin in (
      'binary-size',
      'buildbucket',
      'chromium-behavior',
      'chromium-binary-size',
      'chromium-style',
      'chumpdetector',
      'code-coverage',
      'git-numberer',
      'landingwidget',
      'tricium'):
    yield (
      api.test(plugin) +
      api.platform.name('linux') +
      api.buildbucket.try_build(project='infra/gerrit-plugins/%s' % plugin)
    )
