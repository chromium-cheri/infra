# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json

from analysis.analysis_testcase import AnalysisTestCase
from analysis.stacktrace import CalleeLine
from analysis.stacktrace import ProfilerStackFrame
from analysis.type_enums import CallStackFormatType
from analysis.type_enums import LanguageType
from analysis.uma_sampling_profiler_parser import UMASamplingProfilerParser
from libs.deps.dependency import Dependency

class UMASamplingProfilerParserTest(AnalysisTestCase):

  def testReturnNoneForEmptyStacktrace(self):
    parser = UMASamplingProfilerParser()
    stacks = [{"frames": []}]
    deps = {'chrome/': Dependency('chrome/', 'https://repo', '1')}
    self.assertIsNone(parser.Parse(stacks, deps))

  def testParseFrameWithMissingFields(self):
    """Tests parsing a frame with the optional fields missing."""
    parser = UMASamplingProfilerParser()
    stacks = [{"frames": [{
        "difference": 0.01,
        "log_change_factor": -8.1,
        "responsible": False,
        # other fields are absent e.g. filename
    }]}]
    deps = {'chrome/': Dependency('chrome/', 'https://repo', '1')}
    stacktrace = parser.Parse(stacks, deps)
    frame = stacktrace.stacks[0].frames[0]

    self.assertEqual(frame.index, 0)
    self.assertEqual(frame.difference, 0.01)
    self.assertEqual(frame.log_change_factor, -8.1)
    self.assertEqual(frame.responsible, False)
    self.assertIsNone(frame.dep_path)
    self.assertIsNone(frame.function)
    self.assertIsNone(frame.file_path)
    self.assertIsNone(frame.raw_file_path)
    self.assertIsNone(frame.repo_url)
    self.assertIsNone(frame.function_start_line)
    self.assertIsNone(frame.callee_lines)

  def testParseFrame(self):
    """Tests successfully parsing a stacktrace with one frame."""
    parser = UMASamplingProfilerParser()
    stacks = [{"frames": [{
        "difference": 0.01,
        "log_change_factor": -8.1,
        "responsible": False,
        "filename": "chrome/app/chrome_exe_main_win.cc",
        "function_name": "wWinMain",
        "function_start_line": 484,
        "callee_lines": [{"line": 490, "sample_fraction": 0.9},
                         {"line": 511, "sample_fraction": 0.1}]

    }]}]
    deps = {'chrome/': Dependency('chrome/', 'https://repo', '1')}
    stacktrace = parser.Parse(stacks, deps)
    frame = stacktrace.stacks[0].frames[0]

    self.assertEqual(stacktrace.crash_stack.frames[0], frame)
    self.assertEqual(stacktrace.stacks[0].priority, float('inf'))
    self.assertEqual(stacktrace.stacks[0].language_type, LanguageType.CPP)
    self.assertEqual(stacktrace.stacks[0].format_type,
                      CallStackFormatType.DEFAULT)

    self.assertEqual(frame.index, 0)
    self.assertEqual(frame.difference, 0.01)
    self.assertEqual(frame.log_change_factor, -8.1)
    self.assertEqual(frame.responsible, False)
    self.assertEqual(frame.dep_path, 'chrome/')
    self.assertEqual(frame.function, 'wWinMain')
    self.assertEqual(frame.file_path, 'app/chrome_exe_main_win.cc')
    self.assertEqual(frame.raw_file_path, 'chrome/app/chrome_exe_main_win.cc')
    self.assertEqual(frame.repo_url, 'https://repo')
    self.assertEqual(frame.function_start_line, 484)
    expected_callee_lines = (
        CalleeLine(line=490, sample_fraction=0.9),
        CalleeLine(line=511, sample_fraction=0.1),
    )
    self.assertEqual(frame.callee_lines, expected_callee_lines)

  def testParseJavaFrame(self):
    """Tests that the language_type is set properly when given a Java frame."""
    parser = UMASamplingProfilerParser()
    stacks = [{"frames": [{
        "difference": 0.01,
        "log_change_factor": -8.1,
        "responsible": False,
        "filename": "chrome/app/chrome_exe_main_win.java",
        "function_name": "wWinMain",
        "function_start_line": 484,
        "callee_lines": [{"line": 490, "sample_fraction": 0.9},
                         {"line": 511, "sample_fraction": 0.1}]

    }]}]
    deps = {'chrome/': Dependency('chrome/', 'https://repo', '1')}
    stacktrace = parser.Parse(stacks, deps)
    self.assertEqual(stacktrace.stacks[0].language_type, LanguageType.JAVA)

