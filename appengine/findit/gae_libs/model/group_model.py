# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Provides a model to support grouped entities in datastore.

Idea: use a root model entity to keep track of shared value or common value of a
group of entities.
"""

from google.appengine.ext import ndb


class GroupModel(ndb.Model):
  """A model that supports grouping.

  Subclasses are aware of its root type and know how to get the key to their
  root.
  """
  @classmethod
  def _RootBaseModel(cls):
    """Returns the base model class that the root class will inherit from."""
    raise NotImplementedError()

  @classmethod
  def _GetRootModel(cls):
    """Returns a root model that can be used for grouped entities."""
    root_model_name = '%sRoot' % cls.__name__

    class _RootModel(cls._RootBaseModel()):

      @classmethod
      def _get_kind(cls):
        return root_model_name

    return _RootModel

  @classmethod
  def _GetRootKey(cls, key=None):
    """Returns the key of the root."""
    return ndb.Key(cls._GetRootModel(), key if key is not None else 1)
