# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb


class Tests(ndb.Model):
  luci_project = ndb.StringProperty(required=True)
  normalized_step_name = ndb.StringProperty(required=True)
  normalized_test_name = ndb.StringProperty(required=True)
  # Python set of lists, each list corresponds to one test run.
  # Each list is a list of strings.
  # Each string contains a condition for which that test was disabled
  # ie) set(['os:Mac', msan: True'], ['os:Mac-10.13'])
  disabled_variants = ndb.PickleProperty()

  @property
  def disabled(self):
    return bool(self.disabled_variants)

  @classmethod
  def Create(cls, luci_project, normalized_step_name, normalized_test_name,
             disabled_variants):
    """Creates a Tests entity."""
    test_id = cls._GetId(
        luci_project=luci_project,
        normalized_step_name=normalized_step_name,
        normalized_test_name=normalized_test_name)

    return cls(
        luci_project=luci_project,
        normalized_step_name=normalized_step_name,
        normalized_test_name=normalized_test_name,
        disabled_variants=disabled_variants,
        id=test_id)

  @classmethod
  def _GetId(cls, luci_project, normalized_step_name, normalized_test_name):
    """Creates an ID for a Tests entity."""
    return '%s@%s@%s' % (luci_project, normalized_step_name,
                         normalized_test_name)

  @classmethod
  def _CreateKey(cls, luci_project, normalized_step_name, normalized_test_name):
    """Returns a key for a Tests entity."""
    return ndb.Key(
        cls, cls._GetId(luci_project, normalized_step_name,
                        normalized_test_name))

  @classmethod
  def Get(cls, luci_project, normalized_step_name, normalized_test_name):
    """Retrieves a Tests entity based on given parameters"""
    return cls._CreateKey(luci_project, normalized_step_name,
                          normalized_test_name).get()
