
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb


class RedirectProjectTemplate(ndb.Model):
  """Represents a template redirect information."""
  ProjectName = ndb.StringProperty()
  MonorailTemplateName = ndb.StringProperty()
  RedirectComponentID = ndb.StringProperty()
  RedirectTemplateID = ndb.StringProperty()

  @classmethod
  def Get(cls, project, template_name):
    key = project + ':' + template_name
    redirect_template_entity = ndb.Key('RedirectProjectTemplate', key).get()
    if not redirect_template_entity:
      return None, None
    return redirect_template_entity.RedirectComponentID, redirect_template_entity.RedirectTemplateID
