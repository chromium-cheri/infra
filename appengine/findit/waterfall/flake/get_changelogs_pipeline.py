# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from gae_libs.gitiles.cached_gitiles_repository import CachedGitilesRepository
from gae_libs.http.http_client_appengine import HttpClientAppengine
from gae_libs.pipeline_wrapper import BasePipeline
from gae_libs.pipeline_wrapper import pipeline


class GetChangelogsPipeline(BasePipeline):
  """A pipeline to get change logs of CLs in a blame list."""

  GIT_REPO = CachedGitilesRepository(
      HttpClientAppengine(),
      'https://chromium.googlesource.com/chromium/src.git')

  # Arguments number differs from overridden method - pylint: disable=W0221
  def run(self, blame_list):
    """
    Args:
      blame_list (list): List of Chromium revisions to get changelogs for.

    Returns:
      A dict with the following form:
      {
          'revision': libs.gitiles.change_log.ToDict()
          ...
      }
    """
    change_logs = {}

    for revision in blame_list:
      change_log = self.GIT_REPO.GetChangeLog(revision)
      if not change_log:  # pragma: no cover
        raise pipeline.Retry('Failed to get change log for %s' % revision)

      change_logs[revision] = change_log.ToDict()

    return change_logs
