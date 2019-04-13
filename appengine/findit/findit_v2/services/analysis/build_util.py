# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from common.waterfall import buildbucket_client
from findit_v2.model.luci_build import LuciFailedBuild
from services import git

_MAX_BUILDS_TO_CHECK = 20


def SaveFailedBuild(context, build, build_failure_type):
  """Saves the failed build.

  Args:
    context (findit_v2.services.context.Context): Scope of the analysis.
    build (buildbucket build.proto): ALL info about the build.
    build_failure_type (str): Type of failures in build.
  """
  repo_url = git.GetRepoUrlFromContext(context)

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
      commit_position=git.GetCommitPositionFromRevision(
          context.gitiles_id, repo_url=repo_url),
      status=build.status,
      create_time=build.create_time.ToDatetime(),
      start_time=build.start_time.ToDatetime(),
      end_time=build.end_time.ToDatetime(),
      build_failure_type=build_failure_type)
  build_entity.put()
  return build_entity


def GetPreviousBuilds(build, page_size=_MAX_BUILDS_TO_CHECK):
  """Gets previous failed builds on the same builder.

  Args:
    build (buildbucket build.proto): ALL info about the build.
    page_size (int): Number of builds returned in one request.
  """
  res = buildbucket_client.SearchV2BuildsOnBuilder(
      build.builder,
      create_time_range=(None, build.create_time),
      page_size=page_size)

  return res.builds
