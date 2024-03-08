# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb


class RedirectCustomLabelsToHotlists(ndb.Model):
  """Represents a project custom label to hotlist redirect information."""
  ProjectName = ndb.StringProperty()
  MonorailLabel = ndb.StringProperty()
  HotlistId = ndb.StringProperty()

  @classmethod
  def Get(cls, project, label):
    key = project + ':' + label
    entity = ndb.Key('RedirectCustomLabelsToHotlists', key).get()
    if not entity:
      return None
    return entity.HotlistId