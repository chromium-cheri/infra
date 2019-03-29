# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Base models for a luci build.

Data models are prefixed by 'Luci' to indicate that Findit is supporting Luci
builds. And also to differentiate from the data models in v1.
"""

from google.appengine.ext import ndb

from findit_v2.model.gitiles_commit import GitlesCommit


def GetBuilderConfig(builder_id):
  """Returns the builder config in a dict from a builder_id.

  Args:
    builder_id (str): Builder id in the format project/bucket/builder.

  Returns:
    {
      'project': project,
      'bucket': bucket,
      'builder': builder
    }
  """
  parts = builder_id.split('/')

  assert len(parts) == 3, 'builder_id {} in an invalid format.'.format(
      builder_id)

  return {
      'project': parts[0],
      'bucket': parts[1],
      'builder': parts[2],
  }


class LuciBuild(ndb.Model):
  """A base class for a luci build."""

  # The ID of the buildbucket build.
  build_id = ndb.IntegerProperty(required=True)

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

  # Additional information to identify a single build.
  # Integer number of the build.
  # Can identify a build using both builder_id and legacy_build_number.
  # Save legacy_build_number separately to use it traverse build history
  # more easily.
  legacy_build_number = ndb.IntegerProperty()

  # Gitles commit the build runs on.
  # Can identify a build using both builder_id and gitiles_commit in the future.
  gitiles_commit = ndb.StructuredProperty(GitlesCommit, required=True)

  # Time when the build is created.
  create_time = ndb.DateTimeProperty(indexed=False)
  # Time when the build starts to run.
  # Can be used for ordering analyses on UI or collecting metrics.
  start_time = ndb.DateTimeProperty()
  # Time when the build runs to the end.
  end_time = ndb.DateTimeProperty(indexed=False)

  # Status of the build, it can be
  # 'SCHEDULED', 'STARTED', 'SUCCESS', 'FAILURE', 'INFRA_FAILURE', 'CANCELED'.
  # Reference: https://chromium.googlesource.com/infra/infra/+/58bec2a8980a723c7f7a97056f731db346b88719/appengine/cr-buildbucket/model.py # pylint: disable=line-too-long
  status = ndb.StringProperty()

  @classmethod
  def Create(cls, luci_project, luci_bucket, luci_builder, build_id,
             legacy_build_number, gitiles_host, gitiles_project, gitiles_ref,
             gitiles_id, commit_position, create_time, start_time, end_time):
    gitiles_commit = GitlesCommit(
        gitiles_host=gitiles_host,
        gitiles_project=gitiles_project,
        gitiles_ref=gitiles_ref,
        gitiles_id=gitiles_id,
        commit_position=commit_position)

    return cls(
        luci_project=luci_project,
        bucket_id='{}/{}'.format(luci_project, luci_bucket),
        builder_id='{}/{}/{}'.format(luci_project, luci_bucket, luci_builder),
        build_id=build_id,
        legacy_build_number=legacy_build_number,
        gitiles_commit=gitiles_commit,
        create_time=create_time,
        start_time=start_time,
        end_time=end_time,
        id=build_id)


class LuciFailedBuild(LuciBuild):
  """Class for a failed ci build."""
  # Whether it is a compile failure, test failure, infra failure or others.
  # Refer to findit_v2/services/failure_type.py for all the failure types.
  build_failure_type = ndb.StringProperty()

  # Id of the builder to run the rerun builds.
  rerun_builder_id = ndb.StringProperty(required=True, indexed=False)

  # Arguments number differs from overridden method - pylint: disable=W0221
  @classmethod
  def Create(cls, luci_project, luci_bucket, luci_builder, build_id,
             legacy_build_number, gitiles_host, gitiles_project, gitiles_ref,
             gitiles_id, commit_position, create_time, start_time, end_time,
             build_failure_type, rerun_builder):
    instance = super(LuciFailedBuild, cls).Create(
        luci_project, luci_bucket, luci_builder, build_id, legacy_build_number,
        gitiles_host, gitiles_project, gitiles_ref, gitiles_id, commit_position,
        create_time, start_time, end_time)

    instance.build_failure_type = build_failure_type
    instance.rerun_builder_id = '{}/{}/{}'.format(luci_project, luci_bucket,
                                                  rerun_builder)
    return instance
