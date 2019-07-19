# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Utility functions for code coverage."""

_METRIC_NAME_DETAIL_MAPPING = {
    'line': (
        '''Line coverage is the percentage of code lines which have been
           executed at least once. Only executable lines within function bodies
           are considered to be code lines.'''),
    'function': (
        '''Function coverage is the percentage of functions which have been
           executed at least once. A function is considered to be executed if
           any of its instantiations are executed.'''),
    'region': (
        '''Region coverage is the percentage of code regions which have been
           executed at least once. A code region may span multiple lines (e.g in
           a large function body with no control flow). However, it's also
           possible for a single line to contain multiple code regions (e.g in
           'return x || y &amp;&amp; z').'''),
    'branch': (
        '''Branch coverage aims to ensure that each one of the possible branch
           from each decision point is executed at least once and thereby
           ensuring that all reachable code is executed.'''),
    'instruction': (
        '''Java bytecode instruction coverage provides information about the
           amount of code that has been executed or missed. This metric is
           completely independent from source formatting and always available,
           even in absence of debug information in the class files.'''),
}


def GetMetricsBasedOnLanguage(language):
  """Gets a list of metrics for the given language.

  Args:
    language(str): Name of the language, such as clang and java.

  Returns:
    A list of dict of following format:
    {'name': clang, 'detail': blala}, where the name is the name of the metric
    and detail is an explaination of what the metric stands for.
  """
  metrics = []
  if language == 'clang':
    metrics = ['line', 'function', 'region']
  elif language == 'java':
    metrics = ['line', 'branch', 'instruction']
  else:
    assert False, 'Unrecognized language: %s' % language

  return [{
      'name': m,
      'detail': _METRIC_NAME_DETAIL_MAPPING.get(m, '')
  } for m in metrics]
