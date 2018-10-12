# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine import post_process
from recipe_engine.recipe_api import Property

DEPS = [
  'depot_tools/git',
  'depot_tools/git_cl',
  'recipe_engine/properties',
  'recipe_engine/python',
]

PROPERTIES = {
  'repository': Property(
      kind=str,
      help='The repository containing histories that should be merged.',
  ),
  'subject_ref': Property(
      kind=str,
      help='The ref to merge.',
  ),
  'object_ref': Property(
      kind=str,
      help='The ref into which another ref will be merged.',
  ),
  'upload': Property(
      kind=bool,
      default=False,
      help='Whether the result should be uploaded for review.',
  ),
  'land': Property(
      kind=bool,
      default=False,
      help='Whether the result should be committed. Requires upload.',
  ),
}

_BRANCH_NAME = 'tmp-automerge'


def RunSteps(api, repository, subject_ref, object_ref, upload, land):
  api.git.checkout(repository, ref=object_ref)
  api.git(
      'branch', '-D', _BRANCH_NAME,
      name='git branch -D %s' % _BRANCH_NAME,
      can_fail_build=False)
  api.git.new_branch(
      _BRANCH_NAME, upstream=object_ref)
  api.git(
      'merge', '--commit',
      '-m', 'Merge %s into %s' % (subject_ref, object_ref),
      '--log', subject_ref)

  if upload:
    api.git_cl.upload('')
    if land:
      api.git_cl('set-commit', [])

  elif land:
    api.python.failing_step('Cannot land merge without uploading.', '')


def GenTests(api):

  common_properties = api.properties(
      repository='https://chromium.googlesource.com/chromium/sample',
      subject_ref='master',
      object_ref='upstream')

  yield (
      api.test('basic') +
      common_properties +
      api.post_process(post_process.MustRun, 'git merge') +
      api.post_process(post_process.StatusCodeIn, 0) +
      api.post_process(post_process.DropExpectation)
  )

  yield (
      api.test('upload') +
      common_properties +
      api.properties(upload=True) +
      api.post_process(post_process.MustRun, 'git_cl upload') +
      api.post_process(post_process.DoesNotRun, 'git_cl set-commit') +
      api.post_process(post_process.StatusCodeIn, 0) +
      api.post_process(post_process.DropExpectation)
  )

  yield (
      api.test('upload_and_land') +
      common_properties +
      api.properties(upload=True, land=True) +
      api.post_process(post_process.MustRun, 'git_cl set-commit') +
      api.post_process(post_process.StatusCodeIn, 0) +
      api.post_process(post_process.DropExpectation)
  )

  yield (
      api.test('land_without_upload') +
      common_properties +
      api.properties(land=True) +
      api.post_process(post_process.StatusCodeIn, 1) +
      api.post_process(post_process.DropExpectation)
  )
  
  yield (
      api.test('fail_to_delete_branch') +
      common_properties +
      api.override_step_data(
          'git branch -D %s' % _BRANCH_NAME,
          retcode=1) +
      api.post_process(post_process.StatusCodeIn, 0) +
      api.post_process(post_process.DropExpectation)
  )
