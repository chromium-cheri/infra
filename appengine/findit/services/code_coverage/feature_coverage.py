# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import collections
import json
import logging
import difflib
import Queue
import threading

from google.appengine.ext import ndb

from common.findit_http_client import FinditHttpClient
from libs import time_util
from libs.gitiles.gitiles_repository import GitilesRepository
from model.code_coverage import CoverageReportModifier
from model.code_coverage import FileCoverageData
from model.code_coverage import PostsubmitReport
from services import bigquery_helper
from services.code_coverage import code_coverage_util
from services.code_coverage import diff_util

_PAGE_SIZE = 100

_NUM_THREADS = 10

# This should be in sync with allowed file types during code generation
# See https://bit.ly/37aP7Vg
_CLANG_SUPPORTED_EXTENSIONS = [
    '.mm', '.S', '.c', '.hh', '.cxx', '.hpp', '.cc', '.cpp', '.ipp', '.h', '.m',
    '.hxx'
]
# List of builders for which coverage metrics to be exported.
# These should be ci builders.
_SOURCE_BUILDERS = {
    'linux-code-coverage': _CLANG_SUPPORTED_EXTENSIONS,
    'win10-code-coverage': _CLANG_SUPPORTED_EXTENSIONS,
    'android-code-coverage': ['.java'],
    'android-code-coverage-native': _CLANG_SUPPORTED_EXTENSIONS,
    'ios-simulator-code-coverage': _CLANG_SUPPORTED_EXTENSIONS,
    'linux-chromeos-code-coverage': _CLANG_SUPPORTED_EXTENSIONS,
    'linux-code-coverage_unit': _CLANG_SUPPORTED_EXTENSIONS,
    'win10-code-coverage_unit': _CLANG_SUPPORTED_EXTENSIONS,
    'android-code-coverage_unit': ['.java'],
    'android-code-coverage-native_unit': _CLANG_SUPPORTED_EXTENSIONS,
    'ios-simulator-code-coverage_unit': _CLANG_SUPPORTED_EXTENSIONS,
    'linux-chromeos-code-coverage_unit': _CLANG_SUPPORTED_EXTENSIONS,
}
_CHROMIUM_SERVER_HOST = 'chromium.googlesource.com'
_CHROMIUM_GERRIT_HOST = 'chromium-review.googlesource.com'
_CHROMIUM_PROJECT = 'chromium/src'
_CHROMIUM_REPO = GitilesRepository(
    FinditHttpClient(),
    'https://%s/%s.git' % (_CHROMIUM_SERVER_HOST, _CHROMIUM_PROJECT))


def _GetFileToCommits(hashtag):
  """Returns merged commits corresponding to a feature.

  Args:
    hashtag (string): Gerrit hashtag corresponding to the feature.

  Returns:
    A mapping from files to a list of mappings, where each element in later
    mapping looks like 
    {
      'feature_commit' : c1
      'parent_commit': c2
    }
    where c1 is the commit_hash corresponding to a feature CL in which 
    file was modified/added and c2 is the hash of the parent commit of
    c1.
  """
  changes = code_coverage_util.FetchMergedChangesWithHashtag(
      _CHROMIUM_GERRIT_HOST, _CHROMIUM_PROJECT, hashtag)
  file_to_commits = collections.defaultdict(list)
  for change in changes:
    commit = change['current_revision']
    parent_commit = change['revisions'][commit]['commit']['parents'][0][
        'commit']
    for file_name, properties in change['revisions'][commit]['files'].items():
      if properties.get('status', '') == 'D':
        # file was deleted at the CL
        continue
      commits = {
          'feature_commit': commit,
          'parent_commit': parent_commit,
      }
      file_to_commits[file_name].append(commits)
  return file_to_commits


