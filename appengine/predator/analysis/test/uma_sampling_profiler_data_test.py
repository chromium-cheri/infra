# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from analysis.analysis_testcase import AnalysisTestCase
from analysis import stacktrace
from libs.deps.dependency import Dependency
from libs.deps.chrome_dependency_fetcher import ChromeDependencyFetcher
from analysis.uma_sampling_profiler_data import UMASamplingProfilerData

_TEST_DATA = {
  "thread_type": "UI_THREAD",
  "collection_trigger": "PROCESS_STARTUP",
  "process_type": "BROWSER_PROCESS",
  "startup_phase": "MAIN_LOOP_START",
  "platform": "win",
  "subtree_stacks": [
    {
      "frames": [
        {
          "function_start_line": 204,
          "responsible": False,
          "filename": "chrome/app/chrome_exe_main_win.cc",
          "difference": 0.0018545067156028328,
          "log_change_factor": None,
          "function_name": "wWinMain"
        },
        {
          "function_start_line": 132,
          "responsible": False,
          "filename": "chrome/app/main_dll_loader_win.cc",
          "difference": 0.0018545067156028328,
          "log_change_factor": 6.189788600421877e-05,
          "function_name": "MainDllLoader::Launch(HINSTANCE__ *)"
        },
      ]
    },
    {
      "frames": [
        {
          "function_start_line": 204,
          "responsible": False,
          "filename": "chrome/app/chrome_exe_main_win.cc",
          "difference": 0.0018545067156028328,
          "log_change_factor": None,
          "function_name": "wWinMain"
        },
      ]
    }
  ],
  "subtree_root_depth": 19,
  "chrome_releases": [
    {
      "version": "54.0.2834.0",
      "channel": "canary"
    },
    {
      "version": "54.0.2835.0",
      "channel": "canary"
    }
  ]
}

