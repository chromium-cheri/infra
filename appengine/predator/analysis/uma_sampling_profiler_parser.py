# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from analysis import parse_util
from analysis.stacktrace import CalleeLine
from analysis.stacktrace import CallStackBuffer
from analysis.stacktrace import ProfilerStackFrame
from analysis.stacktrace import StacktraceBuffer
from analysis.stacktrace_parser import StacktraceParser
from analysis.type_enums import LanguageType

class UMASamplingProfilerParser(StacktraceParser):

  def Parse(self, stacks, deps): # pylint: disable=W0221
    """Parse the list of stacks provided by UMA into a ``Stacktrace`` object.

    Args:
      stacks (list): List of dicts representing stacks, e.g.:
      [
        {
          "frames": [
            {
              "difference": 0.0018545067156028328,
              "log_change_factor": -8.1878,
              "responsible": false,
              "filename": "chrome/app/chrome_exe_main_win.cc",
              "function_name": "wWinMain",
              "function_start_line": 484,
              "callee_lines": [{"line": 490, "sample_fraction": 0.9},
                               {"line": 511, "sample_fraction": 0.1}]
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
        frame_object, language_type = self._ParseFrame(frame, index, deps)
        callstack_buffer.frames.append(frame_object)
      if callstack_buffer:
        callstack_buffer.language_type = language_type
        stacktrace_buffer.stacks.append(callstack_buffer)
    return stacktrace_buffer.ToStacktrace() or None

  def _ParseFrame(self, frame, index, deps):
    """Convert frame dict into ``ProfilerStackFrame`` object.

    Args:
      frame (dict): Dict representing a stack frame from UMA Sampling Profiler.
      index (int): Index (or depth) of the frame in the call stack.
      deps (dict): Map dependency path to its corresponding Dependency.
    Returns: ``ProfilerStackFrame`` object and ``LanguageType`` of the frame.
    """
    difference = frame['difference']
    log_change_factor = frame['log_change_factor']
    responsible = frame['responsible']
    is_java = False
    # the following fields may not be present
    raw_file_path = frame.get('filename')
    if raw_file_path:
      is_java = raw_file_path.endswith('.java')
      dep_path, normalized_file_path, repo_url = (
          parse_util.GetDepPathAndNormalizedFilePath(raw_file_path,
                                                     deps, is_java))
    else:
      dep_path = None
      normalized_file_path = None
      repo_url = None
    function_name = frame.get('function_name')
    function_start_line = frame.get('function_start_line')
    callee_lines = frame.get('callee_lines')
    if callee_lines:
      callee_lines = [CalleeLine(callee_line_dict['line'],
                                 callee_line_dict['sample_fraction'])
                      for callee_line_dict in callee_lines]
      callee_lines = tuple(callee_lines)

    frame_object = ProfilerStackFrame(index, difference, log_change_factor,
                                      responsible, dep_path, function_name,
                                      normalized_file_path, raw_file_path,
                                      repo_url, function_start_line,
                                      callee_lines)
    language_type = LanguageType.JAVA if is_java else LanguageType.CPP

    return frame_object, language_type

