# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from gae_libs.pipeline_wrapper import BasePipeline
from pipelines.compile_failure import (
    revert_and_notify_compile_culprit_pipeline as revert_pipeline)
from services import git
from services.compile_failure import compile_try_job
from services.parameters import BuildKey
from services.parameters import CulpritActionParameters


class IdentifyCompileTryJobCulpritPipeline(BasePipeline):
  """A pipeline to identify culprit CL info based on try job compile results."""

  # Arguments number differs from overridden method - pylint: disable=W0221
  def run(self, master_name, builder_name, build_number, try_job_id, result):
    """Identifies the information for failed revisions.

    Please refer to try_job_result_format.md for format check.
    """
    culprits, heuristic_cls = compile_try_job.IdentifyCompileTryJobCulprit(
        master_name, builder_name, build_number, try_job_id, result)

    if not culprits:
      return

    yield revert_pipeline.RevertAndNotifyCompileCulpritPipeline(
        CulpritActionParameters(
            build_key=BuildKey(
                master_name=master_name,
                builder_name=builder_name,
                build_number=build_number),
            culprits=git.GetCLKeysFromCLInfo(culprits),
            heuristic_cls=heuristic_cls))
