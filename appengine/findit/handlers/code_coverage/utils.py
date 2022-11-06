# Copyright 2021 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import cloudstorage

from common.findit_http_client import FinditHttpClient
from gae_libs.gitiles.cached_gitiles_repository import CachedGitilesRepository
from model.code_coverage import CoverageReportModifier
from model.code_coverage import DependencyRepository
from waterfall import waterfall_config

# Cloud storage bucket used to store the source files fetched from gitile.
_SOURCE_FILE_GS_BUCKET = 'source-files-for-coverage'

# Regex to identify all test related files
TEST_FILE_REGEX = r'(^|.+\/)test(s|ing)?\/.+|.+(T|t)ests?\..*'


def GetPostsubmitPlatformInfoMap(luci_project):
  """Returns a map of postsubmit platform information.

  The map contains per-luci_project platform information, and following is
  an example config:
  {
    'postsubmit_platform_info_map': {
      'chromium': {
        'linux': {
          'bucket': 'ci',
          'buider': 'linux-code-coverage',
          'coverage_tool': 'clang',
          'ui_name': 'Linux (C/C++)',
        }
      }
    }
  }
  """
  return waterfall_config.GetCodeCoverageSettings().get(
      'postsubmit_platform_info_map', {}).get(luci_project, {})


def GetAllowedGitilesConfigs():
  """Returns the set of valid gitiles configurations.

  The returned structure contains the tree of valid hosts, projects, and refs.

  Please note that the hosts in the config are gitiles hosts instead of gerrit
  hosts, such as: 'chromium.googlesource.com'.

  Example config:
  {
    'allowed_gitiles_configs': {
      'chromium.googlesource.com': {
        'chromium/src': [
          'refs/heads/main',
        ]
      }
    }
  }
  """
  return waterfall_config.GetCodeCoverageSettings().get(
      'allowed_gitiles_configs', {})


def GetAllowedGerritConfigs():
  """Returns the set of valid gerrit configurations.

  The returned structure contains the map of valid gerrit_hosts to projects.

  Example config:
  {
    'allowed_gerrit_configs': {
      'chromium-review.googlesource.com': [
        'chromium/src'
      ]
    }
  }
  """
  return waterfall_config.GetCodeCoverageSettings().get(
      'allowed_gerrit_configs', {})


def GetMatchedDependencyRepository(manifest, file_path):  # pragma: no cover.
  """Gets the matched dependency in the manifest of the report.

  Args:
    manifest (DependencyRepository): Entity containing mapping from path prefix
                                     to corresponding repo.
    file_path (str): Source absolute path to the file.

  Returns:
    A DependencyRepository if a matched one is found and it is allowed,
    otherwise None.
  """
  assert file_path.startswith('//'), 'All file path should start with "//".'

  for dep in manifest:
    if file_path.startswith(
        dep.path) and dep.server_host in GetAllowedGitilesConfigs():
      return dep

  return None


def GetActiveReferenceCommits(server_host, project):
  """Returns commits against which coverage is to be generated.

  Returns ids of the CoverageReportModifier corresponding to the active
  reference commits.
  """
  query = CoverageReportModifier.query(
      CoverageReportModifier.server_host == server_host,
      CoverageReportModifier.project == project,
      CoverageReportModifier.is_active == True)
  modifier_ids = []
  for x in query.fetch():
    if x.reference_commit:
      modifier_ids.append(x.key.id())
  return modifier_ids


def GetLastActiveReferenceCommitForYear(server_host, project, year):
  """Returns last active commit for a given year

  Args:
    server_host (str): Gitiles hostname, e.g. "chromium.googlesource.com".
    project (str): Gitiles project name, e.g. "chromium/src.git".
    year (int): Year whose last commit is desired.
  """
  modifier_ids = GetActiveReferenceCommits(server_host, project)
  reference_commits = []
  for modifier_id in modifier_ids:
    modifier = CoverageReportModifier.Get(modifier_id)
    if modifier.reference_commit_timestamp.year == year:
      reference_commits.append(
          (modifier.reference_commit_timestamp, modifier_id))
  reference_commits.sort()
  return reference_commits[-1][1]


def GetFileContentFromGitiles(manifest, file_path,
                              revision):  # pragma: no cover.
  """Fetches the content of a specific revision of a file from gitiles.

  Args:
    manifest (DependencyRepository): Entity containing mapping from path prefix
                                     to corresponding repo.
    file_path (str): Source absolute path to the file.
    revision (str): The gitile revision of the file.

  Returns:
    The content of the source file."""
  assert file_path.startswith('//'), 'All file path should start with "//".'
  assert revision, 'A valid revision is required'

  dependency = GetMatchedDependencyRepository(manifest, file_path)
  assert dependency, ('%s file does not belong to any dependency repository' %
                      file_path)

  # Calculate the relative path to the root of the dependency repository itself.
  relative_file_path = file_path[len(dependency.path):]
  repo = CachedGitilesRepository(FinditHttpClient(), dependency.project_url)
  return repo.GetSource(relative_file_path, revision)


