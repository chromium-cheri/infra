import logging
import os
import sys

_REMOTE_API_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)

sys.path.insert(1, _REMOTE_API_DIR)
from local_libs import remote_api
remote_api.EnableFinditRemoteApi()

from google.appengine.ext import ndb
from services import step_util


class DisabledTest(ndb.Model):
  luci_project = ndb.StringProperty()
  normalized_step_name = ndb.StringProperty()
  normalized_test_name = ndb.StringProperty()
  tags = ndb.StringProperty(repeated=True)
  disabled_variants = ndb.PickleProperty()  # python set

  @property
  def disabled(self):
    return bool(self.disabled_variants)

  @classmethod
  def Create(cls, luci_project, normalized_step_name, normalized_test_name,
             tags, disabled_variants):
    """Creates a DisabledTest entity for a disabled test."""

    test_id = cls.GetId(
        luci_project=luci_project,
        normalized_step_name=normalized_step_name,
        normalized_test_name=normalized_test_name)

    return cls(
        luci_project=luci_project,
        normalized_step_name=normalized_step_name,
        normalized_test_name=normalized_test_name,
        tags=tags,
        disabled_variants=disabled_variants,
        id=test_id)

  @classmethod
  def GetId(cls, luci_project, normalized_step_name, normalized_test_name):
    """Creates an ID for a DisabledTest entity."""
    return '%s@%s@%s' % (luci_project, normalized_step_name,
                         normalized_test_name)

  @classmethod
  def _CreateKey(cls, luci_project, normalized_step_name, normalized_test_name):
    """Returns a key for a DisabledTest entity."""
    return ndb.Key(
        cls, cls.GetId(luci_project, normalized_step_name,
                       normalized_test_name))

  @classmethod
  def Get(cls, luci_project, normalized_step_name, normalized_test_name):
    """Retrieves a DisabledTest based on given parameters"""
    return cls._CreateKey(luci_project, normalized_step_name,
                          normalized_test_name).get()
