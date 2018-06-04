# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Utility functions for processing gtest names."""

import re

# Used to identify the prefix in gtests.
_PRE_TEST_PREFIX = 'PRE_'

# Regular expressions to identify parameterized gtests.
<<<<<<< HEAD
_VALUE_PARAMETEREZED_GTESTS_REGEX = re.compile(r'.+/(.+\..+)/\d+')
_TYPE_PARAMETERIZED_GTESTS_REGEX = re.compile(r'.+/(.+)/\d+\.(.+)')
=======
VALUE_PARAMETEREZED_GTESTS_REGEX = re.compile(r'.+/(.+\..+)/\d+')
TPYE_PARAMETERIZED_GTESTS_REGEX = re.compile(r'.+/(.+)/\d+\.(.+)')
>>>>>>> Address comments.


def RemoveParametersFromTestName(test_name):
  """Removes parameters from parameterized gtest names.

  There are two types of parameterized gtest: value-parameterized tests and
  type-paramerized tests, and for example:
  value-parameterized:
    'A/ColorSpaceTest.testNullTransform/11'
  type-parameterized:
    '1/GLES2DecoderPassthroughFixedCommandTest/5.InvalidCommand'

  After removing the parameters, the examples become
  'ColorSpaceTest.testNullTransform' and
<<<<<<< HEAD
  'GLES2DecoderPassthroughFixedCommandTest.InvalidCommand' respectively.
=======
  'GLES2DecoderPassthroughFixedCommandTest/InvalidCommand' respectively.
>>>>>>> Address comments.

  For more information of parameterized gtests, please refer to:
  https://github.com/google/googletest/blob/master/googletest/docs/
  AdvancedGuide.md
  """
<<<<<<< HEAD
  value_match = _VALUE_PARAMETEREZED_GTESTS_REGEX.match(test_name)
  if value_match:
    return value_match.group(1)

  type_match = _TYPE_PARAMETERIZED_GTESTS_REGEX.match(test_name)
=======
  value_match = VALUE_PARAMETEREZED_GTESTS_REGEX.match(test_name)
  if value_match:
    return value_match.group(1)

  type_match = TPYE_PARAMETERIZED_GTESTS_REGEX.match(test_name)
>>>>>>> Address comments.
  if type_match:
    return type_match.group(1) + '.' + type_match.group(2)

  return test_name


def RemoveAllPrefixesFromTestName(test):
  """Removes prefixes from test names.

  Args:
    test (str): A test's name, eg: 'suite1.PRE_test1'.

  Returns:
    base_test (str): A base test name, eg: 'suite1.test1'.
  """
  test_name_start = max(test.find('.'), 0)
  if test_name_start == 0:
    return test

  test_suite = test[:test_name_start]
  test_name = test[test_name_start + 1:]
<<<<<<< HEAD
  while test_name.startswith(_PRE_TEST_PREFIX):
    test_name = test_name[len(_PRE_TEST_PREFIX):]
  base_test = '%s.%s' % (test_suite, test_name)
  return base_test
=======
  pre_position = test_name.find(_PRE_TEST_PREFIX)
  while pre_position == 0:
    test_name = test_name[len(_PRE_TEST_PREFIX):]
    pre_position = test_name.find(_PRE_TEST_PREFIX)
  base_test = '%s.%s' % (test_suite, test_name)
  return base_test
>>>>>>> Address comments.
