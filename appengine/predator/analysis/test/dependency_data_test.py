# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from analysis.analysis_testcase import AnalysisTestCase
from analysis.chrome_crash_data import ChromeCrashData
from analysis.dependency_data import DependencyData
from analysis import stacktrace
from libs.deps.dependency import Dependency
from libs.deps.dependency import DependencyRoll
from libs.deps.chrome_dependency_fetcher import ChromeDependencyFetcher

class DependencyDataTest(AnalysisTestCase):

  def _GetDummyDependencyData(self):
    return DependencyData('win', '54.0.2835.0', ('54.0.2834.0', '54.0.2835.0'),
                          ChromeDependencyFetcher(self.GetMockRepoFactory()))


  @mock.patch('libs.deps.chrome_dependency_fetcher.ChromeDependencyFetcher.'
              'GetDependency')
  def testGetCrashedVersionDeps(self, mock_get_dependency):
    dep_data = self._GetDummyDependencyData()
    regression_version_deps = {
        'src/': Dependency('src/', 'https://repo', 'rev')
    }
    mock_get_dependency.return_value = regression_version_deps
    self.assertEqual(dep_data.GetCrashedVersionDeps(), regression_version_deps)

  def testCrashedVersionDepsReturnsCache(self):
    """Tests that ``_CrashedVersionDeps`` returns cached value."""
    dep_data = self._GetDummyDependencyData()
    regression_version_deps = {
        'src/': Dependency('src/', 'https://repo', 'rev')
    }
    dep_data._regression_version_deps = regression_version_deps
    self.assertEqual(dep_data.GetCrashedVersionDeps(), regression_version_deps)

  def testDependencies(self):
    """Tests ``GetDependencies`` gets filtered ``_regression_version_deps``."""
    dep_data = self._GetDummyDependencyData()
    chromium_dep = Dependency('src/', 'https://repo', 'rev1')
    dep_data._regression_version_deps = {
        chromium_dep.path: chromium_dep,
        'src/dummy': Dependency('src/dummy', 'https://r', 'rev2')
    }
    stack = stacktrace.CallStack(0, frame_list=[
        stacktrace.StackFrame(0, 'src/', 'func', 'a.cc', 'src/a.cc', [5])])
    stacks_list = [stack]
    self.assertEqual(dep_data.GetDependencies(stacks_list),
                     {chromium_dep.path: chromium_dep})

  def testReturnEmptyDependenciesIfEmptyStacksList(self):
    """Tests that ``GetDependencies`` returns {} when stacks_list is Empty."""
    dep_data = self._GetDummyDependencyData()
    stacks_list = []
    self.assertEqual(dep_data.GetDependencies(stacks_list), {})

  def testDependenciesReturnsCache(self):
    """Tests that ``GetDependencies`` returns cached ``_dependencies`` value."""
    dep_data = self._GetDummyDependencyData()
    deps = {'src/': Dependency('src/', 'https://repo', 'rev')}
    dep_data._dependencies = deps
    self.assertEqual(dep_data.GetDependencies(None), deps)

  def testDependencyRollsReturnsCache(self):
    """Tests ``GetDependencyRolls`` returns cached ``_dependency_rolls``."""
    dep_data = self._GetDummyDependencyData()
    dep_roll = {'src/': DependencyRoll('src/', 'https://repo', 'rev0', 'rev3')}
    dep_data._dependency_rolls = dep_roll
    self.assertEqual(dep_data.GetDependencyRolls([]), dep_roll)

  def testDependencyRollsWhenRegressionRangeIsEmpty(self):
    """Tests that ``GetDependencyRolls`` is {} if regression_range is empty."""
    dep_data = self._GetDummyDependencyData()
    stack = stacktrace.CallStack(0, frame_list=[
        stacktrace.StackFrame(0, 'src/', 'func', 'a.cc', 'src/a.cc', [5])])
    stacks_list = [stack]
    dep_data._regression_range = None
    self.assertEqual(dep_data.GetDependencyRolls(stacks_list), {})

  @mock.patch('libs.deps.chrome_dependency_fetcher.ChromeDependencyFetcher.'
              'GetDependencyRollsDict')
  def testDependencyRoll(self, mock_get_dependency_rolls):
    """Tests parsing dependency rolls from regression_range."""
    dep_roll = DependencyRoll('src/', 'https://repo', 'rev1', 'rev6')
    regression_rolls = {
        dep_roll.path: dep_roll,
        'src/dummy': DependencyRoll('src/dummy', 'https://r', 'rev2', 'rev4'),
        'src/add': DependencyRoll('src/add', 'https://rr', None, 'rev5')
    }
    mock_get_dependency_rolls.return_value = regression_rolls

    dep_data = self._GetDummyDependencyData()
    dep_data._regression_range = ('rev1', 'rev6')
    chromium_dep = Dependency('src/', 'https://repo', 'rev1')
    dep_data._regression_version_deps = {
        chromium_dep.path: chromium_dep,
        'src/dummy': Dependency('src/dummy', 'https://r', 'rev2')}
    stack = stacktrace.CallStack(0, frame_list=[
        stacktrace.StackFrame(0, 'src/', 'func', 'a.cc', 'src/a.cc', [5])])
    stacks_list = [stack]

    self.assertEqual(dep_data.GetDependencyRolls(stacks_list),
                     {dep_roll.path: dep_roll})
