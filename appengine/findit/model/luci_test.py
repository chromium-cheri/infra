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
  luci_project = ndb.StringProperty(default='chromium')
  normalized_step_name = ndb.StringProperty(required=True)
  normalized_test_name = ndb.StringProperty(required=True)
  # Python set of tuples, each tuple corresponds to one test run.
  # Each tuple is a tuple of strings.
  # Each string contains the conditions for a disabled variant of the LuciTest.
  # ie) set(['os:Mac', msan: True'], ['os:Mac-10.13'])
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
  def _CreateKey(cls,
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
    return cls._CreateKey(normalized_step_name, normalized_test_name,
                          luci_project).get()
