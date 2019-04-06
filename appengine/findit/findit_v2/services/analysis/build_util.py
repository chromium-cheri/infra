# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from findit_v2.model.luci_build import LuciFailedBuild
from services.git import GetCommitPositionFromRevision


def SaveFailedBuild(context, build, build_failure_type):
  """Saves the failed build.

  Args:
    context (findit_v2.services.context.Context): Scope of the analysis.
    build (buildbucket build.proto): ALL info about the build.
    build_failure_type (str): Type of failures in build.
  """
  build_entity = LuciFailedBuild.Create(
    luci_project=build.builder.project,
    luci_bucket=build.builder.bucket,
    luci_builder=build.builder.builder,
    build_id=build.id,
    legacy_build_number=build.number,
    gitiles_host=context.gitiles_host,
    gitiles_project=context.gitiles_project,
    gitiles_ref=context.gitiles_ref,
    gitiles_id=context.gitiles_id,
    commit_position=GetCommitPositionFromRevision(context.gitiles_id),
    status=build.status,
    create_time=build.create_time,
    start_time=build.start_time,
    end_time=build.end_time,
    build_failure_type=build_failure_type)
  build_entity.put()
  return build_entity


def GetPreviousFailedBuildEntity(build_id):
  """Gets the previous build if it's saved in datastore and has the same failure
    type.

  Args:
    build_id(int): Id of the current build.
    failure_type (StepTypeEnum): failure type of current build.
  Returns:
    (LuciFailedBuild): previous build entity if found in data store.
  """
  build_entity = LuciFailedBuild.get_by_id(build_id)
  assert build_entity, 'No entity for build {}'.format(build_id)

  bucket_id = build_entity.bucket_id
  current_build_number = build_entity.legacy_build_number
  previous_build_number = current_build_number - 1

  previous_build_entities = LuciFailedBuild.query(
    LuciFailedBuild.bucket_id == bucket_id,
    LuciFailedBuild.legacy_build_number == previous_build_number).fetch()

  return previous_build_entities[0] if previous_build_entities else None


def G