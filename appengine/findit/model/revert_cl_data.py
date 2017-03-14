# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb


class RevertCLData(ndb.Model):
  """Represents a reverting CL's metadata."""

  # Time when the revert CL is created.
  created_time = ndb.DateTimeProperty(indexed=False)

  # Time when Findit takes action on the revert.
  # Either Findit creates this revert CL, which created_time would be the same
  # or Findit post message to existing revert CL, created_time would be None.
  findit_time = ndb.DateTimeProperty(indexed=True)

  # Time when the revert CL is committed.
  committed_time = ndb.DateTimeProperty(indexed=False)

  # Information of the culprit that this CL is reverting.
  culprit_key = ndb.KeyProperty(indexed=False)

  # Author of this revert CL, can be used to identify revert CLs by Findit or
  # sheriffs.
  author = ndb.StringProperty(indexed=True)

  @ndb.ComputedProperty
  def revert_cl_url(self):
    return self.key.pairs()[0][1]

  @staticmethod
  def _CreateKey(revert_cl_url):  # pragma: no cover
    return ndb.Key('RevertCLData', revert_cl_url)

  @staticmethod
  def Create(revert_cl_url):  # pragma: no cover
    return RevertCLData(key=RevertCLData._CreateKey(revert_cl_url))

  @staticmethod
  def Get(revert_cl_url):  # pragma: no cover
    return RevertCLData._CreateKey(revert_cl_url).get()
