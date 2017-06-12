# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from analysis.crash_data import CrashData
from analysis.dependency_data import DependencyData
from analysis import parse_util
from analysis.stacktrace import CallStackBuffer
from analysis.stacktrace import StacktraceBuffer
from analysis.stacktrace import StackFrame

# TODO(cweakliam): Rename CrashData to something more generic now that Predator
# deals with regressions as well as crashes

class UMASamplingProfilerData(CrashData):
  """Data about a regression from the UMA Sampling Profiler.

  Properties:
    identifiers (dict): The key value pairs to uniquely identify a
      ``CrashData``.
    crashed_version (str): The version of project in which the regression
      occurred.
    signature (str): The signature of the regression.
    platform (str): The platform name; e.g., 'win', 'mac', 'linux', 'android',
      'ios', etc.
    stacktrace (Stacktrace): Collection of call stacks storing data about the
      functions involved in the regression.
    regression_range (pair or None): a pair of the last-good and first-bad
      versions.
    dependencies (dict): A dict from dependency paths to
      ``Dependency`` objects. The keys are all those deps which are
      used by both the ``crashed_version`` of the code, and at least
      one frame in the ``stacktrace.stacks``.
    dependency_rolls (dict) A dict from dependency
      paths to ``DependencyRoll`` objects. The keys are all those
      dependencies which (1) occur in the regression range for the
      ``platform`` where the regression occurred, (2) neither add nor delete
      a dependency, and (3) are also keys of ``dependencies``.
  """

  def __init__(self, regression_data, dep_fetcher):
    """
    Args:
      regression_data (dict): Dicts sent through Pub/Sub by UMA Sampling
      Profiler. For example:
      {
       "platform": "win",
       "process_type": "BROWSER_PROCESS",
       "startup_phase": "MAIN_LOOP_START",
       "thread_type": "UI_THREAD",
       "collection_trigger": "PROCESS_STARTUP",
       "chrome_releases": [
          {"version": "54.0.2834.0", "channel": "canary"},
          {"version": "54.0.2835.0", "channel": "canary"},
       ],
       "subtree_root_depth": 19,
       "subtree_stacks": [<list of stacks in dict form>],
      }
      dep_fetcher (ChromeDependencyFetcher): Dependency fetcher that can fetch
        all dependencies related to a regression version.
    """
    self._platform = regression_data['platform']
    self.process_type = regression_data['process_type']
    self.startup_phase = regression_data['startup_phase']
    self.thread_type = regression_data['thread_type']
    self.collection_trigger = regression_data['collection_trigger']
    self.chrome_releases = regression_data['chrome_releases']
    self.subtree_root_depth = regression_data['subtree_root_depth']
    self.subtree_stacks = regression_data['subtree_stacks']

    self._crashed_version = regression_data['chrome_releases'][1]['version']
    self._signature = {
        'platform': regression_data['platform'],
        'process_type': regression_data['process_type'],
        'thread_type': regression_data['thread_type'],
        'collection_trigger': regression_data['collection_trigger'],
        'subtree_root_depth': regression_data['subtree_root_depth'],
    }

    self._stacktrace_str = ''
    self._stacktrace = None
    self._dependency_data = DependencyData(self._platform,
                                           self._crashed_version,
                                           self.regression_range, dep_fetcher)

  @property
  def stacktrace(self):
    """Parses ``subtree_stacks`` dict and returns ``Stacktrace`` object."""
    if self._stacktrace:
      return self._stacktrace

    self._stacktrace = _ParseStacktrace(
        self.subtree_stacks, self._dependency_data.GetCrashedVersionDeps())
    if not self._stacktrace:
      logging.warning('Failed to parse the stacktrace %s',
                      self.subtree_stacks)
    return self._stacktrace

  @property
  def regression_range(self):
    """Pair of (last-good, first-bad) versions.

    'First-bad' refers to the first version where the regression was detected.
    """
    last_good = self.chrome_releases[0]['version']
    first_bad = self.chrome_releases[1]['version']
    return last_good, first_bad

  @property
  def dependencies(self):
    """Get all dependencies that are in the stacktrace."""
    return self._dependency_data.GetDependencies(
        self.stacktrace.stacks if self.stacktrace else [])

  @property
  def dependency_rolls(self):
    """Gets all dependency rolls of ``dependencies`` in regression range."""
    return self._dependency_data.GetDependencyRolls(
        self.stacktrace.stacks if self.stacktrace else [])

  @property
  def identifiers(self):
      return {'signature': self.signature,
              'platform': self.platform,
              'regression_range': self.regression_range,
              'channel': self.chrome_releases[1]['channel']}


def _ParseStacktrace(stacks, deps):
  """Parse the list of stacks provided by UMA into a ``Stacktrace`` object.

  Args:
    stacks (list): List of dicts representing stacks, e.g.:
    [
      {
        "frames": [
          {
            "function_start_line": 204,
            "responsible": false,
            "filename": "chrome/app/chrome_exe_main_win.cc",
            "difference": 0.0018545067156028328,
            "log_change_factor": null,
            "function_name": "wWinMain"
          },
          ...
          ]
      },
      ...
    ]
    deps (dict): Map dependency path to its corresponding Dependency.
  Returns: ``Stacktrace`` object or ``None`` if the stacktrace is empty.
  """
  stacktrace_buffer = StacktraceBuffer()
  for stack in stacks:
    callstack_buffer = CallStackBuffer()

    for index, frame in enumerate(stack['frames']):
      raw_file_path = frame['filename']
      function_name = frame['function_name']
      is_java = raw_file_path.endswith('.java')
      dep_path, normalized_file_path, repo_url = (
          parse_util.GetDepPathAndNormalizedFilePath(raw_file_path,
                                                     deps, is_java))
      frame_object = StackFrame(index, dep_path, function_name,
                                normalized_file_path, raw_file_path, [],
                                repo_url)
      callstack_buffer.frames.append(frame_object)

    stacktrace_buffer.stacks.append(callstack_buffer)

  return stacktrace_buffer.ToStacktrace() or None
