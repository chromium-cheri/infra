# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb

from model.flake.detection.flake import Flake


class FlakeOccurrence(ndb.Model):
  """Tracks a specific Flake Occurrence on a particular build configuration."""

  # Used to identify the specific build.
  build_id = ndb.IntegerProperty(indexed=True, required=True)

  # Used to identify the build configuration.
  master_name = ndb.StringProperty(indexed=True, required=True)

  # Used to identify the build configuration.
  builder_name = ndb.StringProperty(indexed=True, required=True)

  # Used to identify a specific build and recover the link to it.
  build_number = ndb.IntegerProperty(indexed=True, required=True)

  # The time the flake occurence happened.
  time_happened = ndb.DateTimeProperty(indexed=True, required=True)

  # The time the flake occurrence was detected.
  time_detected = ndb.DateTimeProperty(indexed=True, required=True,
                                       auto_now_add=True)

  # TODO(crbug.com/845984): Fetch and store the corresponding successful build.
  # This information is important because it explains to the users how this
  # particular build/test run is deemed as a flake.

  @staticmethod
  def Get(step_name, test_name, build_id):
    """Get a flake occurence if it exists."""
    flake_key = ndb.Key(Flake, Flake.GetId(step_name, test_name))
    assert flake_key.get()

    flake_occurrences = FlakeOccurrence.query(
        FlakeOccurrence.build_id == build_id, ancestor=flake_key).fetch()
    return flake_occurrences[0] if flake_occurrences else None

  @staticmethod
  def Create(step_name, test_name, build_id, master_name, builder_name,
             build_number, time_happened):
    """Create a flake for step/test and any other kwargs."""
    flake_key = ndb.Key(Flake, Flake.GetId(step_name, test_name))
    assert flake_key.get()

    return FlakeOccurrence(
        build_id=build_id,
        master_name=master_name,
        builder_name=builder_name,
        build_number=build_number,
        time_happened=time_happened,
        parent=flake_key)