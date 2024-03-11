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


class RedirectCustomLabelsToCustomFields(ndb.Model):
  """Represents a project custom label to custom field redirect information."""
  projectName = ndb.StringProperty()
  monorailPrefix = ndb.StringProperty()
  customFieldId = ndb.StringProperty()
  expectedValueType = ndb.StringProperty()
  processRedirectValue = ndb.StringProperty()

  @classmethod
  def GetAll(cls):
    custom_fields_map = {}
    results = RedirectCustomLabelsToCustomFields.query().fetch()
    for result in results:
      custom_fields_map.update(
          {
              result.key.id():
                  {
                      'monorail_prefix': result.monorailPrefix,
                      'custom_field_id': result.customFieldId,
                      'expected_value_type': result.expectedValueType,
                      'process_redirect_value': result.processRedirectValue
                  }
          })
    return custom_fields_map
