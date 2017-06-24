# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

DEPS = [
  'depot_tools/git',
  'sync_submodules',
  'recipe_engine/context',
  'recipe_engine/path',
  'recipe_engine/properties',
  'recipe_engine/step',
]


DEFAULT_SOURCE_REPO = 'https://chromium.googlesource.com/chromium/src'
RECURSE_DEPS_REPOS = [
  ('src', 'https://chromium.googlesource.com/chromium/src.git', 'DEPS'),
  ('src-internal',
    'https://chrome-internal.googlesource.com/chrome/src-internal.git', 'DEPS'),
  ('src/buildtools',
    'https://chromium.googlesource.com/chromium/buildtools.git', 'DEPS'),
  ('src/third_party/android_tools',
    'https://chromium.googlesource.com/android_tools.git', 'DEPS'),
  ('src/third_party/angle',
    'https://chromium.googlesource.com/angle/angle.git', 'DEPS.chromium'),
]

def RunSteps(api):
  recurse_deps_dir = api.path['start_dir']
  with api.step.nest('clone recurse deps repos'):
    for deps_dir, url, deps_file in RECURSE_DEPS_REPOS:
      deps_file_path = recurse_deps_dir.join(deps_dir)
      if not api.path.exists(deps_file_path.join('.git')):
        api.git('clone', '--single-branch', '-n', url, deps_file_path,
                name='git clone ' + deps_dir)
      with api.context(cwd=deps_file_path):
        api.git('checkout', 'HEAD', deps_file, name='git checkout ' + deps_dir)

  source_repo = api.properties.get('source_repo', DEFAULT_SOURCE_REPO)
  dest_repo = api.properties.get('dest_repo', source_repo + '/codesearch')
  extra_submodules = [
      x for x in api.properties.get('extra_submodules', '').split(',') if x]
  deps_path_prefix = api.properties.get('deps_path_prefix', None)
  api.sync_submodules(source_repo, dest_repo, extra_submodules=extra_submodules,
                      deps_path_prefix=deps_path_prefix,
                      enable_recursedeps=True,
                      recurse_deps_dir=recurse_deps_dir)


def GenTests(api):
  yield api.test('basic') + api.properties(buildername='foo_builder')
  yield (
      api.test('basic_with_diff') +
      api.properties(buildername='foo_builder') +
      api.step_data('git diff-index', retcode=1)
  )
  yield (
      api.test('basic_with_diff_failure') +
      api.properties(buildername='foo_builder') +
      api.step_data('git diff-index', retcode=2)
  )
  yield api.test('with_one_extra_submodule') + api.properties(
      buildername='foo_builder',
      extra_submodules='src/out=https://www.example.com')
  yield api.test('with_two_extra_submodules') + api.properties(
      buildername='foo_builder',
      extra_submodules='src/foo=https://www.foo.com,src/bar=http://www.bar.com')
  yield (
      api.test('basic_with_prefix') +
      api.properties(
          source='https://chromium.googlesource.com/external/webrtc',
          buildername='foo_builder',
          deps_path_prefix='src/')
  )
