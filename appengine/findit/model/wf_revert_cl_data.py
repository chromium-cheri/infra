# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb


class WfRevertCLData(ndb.Model):
  """Represents a reverting CL's metadata."""

  # Time when the revert CL is created.
  created_time = ndb.DateTimeProperty(indexed=True)

  # Time when the CL is committed.
  committed_time = ndb.DateTimeProperty(indexed=False)

  # Information of the culprit that this CL is reverting.
  culprit_repo = ndb.StringProperty(indexed=False)
  culprit_revision = ndb.StringProperty(indexed=False)

  # Author of this CL, can be used to identify revert CLs by Findit.
  author = ndb.StringProperty(indexed=True)

  @ndb.ComputedProperty
  def revert_cl_url(self):
    return self.key.pairs()[0][1]

  @staticmethod
  def _CreateKey(url):  # pragma: no cover
    return ndb.Key('WfRevertCLData', url)

  @staticmethod
  def Create(url):  # pragma: no cover
    return WfRevertCLData(key=WfRevertCLData._CreateKey(url))

  @staticmethod
  def Get(url):  # pragma: no cover
    return WfRevertCLData._CreateKey(url).get()