def ComposeSourceFileGsPath(manifest, file_path, revision):
  """Composes a cloud storage path for a specific revision of a source file.

  Args:
    manifest (DependencyRepository): Entity containing mapping from path prefix
                                     to corresponding repo.
    file_path (str): Source absolute path to the file.
    revision (str): The gitile revision of the file in its own repo.

  Returns:
    Cloud storage path to the file, in the format /bucket/object. For example,
    /source-files-for-coverage/chromium.googlesource.com/v8/v8/src/date.cc/1234.
  """
  assert file_path.startswith('//'), 'All file path should start with "//".'
  assert revision, 'A valid revision is required'

  dependency = GetMatchedDependencyRepository(manifest, file_path)
  assert dependency, ('%s file does not belong to any dependency repository' %
                      file_path)

  # Calculate the relative path to the root of the dependency repository itself.
  relative_file_path = file_path[len(dependency.path):]
  return '/%s/%s/%s/%s/%s' % (_SOURCE_FILE_GS_BUCKET, dependency.server_host,
                              dependency.project, relative_file_path, revision)


def WriteFileContentToGs(gs_path, content):  # pragma: no cover.
  """Writes the content of a file to cloud storage.

  Args:
    gs_path (str): Path to the file, in the format /bucket/object.
    content (str): Content of the file.
  """
  write_retry_params = cloudstorage.RetryParams(backoff_factor=2)
  with cloudstorage.open(
      gs_path, 'w', content_type='text/plain',
      retry_params=write_retry_params) as f:
    f.write(content)


def GetFileContentFromGs(gs_path):  # pragma: no cover.
  """Reads the content of a file in cloud storage.

  This method is more expensive than |_IsFileAvailableInGs|, so if the goal is
  to check if a file exists, |_IsFileAvailableInGs| is preferred.

  Args:
    gs_path (str): Path to the file, in the format /bucket/object.

  Returns:
    The content of the file if it exists, otherwise None."""
  try:
    with cloudstorage.open(gs_path) as f:
      return f.read()
  except cloudstorage.NotFoundError:
    return None


def ExtractLineCoverageFromLlvmData(segments):  # pragma: no cover
  """Returns the line coverage info based on the segments.

  A segment is a llvm construct signifying an area of code. Each segment is
  another list with five values in the following order:
  /// The line where this segment begins.
  unsigned Line;
  /// The column where this segment begins.
  unsigned Col;
  /// The execution count, or zero if no count was recorded.
  uint64_t Count;
  /// When false, the segment was uninstrumented or skipped.
  bool HasCount;
  /// Whether this enters a new region or returns to a previous count.
  bool IsRegionEntry;

  Args:
    segments(list): A list of segments for a file.

  Returns:
    A mapping from line number to a boolean indicating line is covered or not.
  """

  def _get_line_num(segment):
    """Returns line number."""
    return segment[0]

  def _get_col_num(segment):
    """Returns column number."""
    return segment[1]

  def _get_count(segment):
    """Returns number of times this segment is executed."""
    return segment[2]

  def _has_count(segment):
    """Returns True if this segment was instrumented and *not* skipped."""
    return segment[3]

  def _is_region_entry(segment):
    """Returns True if segment enters a new region."""
    return segment[4]

  line_data = {}

  # The most recent segment that starts from a previous line.
  wrap_segment = None

  current_line_num = 0
  current_line_segments = []
  next_segment_index = 0

  while current_line_num <= _get_line_num(segments[-1]):
    # Calculate the execution count for each line. Follow the logic in llvm-cov:
    # https://github.com/llvm-mirror/llvm/blob/3b35e17b21e388832d7b560a06a4f9eeaeb35330/lib/ProfileData/Coverage/CoverageMapping.cpp#L686
    current_line_num += 1
    if current_line_segments:
      wrap_segment = current_line_segments[-1]

    current_line_segments = []
    while (next_segment_index < len(segments) and
           _get_line_num(segments[next_segment_index]) == current_line_num):
      current_line_segments.append(segments[next_segment_index])
      next_segment_index += 1

    def _is_start_of_region(segment):
      return _has_count(segment) and _is_region_entry(segment)

    line_starts_new_region = any(
        [_is_start_of_region(segment) for segment in current_line_segments])
    is_start_of_skipped_region = (
        current_line_segments and not _has_count(current_line_segments[0]) and
        _is_region_entry(current_line_segments[0]))
    is_coverable = not is_start_of_skipped_region and (
        (wrap_segment and _has_count(wrap_segment)) or line_starts_new_region)
    if not is_coverable:
      continue

    execution_count = 0
    if wrap_segment:
      execution_count = _get_count(wrap_segment)

    for segment in current_line_segments:
      if _is_start_of_region(segment):
        execution_count = max(execution_count, _get_count(segment))

    line_data[current_line_num] = execution_count > 0

  return line_data