def _CalculateInterestingLines(latest_lines, feature_commit_lines,
                               parent_commit_lines):
  """Returns interesting_lines in latest_lines corresponding to a feature commit

  interesting_lines are defined as lines, which were modified/added at feature
  commit and have not been modified/deleted since.

  Args:
    latest_lines (list): A list of strings representing the content of a file
      in latest coverage report.
    feature_commit_lines (list): A list of strings representing the content of a
      file right after the feature commit was merged.
    parent_commit_lines (list): A list of strings representing the content of a
      file right before the feature commit was merged.

  Returns:
    A set of integers, representing interesting line numbers in latest_lines.
    Line numbers start from 1.
  """

  def _GetUnmodifiedLinesSinceCommit(latest_lines, commit_lines):
    if not commit_lines:
      return []
    diff_lines = [
        x
        for x in difflib.unified_diff(latest_lines, commit_lines, lineterm='')
    ]
    unchanged_lines = (
        diff_util.generate_line_number_mapping(diff_lines, latest_lines,
                                               commit_lines).keys())
    return unchanged_lines

  lines_unmodified_since_feature_commit = _GetUnmodifiedLinesSinceCommit(
      latest_lines, feature_commit_lines)
  lines_unmodified_since_parent_commit = _GetUnmodifiedLinesSinceCommit(
      latest_lines, parent_commit_lines)

  interesting_lines = [
      x for x in range(1,
                       len(latest_lines) + 1)
      if x in lines_unmodified_since_feature_commit and
      x not in lines_unmodified_since_parent_commit
  ]
  return set(interesting_lines)


def _CalculateFeatureCoverageForFile(postsubmit_report, file_path,
                                     interesting_lines):
  """Returns line coverage metrics for interesting lines in a file.

  Args:
    postsubmit_report (PostsubmitReport): Full codebase report object containing
      metadata required to fetch filecoverage report e.g. builder, revision etc.
    interesting_lines_per_file (dict): A mapping from filepath to the set of
    interesting lines.

  Returns:
    A tuple of dict and a set. The dict has filepath as key and value
    representing File proto at https://bit.ly/3yry0KR, which contains line
    coverage metric limited to only interesting lines.
    The set contains file names for which no coverage was found.
  """
  file_coverage = FileCoverageData.Get(
      postsubmit_report.gitiles_commit.server_host,
      postsubmit_report.gitiles_commit.project,
      postsubmit_report.gitiles_commit.ref,
      postsubmit_report.gitiles_commit.revision, file_path,
      postsubmit_report.bucket, postsubmit_report.builder)
  if not file_coverage:
    return None
  total = 0
  covered = 0
  # add a dummy range to simplify logic
  interesting_line_ranges = [{'first': -1, 'last': -1}]
  for line_range in file_coverage.data['lines']:
    for line_num in range(line_range['first'], line_range['last'] + 1):
      if line_num in interesting_lines:
        total += 1
        if line_num == interesting_line_ranges[-1]['last'] + 1:
          interesting_line_ranges[-1]['last'] += 1
        else:
          # Line range gets broken by an uninteresting line
          interesting_line_ranges.append({
              'first': line_num,
              'last': line_num,
              'count': line_range['count']
          })
        if line_range['count'] != 0:
          covered += 1
  return {
      'path': file_path,
      'lines': interesting_line_ranges[1:],
      'summaries': [{
          'name': 'line',
          'total': total,
          'covered': covered
      }],
      'revision': postsubmit_report.gitiles_commit.revision
  }


def _GetActiveFeatureModifers():
  """Returns hashtags for which coverage is to be generated.

  Yields a tuple where first elem is the gerrit hashtag and second is the
  id of the corresponding CoverageReportModifier.
  """
  query = CoverageReportModifier.query(
      CoverageReportModifier.server_host == _CHROMIUM_SERVER_HOST,
      CoverageReportModifier.project == _CHROMIUM_PROJECT,
      CoverageReportModifier.is_active == True).order(
          CoverageReportModifier.gerrit_hashtag)
  more = True
  cursor = None
  while more:
    results, cursor, more = query.fetch_page(
        _PAGE_SIZE,
        start_cursor=cursor,
        config=ndb.ContextOptions(use_cache=False))
    for x in results:
      if x.gerrit_hashtag:
        yield x.gerrit_hashtag, x.key.id()