class UMASamplingProfilerDataTest(AnalysisTestCase):

  def _GetDummyUMAData(self):
    return UMASamplingProfilerData(
        _TEST_DATA, ChromeDependencyFetcher(self.GetMockRepoFactory()))

  def testTopLevelInfo(self):
    """Tests that the fields for top-level information are set correctly."""
    uma_data = self._GetDummyUMAData()
    self.assertEquals(uma_data.thread_type, 'UI_THREAD')
    self.assertEquals(uma_data.collection_trigger, 'PROCESS_STARTUP')
    self.assertEquals(uma_data.process_type, 'BROWSER_PROCESS')
    self.assertEquals(uma_data.startup_phase, 'MAIN_LOOP_START')
    self.assertEquals(uma_data.platform, 'win')
    self.assertEquals(uma_data.subtree_root_depth, 19)
    self.assertEquals(uma_data.chrome_releases,
                      [{'version': '54.0.2834.0', 'channel': 'canary'},
                       {'version': '54.0.2835.0', 'channel': 'canary'}])
    self.assertEquals(uma_data.crashed_version, '54.0.2835.0')
    self.assertEquals(uma_data.regression_range, ('54.0.2834.0', '54.0.2835.0'))
    self.assertEquals(uma_data.signature, {
        'platform': 'win',
        'process_type': 'BROWSER_PROCESS',
        'thread_type': 'UI_THREAD',
        'collection_trigger': 'PROCESS_STARTUP',
        'subtree_root_depth': 19,
    })
    self.assertEquals(uma_data.identifiers, {
        'signature': uma_data.signature,
        'platform': 'win',
        'regression_range': uma_data.regression_range,
        'channel': 'canary'
    })


  @mock.patch('libs.deps.chrome_dependency_fetcher.ChromeDependencyFetcher'
              '.GetDependency')
  def testStacktraceParsing(self, mock_get_dependency):
    """Test that ``stacktrace`` successfully parses a stacktrace."""
    mock_get_dependency.return_value = {
        'chrome/': Dependency('chrome/', 'https://repo', 'rev1')
    }

    uma_data = self._GetDummyUMAData()
    actual_stack_trace = uma_data.stacktrace

    stack_frame0 = stacktrace.StackFrame(
        0, 'chrome/', 'wWinMain', '/app/chrome_exe_main_win.cc',
        'chrome/app/chrome_exe_main_win.cc', [], '')
    stack_frame1 = stacktrace.StackFrame(
        1, 'chrome/', 'MainDllLoader::Launch(HINSTANCE__ *)',
        '/app/main_dll_loader_win.cc',
        'chrome/app/main_dll_loader_win.cc', [], '')
    frames0 = (stack_frame0, stack_frame1)
    stack_frame2 = stacktrace.StackFrame(
        0, 'chrome/', 'wWinMain', '/app/chrome_exe_main_win.cc',
        'chrome/app/chrome_exe_main_win.cc', [], '')
    frames1 = (stack_frame2,)
    call_stack0 = stacktrace.CallStack(float('inf'), frames0,
                                       stacktrace.CallStackFormatType.DEFAULT,
                                       stacktrace.LanguageType.CPP)
    call_stack1 = stacktrace.CallStack(float('inf'), frames1,
                                       stacktrace.CallStackFormatType.DEFAULT,
                                       stacktrace.LanguageType.CPP)
    stacks = (call_stack0, call_stack1)
    expected_stacktrace = stacktrace.Stacktrace(stacks, call_stack0)

    self._VerifyTwoStackFramesEqual(stack_frame0,
                                    actual_stack_trace.stacks[0].frames[0])

    self._VerifyTwoStacktracesEqual(actual_stack_trace, expected_stacktrace)

  def testParseStacktraceReturnsCache(self):
    """Tests that ``stacktrace`` returns cached ``_stacktrace`` value."""
    uma_data = self._GetDummyUMAData()
    stack = stacktrace.CallStack(1)
    expected_stacktrace = stacktrace.Stacktrace([stack], stack)
    uma_data._stacktrace = expected_stacktrace
    self._VerifyTwoStacktracesEqual(uma_data.stacktrace, expected_stacktrace)

  @mock.patch('analysis.uma_sampling_profiler_data._ParseStacktrace')
  @mock.patch('libs.deps.chrome_dependency_fetcher.'
              'ChromeDependencyFetcher.GetDependency')
  def testParseStacktraceFailed(self, mock_get_dependency,
                                mock_parse_stacktrace):
    """Tests that ``stacktrace`` is None when failed to parse stacktrace."""
    mock_get_dependency.return_value = {}
    mock_parse_stacktrace.return_value = None
    uma_data = self._GetDummyUMAData()
    self.assertIsNone(uma_data.stacktrace)

  @mock.patch('analysis.dependency_data.DependencyData.GetDependencies')
  def testDependencies(self, mock_get_dependencies):
    """Tests that ``dependencies``` calls GetDependencies."""
    uma_data = self._GetDummyUMAData()
    stack = stacktrace.CallStack(0, frame_list=[
        stacktrace.StackFrame(0, 'src/', 'func', 'a.cc', 'src/a.cc', [5])])
    stacktrace_field = stacktrace.Stacktrace([stack], stack)
    uma_data._stacktrace = stacktrace_field

    _ = uma_data.dependencies

    mock_get_dependencies.assert_called_with(uma_data.stacktrace.stacks)

  @mock.patch('analysis.dependency_data.DependencyData.GetDependencyRolls')
  def testDependencyRolls(self, mock_get_dependency_rolls):
    """Tests that ``dependency_rolls``` calls GetDependencyRolls."""
    uma_data = self._GetDummyUMAData()
    stack = stacktrace.CallStack(0, frame_list=[
        stacktrace.StackFrame(0, 'src/', 'func', 'a.cc', 'src/a.cc', [5])])
    stacktrace_field = stacktrace.Stacktrace([stack], stack)
    uma_data._stacktrace = stacktrace_field

    _ = uma_data.dependency_rolls

    mock_get_dependency_rolls.assert_called_with(uma_data.stacktrace.stacks)
