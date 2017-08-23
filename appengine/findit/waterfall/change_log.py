# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from gae_libs.gitiles.cached_gitiles_repository import CachedGitilesRepository
from gae_libs.http.http_client_appengine import HttpClientAppengine


def PullChangeLogs(failure_info):
  """
  Args:
    failure_info (dict): Output of pipeline DetectFirstFailurePipeline.run().

  Returns:
    A dict with the following form:
    {
      'git_hash_revision1': common.change_log.ChangeLog.ToDict(),
      ...
    }
  """
  # TODO: for files in dependencies(blink, v8, skia, etc), use blame first.
  git_repo = CachedGitilesRepository(
      HttpClientAppengine(),
      'https://chromium.googlesource.com/chromium/src.git')

  change_logs = {}

  for build in failure_info.get('builds', {}).values():
    for revision in build['blame_list']:
      change_log = git_repo.GetChangeLog(revision)
      if not change_log:
        raise Exception('Get empty change log for %s' % revision)

      change_logs[revision] = change_log.ToDict()

  return change_logs