def _GetFileContentAtCommit(file_path, revision):
  """Returns lines in a file at the specified revision.

  Args:
    file_path (string): chromium/src relative path to file whose content is to
      be fetched. Must start with '//'.
    revision (string): commit hash of the revision.

  Returns:
    A list of strings representing the lines in the file. If file is not found
    at the specified revision, an empty list is returned.
  """
  assert file_path.startswith('//'), 'All file path should start with "//".'
  content = _CHROMIUM_REPO.GetSource(file_path[2:], revision)
  return content.split('\n') if content else []


def _GetThreadTimeoutSeconds():
  return 120


def _GetFeatureCoverageForFile(file_coverage_task_queue,
                               file_coverage_output_queue):
  """Derives coverage of file limited to a feature.
  
  This function is supposed to be invoked by a worked thread. The thread takes
  input from file_coverage_task_queue.get() in a blocking manner and puts the
  output in file_coverage_output_queue. If no input is found within stipulated
  time, the thread dies out silently.
  """
  while True:
    try:
      file_path, commits_list, postsubmit_report = file_coverage_task_queue.get(
          timeout=_GetThreadTimeoutSeconds())
      file_path = '//' + file_path
      interesting_lines_overall = set()
      for commits in commits_list:
        feature_commit = commits['feature_commit']
        parent_commit = commits['parent_commit']
        latest_lines = _GetFileContentAtCommit(
            file_path, postsubmit_report.gitiles_commit.revision)
        feature_commit_lines = _GetFileContentAtCommit(file_path,
                                                       feature_commit)
        assert feature_commit_lines, (
            "File Content not found for path %s at commit %s (CL: %s)" %
            (file_path, commit['feature_commit'], commit['cl_number']))

        parent_commit_lines = _GetFileContentAtCommit(file_path, parent_commit)

        interesting_lines = _CalculateInterestingLines(latest_lines,
                                                       feature_commit_lines,
                                                       parent_commit_lines)
        interesting_lines_overall = (
            interesting_lines_overall | interesting_lines)

      coverage = _CalculateFeatureCoverageForFile(postsubmit_report, file_path,
                                                  interesting_lines_overall)
      if not coverage or coverage['summaries'][0]['total'] > 0:
        # We want to export coverage data only in two cases
        #
        # 1. If the file coverage could not be calculated. This could happen
        # because the latest postsubmit report didn't have the coverage
        # of the desired file. This is important because we want to know what
        # percentage of files have coverage info unknown
        #
        # 2. If coverage['total'] > 0. This is the normal use case.
        # If coverage['total'] = 0, it means that coverage for no interesting
        # line in the file was available. This could happen in the case
        # when all interesting line changes were commits/blankspaces etc.
        file_coverage_output_queue.put((file_path, coverage))
    except Queue.Empty:
      return


