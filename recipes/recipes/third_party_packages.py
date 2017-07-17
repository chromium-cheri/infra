# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""This recipe builds and packages third party software, such as Git."""


DEPS = [
  'depot_tools/cipd',
  'depot_tools/gitiles',
  'recipe_engine/platform',
  'recipe_engine/properties',
  'recipe_engine/step',
  'third_party_packages',
]


def RunSteps(api):
  if not GetDryRun(api):
    api.third_party_packages.dry_run = False
    api.cipd.set_service_account_credentials(
        api.cipd.default_bot_service_account_credentials)

  with api.step.defer_results():
    if IsWhitelisted(api, 'python'):
      if not api.platform.is_win:
        with api.step.nest('python'):
          api.third_party_packages.package_python()
    if IsWhitelisted(api, 'git'):
      with api.step.nest('git'):
        api.third_party_packages.package_git()
    if IsWhitelisted(api, 'gcloud'):
      with api.step.nest('gcloud'):
        api.third_party_packages.package_gcloud()


def GetDryRun(api):
  """Returns the "dry_run" property value.

  To enable dry run, set "dry_run" to either be a string, specifying a specific
  package name to build, or a true value to perform a full dry run. If missing
  or a false value, this recipe will perform a production run.
  """
  return api.properties.get('dry_run')


def IsWhitelisted(api, key):
  dry_run = GetDryRun(api)
  return (not isinstance(dry_run, basestring)) or dry_run == key


def GenTests(api):
  yield (
      api.test('basic') +
      api.platform.name('linux') +
      api.platform.bits(64) +
      api.step_data('git.refs',
        api.gitiles.make_refs_test_data('refs/tags/v2.12.2.2')) +
      api.step_data('python.refs',
        api.gitiles.make_refs_test_data('refs/tags/v2.1.2'))
  )

  yield (
      api.test('dry_run') +
      api.properties(dry_run=True) +
      api.platform.name('linux') +
      api.platform.bits(64) +
      api.step_data('git.refs',
        api.gitiles.make_refs_test_data('refs/tags/v2.12.2.2')) +
      api.step_data('python.refs',
        api.gitiles.make_refs_test_data('refs/tags/v2.1.2'))
  )
