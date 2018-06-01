# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import re

from google.appengine.ext import ndb
from google.appengine.ext.ndb import msgprop
from protorpc import messages

from libs.test_results.gtest_test_results import RemoveAllPrefixesFromTestName


# TODO: refactoring this method to be a test util, along with the remove prefix
# utils.
def NormalizeTestName(test_name):
  """TODO: add comments and write tests.

  There are two types of parameterized tests: value-parameterized tests and
  type-paramerized tests:
  https://github.com/google/googletest/blob/master/googletest/docs/AdvancedGuide.md

  A/ColorSpaceTest.testNullTransform/11 and
  1/GLES2DecoderPassthroughFixedCommandTest/5.InvalidCommand

  Normalizes if matches, otherwise, returns itself.
  """
  value_parameterized_gtests_regex = r'.+/(.+\..+)/\d+'
  type_parameterized_gtests_regex = r'.+/(.+)/\d+\.(.+)'

  value_match = re.match(value_parameterized_gtests_regex, test_name)
  if value_match:
    return value_match.group(1)

  type_match = re.match(type_parameterized_gtests_regex, test_name)
  if type_match:
    return type_match.group(1) + '.' + type_match.group(2)

  return test_name


class Flake(ndb.Model):
  """Parent flake model which different flake occurrences are grouped under."""

  # Project to which this flake belongs to, for example: chromium, angle. This
  # property matches with LUCI's projects.
  project = ndb.StringProperty(required=True)

  # step_name includes hardward information, but test_type doesn't. For example:
  # step_name 'angle_unittests (with patch) on Android' and
  # 'angle_unittests (with patch) on Windows-10-15063' have the same test_type:
  # 'angle_unittests (with patch)'.
  step_name = ndb.StringProperty(required=True)
  test_type = ndb.StringProperty(required=True)

  # For parameterized gtest, normalized_test_name removes the instantiation
  # and parameters parts.
  # For example: A/ColorSpaceTest.testNullTransform/137 maps to
  # ColorSpaceTest.testNullTransform.
  test_name = ndb.StringProperty(required=True)
  normalized_test_name = ndb.StringProperty(required=True)

  @classmethod
  def GetId(cls, project, step_name, test_name):
    return '%s/%s/%s' % (project, step_name, test_name)

  @classmethod
  def Get(cls, project, step_name, test_name):
    """Gets a Flake entity for a flaky test if it exists."""
    flake_key = ndb.Key(cls, cls.GetId(project, step_name, test_name))
    return flake_key.get()

  @classmethod
  def Create(cls, project, step_name, test_name, test_type):
    """Creates a Flake entity for a flaky test."""
    flake_id = cls.GetId(project, step_name, test_name)
    removed_prefix_test_name = RemoveAllPrefixesFromTestName(test_name)
    normalized_test_name = NormalizeTestName(removed_prefix_test_name)

    return cls(
        project=project,
        step_name=step_name,
        test_name=test_name,
        test_type=test_type,
        normalized_test_name=normalized_test_name,
        id=flake_id)
