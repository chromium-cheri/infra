# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb


class RedirectCustomeValue(ndb.Model):
  """Represents a project custome value redirect information."""
  ProjectName = ndb.StringProperty()
  MonorailType = ndb.StringProperty()
  MonorailValue = ndb.StringProperty()
  RedirectType = ndb.StringProperty()
  RedirectValue = ndb.StringProperty()

  @classmethod
  def Get(cls, project, type, value):
    # TODO(b/283983843): add function to handle mutil values.
    redirect_value_entity = cls.query(
        RedirectCustomeValue.ProjectName == project,
        RedirectCustomeValue.MonorailType == type,
        RedirectCustomeValue.MonorailValue == value).get()
    if not redirect_value_entity:
      return None, None
    return redirect_value_entity.RedirectType, redirect_value_entity.RedirectValue
