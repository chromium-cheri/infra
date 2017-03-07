# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Provides a model to support versioned entities in datastore.

Idea: use a root model entity to keep track of the most recent version of a
versioned entity, and make the versioned entities and the root model entity in
the same entity group so that they could be read and written in a transaction.
"""

from google.appengine.ext import ndb


class GroupModel(ndb.Model):
  """A model that supports versioning.

  Subclasses will automatically be versioned. To create the first instance of a
  versioned entity, use Create(key) with optional key to differentiate between
  multiple unique entities of the same subclass. Use GetVersion() to read and
  Save() to write.
  """
  @classmethod
  def _RootBaseModel(cls):
    raise NotImplementedError()

  @classmethod
  def _GetRootModel(cls):
    """Returns a root model that can be used for versioned entities."""
    root_model_name = '%sRoot' % cls.__name__

    class _RootModel(cls._RootBaseModel()):

      @classmethod
      def _get_kind(cls):
        return root_model_name

    return _RootModel

  @classmethod
  def Create(cls, root_id=None, key_id=None):
    """Creates an instance of cls that is to become the first version.

    The calling function of Create() should be responsible first for checking
    no previous version of the proposed entity already exists.

    Args:
      root_id: Any user-specified value that will serve as the id for the root
        entity's key.
      key_id: Any user-specified value that will serve as the id for the key of
        the current entity.

    Returns:
      An instance of cls meant to be the first version. Note for this instance
        to be committed to the datastore Save() would need to be called on the
        instance returned by this method.
    """
    raise NotImplementedError()

  @classmethod
  def _GetRootKey(cls, root_id=None):
    raise NotImplementedError()
