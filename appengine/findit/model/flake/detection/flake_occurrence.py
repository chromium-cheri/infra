# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb

class FlakeOccurrence(ndb.Model):
  """Tracks a specific Flake Occurrence on a particular configuration."""

  # Used to identify the configuration.
  master_name = ndb.StringProperty(indexed=True)

  # Used to identify the configuration.
  builder_name = ndb.StringProperty(indexed=True)

  # Used to identify the specific build.
  build_number = ndb.IntegerProperty(indexed=True)

  # Used to identify the specific build.
  build_id = ndb.IntegerProperty(indexed=True)

  # The time the flake occurrence was reported.
  time_reported = ndb.DateTimeProperty(indexed=True)
