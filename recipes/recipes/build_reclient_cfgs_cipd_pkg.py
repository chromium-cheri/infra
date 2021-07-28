# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Recipe to build CIPD package of reclient cfgs.

"""

DEPS = [
    'recipe_engine/cipd',
    'recipe_engine/file',
    'recipe_engine/path',
]


def RunSteps(api):
  cipd_pkg_prefix = 'infra_internal/rbe/reclient_cfgs/'

  top_dir = api.path['start_dir'].join('reclient_cfgs')

  dirs = api.file.glob_paths(
      'find reclient cfgs dir',
      top_dir,
      '*/*/*',
      test_data=[
          'goma-rbe-chromium/chromium-browser-clang/' +
          'llvmorg-13-init-16514-gb1777b04-1',
          'goma-rbe-chromium/chromium-browser-clang/templates',
      ])
  if not len(dirs):  # pragma: nocover
    raise Execption('Unable to find reclient cfgs dir')

  for d in dirs:
    revision = api.path.basename(d)
    if revision == 'templates':
      continue
    cipd_pkg_name = cipd_pkg_prefix + api.path.relpath(
        api.path.dirname(d), top_dir)
    pkg_def = api.cipd.PackageDefinition(
        cipd_pkg_name,
        api.path['start_dir'].join('reclient_cfgs', api.path.dirname(d)),
        install_mode='copy')
    api.cipd.create_from_pkg(pkg_def, refs=[revision])


def GenTests(api):
  yield (api.test('linux'))
