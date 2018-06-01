# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb

from model.flake.detection.flake import Flake


class BuildConfiguration(ndb.Model):
  """TODO"""

  # Used to identify a build configuration.
  bucket = ndb.StringProperty(required=True)
  builder = ndb.StringProperty(required=True)

  # Required by Flake Analyzer to trigger flake analysis. These should be
  # removed once Flake Analyzer doesn't depend on them anymore.
  legacy_master_name = ndb.StringProperty(indexed=False, required=True)
  legacy_builder_name = ndb.StringProperty(indexed=False, required=True)


class CqFalseRejectionFlakeOccurrence(ndb.Model):
  """Tracks a flake occurrence that caused CQ false rejections.

  For how this type of flake occurence is detected, please refer to:
  services/flake_detection/flaky_tests.cq_false_rejection.sql
  """

  # Used to identify the flaky build.
  build_id = ndb.IntegerProperty(indexed=False, required=True)

  # used to identify the build configuration.
  build_configuration = ndb.StructuredProperty(
      BuildConfiguration, required=True)

  # Id of a build that succeeded and is equivalent to this flaky build.
  equivalent_succeeded_build_id = ndb.IntegerProperty(
      indexed=False, required=True)

  # The time the flake occurence happened (test start time).
  time_happened = ndb.DateTimeProperty(required=True)

  # The time the flake occurrence was detected, used to track the delay of flake
  # detection for this occurrence.
  time_detected = ndb.DateTimeProperty(required=True, auto_now_add=True)

  @classmethod
  def Create(cls, build_id, bucket, builder, master_name, builder_name,
             equivalent_succeeded_build_id, time_happened, parent_flake_key):
    """Creates a cq false rejection flake occurrence.

    NOTE: This method assumes that the parent Flake entity exists.
    """
    build_configuration = BuildConfiguration(
        bucket=bucket,
        builder=builder,
        legacy_master_name=master_name,
        legacy_builder_name=builder_name)

    return cls(
        build_id=build_id,
        build_configuration=build_configuration,
        equivalent_succeeded_build_id=equivalent_succeeded_build_id,
        time_happened=time_happened,
        parent=parent_flake_key)
