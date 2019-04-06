# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Base models for an analysis. """

from google.appengine.ext import ndb

from findit_v2.model.gitiles_commit import GitlesCommit
from libs import analysis_status


class BaseLuciAnalysis(ndb.Model):
  """A base class for a luci build."""

  # Information about the build the analysis uses to analyze.
  # High level information to scale a build.
  # ID of the LUCI project to which this build belongs.
  # E.g. 'chromium', 'chromeos'.
  luci_project = ndb.StringProperty(required=True)
  # Indexed string "<luci_project>/<bucket_name>".
  # Example: "chromium/ci".
  # Includes luci_project since buckets are bounded within project, and it
  # should always be searching for <luci_project>/<bucket_name> instead of
  # only bucket_name.
  bucket_id = ndb.StringProperty(required=True)
  # Indexed string "<luci_project>/<bucket_name>/builder_name".
  # Example: "chromium/ci/Linux Tests".
  builder_id = ndb.StringProperty(required=True)
  # The ID of the buildbucket build.
  build_id = ndb.IntegerProperty(required=True)

  # Id of the builder to run the rerun builds.
  rerun_builder_id = ndb.StringProperty(required=True, indexed=False)

  # Regression range for the analysis to analyze.
  last_pass_commit = ndb.StructuredProperty(GitlesCommit, indexed=False)
  first_failed_commit = ndb.StructuredProperty(GitlesCommit, indexed=False)

  # Time when the analysis is created.
  create_time = ndb.DateTimeProperty(indexed=False, auto_now_add=True)
  # Time when the analysis starts to run.
  start_time = ndb.DateTimeProperty(indexed=False)
  # Time when the analysis runs to the end.
  end_time = ndb.DateTimeProperty(indexed=False)

  # Status of the analysis, see libs.analysis_status.
  status = ndb.IntegerProperty(default=analysis_status.PENDING, indexed=False)
  # Error code and message, if any.
  error = ndb.JsonProperty(indexed=False)

  @classmethod
  def Create(cls, luci_project, luci_bucket, luci_builder, build_id,
             gitiles_host, gitiles_project, gitiles_ref, last_pass_id,
             last_pass_cp, first_failed_id, first_failed_cp, rerun_builder):
    last_pass_commit = GitlesCommit(
        gitiles_host=gitiles_host,
        gitiles_project=gitiles_project,
        gitiles_ref=gitiles_ref,
        gitiles_id=last_pass_id,
        commit_position=last_pass_cp)

    first_failed_commit = GitlesCommit(
        gitiles_host=gitiles_host,
        gitiles_project=gitiles_project,
        gitiles_ref=gitiles_ref,
        gitiles_id=first_failed_id,
        commit_position=first_failed_cp)

    return cls(
        luci_project=luci_project,
        bucket_id='{}/{}'.format(luci_project, luci_bucket),
        builder_id='{}/{}/{}'.format(luci_project, luci_bucket, luci_builder),
        build_id=build_id,
        last_pass_commit=last_pass_commit,
        first_failed_commit=first_failed_commit,
        rerun_builder_id='{}/{}/{}'.format(luci_project, luci_bucket,
                                           rerun_builder),
        id=build_id)
