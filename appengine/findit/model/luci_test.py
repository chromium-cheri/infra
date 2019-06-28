# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb


class DisabledVariantsProperty(ndb.PickleProperty):
  """App Engine NDB datastore Property for disabled_variants."""

  def _validate(self, value):
    """Validates a value as a Set.

    Args:
      value: A value to be set on the property.

    Raises:
      TypeError if the value is not an instance of Set.
    """
    if not isinstance(value, set):
      raise TypeError('expected a set, got %s' % repr(value))


class LuciTest(ndb.Model):

  # Project to which this flake belongs to, for example: chromium, angle. This
  # property matches with LUCI's projects, which is defined in:
  # https://chrome-internal.googlesource.com/infradata/config/+/master/configs/
  # luci-config/projects.cfg
  luci_project = ndb.StringProperty(default='chromium')

  # normalized_step_name is the base test target name of a step where tests are
  # actually defined.
  #
  # Be more specific on base_test_target. For GTest-based tests that run the
  # binaries as it is, base_test_target equals the test target name.
  # For example, 'base_unittests (with patch) on Android' -> 'base_unittests'.
  #
  # For gtest targets that run the binaries with command line arguments to
  # enable specific features, base_test_target equals the name of the underlying
  # test target actually compiles the binary. For example,
  # 'viz_browser_tests (with patch) on Android' -> 'browser_tests'.
  #
  # For script Tests, base_test_target equals the test target name with one
  # exception: '.*_webkit_layout_tests' maps to 'webkit_layout_tests'.
  # For example,
  # 'site_per_process_webkit_layout_tests (with patch)' -> 'webkit_layout_tests'
  # and 'chromedriver_py_tests (with patch)' -> 'chromedriver_py_tests'.
  normalized_step_name = ndb.StringProperty(required=True)

  # normalized_test_name is test_name without 'PRE_' prefixes and parameters.
  # For example: 'A/ColorSpaceTest.PRE_PRE_testNullTransform/137 maps' ->
  # 'ColorSpaceTest.testNullTransform'.
  normalized_test_name = ndb.StringProperty(required=True)

  # Python set of tuples, each tuple corresponds to one test run.
  # Each tuple is a tuple of strings.
  # Each string contains the conditions for a disabled variant of the LuciTest.
  # ie {('os:Mac', msan: True'), ('os:Linux',)}
  disabled_variants = DisabledVariantsProperty()

  @property
  def disabled(self):
    return bool(self.disabled_variants)

  @classmethod
  def Create(cls,
             normalized_step_name,
             normalized_test_name,
             disabled_variants,
             luci_project='chromium'):
    """Creates a LuciTest entity."""
    test_id = cls._GetId(
        normalized_step_name=normalized_step_name,
        normalized_test_name=normalized_test_name,
        luci_project=luci_project)

    return cls(
        normalized_step_name=normalized_step_name,
        normalized_test_name=normalized_test_name,
        disabled_variants=disabled_variants,
        luci_project=luci_project,
        id=test_id)

  @classmethod
  def _GetId(cls,
             normalized_step_name,
             normalized_test_name,
             luci_project='chromium'):
    """Creates an ID for a LuciTest entity."""
    return '%s@%s@%s' % (normalized_step_name, normalized_test_name,
                         luci_project)

  @classmethod
  def CreateKey(cls,
                normalized_step_name,
                normalized_test_name,
                luci_project='chromium'):
    """Returns a key for a LuciTest entity."""
    return ndb.Key(
        cls, cls._GetId(normalized_step_name, normalized_test_name,
                        luci_project))

  @classmethod
  def Get(cls,
          normalized_step_name,
          normalized_test_name,
          luci_project='chromium'):
    """Retrieves a LuciTest entity based on given parameters"""
    return cls.CreateKey(normalized_step_name, normalized_test_name,
                         luci_project).get()
