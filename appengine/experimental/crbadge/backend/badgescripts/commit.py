# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from collections import defaultdict
import re
import threading

from local_libs import LocalGitRepository
from local_libs import script_util

_TBR_REGEX = re.compile(r'TBR=(.*)')


def CommitLandedInRepo(changelogs, repo_url, commits_landed_in_repo, lock):
  for changelog in changelogs:
    with lock:
      commits_landed_in_repo[changelog.author.email][repo_url] += 1


def NumberOfTBRrevisions(changelogs, number_of_tbrs, lock):
  """Returns the number of TBR authors in a list of commits."""
  repo = LocalGitRepository(repo_url)
  for revision in revisions:
    changelog = repo.GetChangeLog(revision)
    match = _TBR_REGEX.search(changelog.description)
    if match:
      with lock:
        number_of_tbrs[changelog.author.email] += 1


def NumberOfTBRAndTBRAsigned(changelogs, number_of_tbrs_assigned, lock):
  """Returns the number TBR assigned authors in a list of commits."""
  for changelog in changelogs:
    match = _TBR_REGEX.search(changelog.description)
    if match:
      tbr_assigneds = match.group(1).split(',')
      with lock:
        for tbr_assigned in tbr_assigneds:
          number_of_tbrs_assigned[tbr_assigned] += 1


def CommitLandedInRepoBadge(repo_url):
  lock = threading.Lock()
  commits_landed_in_repo = defaultdict(lambda: defaultdict(int))
  repository = LocalGitRepository(repo_url)
  # Get all the changelogs from the beginning.
  changelogs = repository.GetChangeLogs(None, None)

  tasks = []
  tasks.append({'function': CommitLandedInRepo,
                'args': [changelogs, repo_url, lock]})
  script_util.RunTasks(tasks)