def _ExportFeatureCoverage(postsubmit_report):
  """Exports coverage metrics to Bigquery for 'active' features.

  Args:
    postsubmit_report(PostsubmitReport): Full codebase report which acts as
                        input to the algorithm for finding coverage per feature.
  """

  def _FlushCoverage(entities,
                     bqrows,
                     total_entities,
                     total_bqrows,
                     gerrit_hashtag,
                     last=False):
    # Flush the data in a batch and release memory.
    if len(bqrows) < 100 and not (last and bqrows):
      return entities, bqrows, total_entities, total_bqrows
    ndb.put_multi(entities)
    total_entities += len(entities)
    logging.info('Dumped %d coverage data entries for feature %s', total,
                 gerrit_hashtag)
    bigquery_helper.ReportRowsToBigquery(bqrows, 'findit-for-me',
                                         'code_coverage_summaries',
                                         'feature_coverage')
    total_bqrows += len(bqrows)
    logging.info('Added %d rows added for feature %s', total_bqrows,
                 gerrit_hashtag)
    return [], [], total_entities, total_bqrows

  for gerrit_hashtag, modifier_id in _GetActiveFeatureModifers():
    file_coverage_task_queue = Queue.Queue()
    file_coverage_output_queue = Queue.Queue()
    file_to_commits = _GetFileToCommits(gerrit_hashtag)
    workers = []
    try:
      # Prepare threads
      for _ in range(_NUM_THREADS):
        worker = threading.Thread(
            target=_GetFeatureCoverageForFile,
            args=(file_coverage_task_queue, file_coverage_output_queue))
        worker.daemon = True
        worker.start()
        workers.append(worker)

      # Populate Task Queue
      for file_path, commits_list in file_to_commits.items():
        file_coverage_task_queue.put(
            (file_path, commits_list, postsubmit_report))

      # Process outputs
      entities = []
      bqrows = []
      total_entities = 0
      total_bqrows = 0
      while True:
        file_path, coverage = file_coverage_output_queue.get(
            timeout=_GetThreadTimeoutSeconds())
        total = None
        covered = None
        if coverage:
          entities.append(
              FileCoverageData.Create(
                  server_host=postsubmit_report.gitiles_commit.server_host,
                  project=postsubmit_report.gitiles_commit.project,
                  ref=postsubmit_report.gitiles_commit.ref,
                  revision=postsubmit_report.gitiles_commit.revision,
                  path=file_path,
                  bucket=postsubmit_report.bucket,
                  builder=postsubmit_report.builder,
                  data=coverage,
                  modifier_id=modifier_id))
          total = coverage['summaries'][0]['total']
          covered = coverage['summaries'][0]['covered']
        bqrows.append({
            'project': postsubmit_report.gitiles_commit.project,
            'revision': postsubmit_report.gitiles_commit.revision,
            'builder': postsubmit_report.builder,
            'gerrit_hashtag': gerrit_hashtag,
            'modifier_id': modifier_id,
            'path': file_path[2:],
            'total_lines': total,
            'covered_lines': covered,
            'commit_timestamp': postsubmit_report.commit_timestamp.isoformat(),
            'insert_timestamp': time_util.GetUTCNow().isoformat()
        })
        _FlushCoverage(entities, bqrows, total_entities, total_bqrows,
                       gerrit_hashtag)
    except Queue.Empty:
      pass
    finally:
      # Flush remaining data and close threads
      _FlushCoverage(
          entities,
          bqrows,
          total_entities,
          total_bqrows,
          gerrit_hashtag,
          last=True)
      for worker in workers:
        worker.join()


def _GetAllowedBuilders():
  return _SOURCE_BUILDERS


def ExportFeatureCoverage():
  # NDB caches each result in the in-context cache while accessing.
  # This is problematic as due to the size of the result set,
  # cache grows beyond the memory quota. Turn this off to prevent oom errors.
  #
  # Read more at:
  # https://cloud.google.com/appengine/docs/standard/python/ndb/cache#incontext
  # https://github.com/googlecloudplatform/datastore-ndb-python/issues/156#issuecomment-110869490
  context = ndb.get_context()
  context.set_cache_policy(False)
  context.set_memcache_policy(False)

  for builder in _GetAllowedBuilders().keys():
    # Fetch latest full codebase coverage report for the builder
    query = PostsubmitReport.query(
        PostsubmitReport.gitiles_commit.server_host == _CHROMIUM_SERVER_HOST,
        PostsubmitReport.gitiles_commit.project == _CHROMIUM_PROJECT,
        PostsubmitReport.bucket == 'ci', PostsubmitReport.builder == builder,
        PostsubmitReport.visible == True).order(
            -PostsubmitReport.commit_timestamp)
    report = query.fetch(limit=1)[0]
    _ExportFeatureCoverage(report)
