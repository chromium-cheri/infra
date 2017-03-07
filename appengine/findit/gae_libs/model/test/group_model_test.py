# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.api import datastore_errors
from google.appengine.ext import ndb

from testing_utils import testing

from gae_libs.model.group_model import GroupModel

class _Root(ndb.Model):
  group_value = ndb.IntegerProperty(indexed=False)


class _Entity(GroupModel):  # pylint: disable=W0223

  @classmethod
  def _RootBaseModel(cls):
    return _Root


class GroupModelTest(testing.AppengineTestCase):
  """Tests class ``GroupModel``."""

  def testGetRootModel(self):
    """Tests classmethod ``_GetRootModel``."""
    root_model_class = _Entity._GetRootModel()
    self.assertEqual('_EntityRoot', root_model_class._get_kind())
    self.assertTrue(issubclass(root_model_class, _Root))
    self.assertEqual(3, root_model_class(group_value=3).group_value)

  def testGetRootKey(self):
    """Tests classmethod ``_GetRootKey``."""
    root_key = _Entity._GetRootKey('root_id')
    self.assertEqual(root_key.id(), 'root_id')
