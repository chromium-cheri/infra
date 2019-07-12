# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb


class DisabledTestVariantsProperty(ndb.JsonProperty):
  """App Engine NDB datastore Property for disabled_test_variants.
  
    Utility property that allows easy storage and retrieval of
    LuciTest.disabled_test_variants
  """

  def _validate(self, disabled_test_variants):
    """Validates a value as a valid implementation of disabled_test_variants.

    Args:
      value: A value to be set on the property.
            Should be a either a list containing string tuples
            or a set containing string tuples.

    Raises:
      TypeError if disabled_test_variants is not a set containing string tuples
            or a list containing tuples of strings.
    """
    if not isinstance(disabled_test_variants, (list, set)):
      raise TypeError(
          'expected a list or set, got %s' % repr(disabled_test_variants))

    for test_variant in disabled_test_variants:
      if not isinstance(test_variant, tuple):
        raise TypeError('expected a tuple, got %s' % repr(test_variant))

      if not test_variant:
        raise TypeError('tuple cannot be empty')

      for configuration in test_variant:
        if not isinstance(configuration, str):
          raise TypeError('expected a string, got %s' % repr(configuration))

  def _to_base_type(self, disabled_test_variants):
    """Stores disabled_test_variants as a list containing string tuples."""
    return list(disabled_test_variants)

  def _from_base_type(self, disabled_test_variants):
    """Reads disabled_test_variants as a set containing string tuples."""
    return set(disabled_test_variants)


class LuciTest(ndb.Model):
  """Stores static test information including disabled test variants.

  Storage of the model is keyed through LuciTest._GetId with luci_project,
  normalized_step_name, and normalized_test_name.

  """

  # Python set of tuples, each tuple corresponds to a disabled test variant
  # Each tuple is a tuple of strings.
  # The tuple of strings contains the collection of key-value pairs which
  # define the test variant.
  # ie set([('os:Mac', 'msan:True'), ('os:Linux', 'msan:False')])
  disabled_test_variants = DisabledTestVariantsProperty()

  # Timestamp of the most recent update.
  last_updated_time = ndb.DateTimeProperty(indexed=True)

  @property
  def disabled(self):
    return bool(self.disabled_test_variants)

  @classmethod
  def Create(cls, luci_project, normalized_step_name, normalized_test_name,
             disabled_test_variants, last_updated_time):
    """Creates a LuciTest entity."""
    test_id = cls._GetId(
        luci_project=luci_project,
        normalized_step_name=normalized_step_name,
        normalized_test_name=normalized_test_name)

    return cls(
        disabled_test_variants=disabled_test_variants,
        last_updated_time=last_updated_time,
        id=test_id)

  @staticmethod
  def _GetId(luci_project, normalized_step_name, normalized_test_name):
    """Creates an ID for a LuciTest entity.

    Args:
      luci_project: Project to which this test belongs to,
          for example: chromium, angle. This
          property matches with LUCI's projects, which is defined in:
          https://chrome-internal.googlesource.com/infradata/config/+/master/configs/luci-config/projects.cfg

      normalized_step_name: The base test target name of a step where tests are
          actually defined.
          
          Be more specific on base_test_target. For GTest-based tests
          that run the binaries as it is, base_test_target equals the
          test target name.
          
          For example, 'base_unittests (with patch) on Android' ->
          'base_unittests'.

          For gtest targets that run the binaries with command line
          arguments to enable specific features, base_test_target
          equals the name of the underlying test target actually
          compiles the binary. For example,
          'viz_browser_tests (with patch) on Android' -> 'browser_tests'.

          For script Tests, base_test_target equals the test target name with
          one exception: '.*_webkit_layout_tests' maps to
          'webkit_layout_tests'. For example,
          'site_per_process_webkit_layout_tests (with patch)' ->
          'webkit_layout_tests' and 'chromedriver_py_tests (with patch)' ->
          'chromedriver_py_tests'.

      normalized_test_name: The test_name without 'PRE_' prefixes and
          parameters. For example:
          'A/ColorSpaceTest.PRE_PRE_testNullTransform/137 maps' ->
          'ColorSpaceTest.testNullTransform'.

    Returns:
      Entity ID made up of string concatenation of parameters.
    """
    return '%s@%s@%s' % (luci_project, normalized_step_name,
                         normalized_test_name)

  @classmethod
  def CreateKey(cls, luci_project, normalized_step_name, normalized_test_name):
    """Returns a key for a LuciTest entity."""
    return ndb.Key(
        cls, cls._GetId(luci_project, normalized_step_name,
                        normalized_test_name))
