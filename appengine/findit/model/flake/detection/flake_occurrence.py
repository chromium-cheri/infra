# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb

from model.flake.detection.flake import Flake

class CqFalseRejectionFlakeOccurrence(ndb.Model):
  """Tracks a flake occurrence that caused CQ false rejections."""

  # Used to identify the flaky build.
  build_id = ndb.IntegerProperty(indexed=True, required=True)

  # Used to identify the build configuration.
  master_name = ndb.StringProperty(indexed=True, required=True)
  builder_name = ndb.StringProperty(indexed=True, required=True)

  view_url = ndb.StringProperty(required=True)
  reference_succeeded_build_view_url = ndb.StringProperty(required=True)

  # The time the flake occurence happened (test start time).
  time_happened = ndb.DateTimeProperty(indexed=True, required=True)

  # The time the flake occurrence was detected, used to track the delay of flake
  # detection for this occurrence.
  time_detected = ndb.DateTimeProperty(indexed=True, required=True,
                                       auto_now_add=True)

  @staticmethod
  def Get(project, step_name, test_name, build_id):
    """Gets the flake occurence if it exists."""
    flake_key = ndb.Key(Flake, Flake.GetId(project, step_name, test_name))
    if not flake_key.get():
      return None

    flake_occurrences = CqFalseRejectionFlakeOccurrence.query(
        CqFalseRejectionFlakeOccurrence.build_id == build_id, ancestor=flake_key).fetch()
    return flake_occurrences[0] if flake_occurrences else None

  @staticmethod
  def Create(project, step_name, test_name, build_id, master_name, builder_name,
             view_url, reference_succeeded_build_view_url, time_happened):
    """Creates a cq false rejection flake occurrence.
    
    This method assumes that the parent Flake entity exists.
    """
    flake_key = ndb.Key(Flake, Flake.GetId(project, step_name, test_name))
    assert flake_key.get()

    return CqFalseRejectionFlakeOccurrence(
        build_id=build_id,
        master_name=master_name,
        builder_name=builder_name,
        view_url=view_url,
        reference_succeeded_build_view_url=reference_succeeded_build_view_url,
        time_happened=time_happened,
        parent=flake_key)