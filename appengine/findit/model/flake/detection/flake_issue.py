# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb


class FlakeIssue(ndb.Model):
  """TODO."""

  # TODO: Write comments for the properties.
  # TODO: Write tests for this model.
  issue_id = ndb.IntegerProperty(required=True)
  last_updated_time = ndb.DateTimeProperty(required=True, auto_now_add=True)