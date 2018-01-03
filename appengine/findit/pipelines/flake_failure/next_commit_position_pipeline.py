# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb

from dto.next_commit_position_output import NextCommitPositionOutput
from gae_libs.pipelines import SynchronousPipeline
from libs.structured_object import StructuredObject
from services.flake_failure import flake_analysis
from services.flake_failure import lookback_algorithm
from services.flake_failure import next_commit_position
from waterfall import build_util


class NextCommitPositionParameters(StructuredObject):
  analysis_urlsafe_key = basestring
  lower_bound_commit_position = int
  upper_bound_commit_position = int


class NextCommitPositionPipeline(SynchronousPipeline):

  input_type = NextCommitPositionParameters
  output_type = NextCommitPositionOutput

  # Arguments number differs from overridden method - pylint: disable=W0221
  # Unused argument - pylint: disable=W0613
  def RunImpl(self, parameters):
    """Pipeline for determining the next commit position to analyze."""

    analysis = ndb.Key(urlsafe=parameters.analysis_urlsafe_key).get()
    assert analysis

    master_name = analysis.master_name
    builder_name = analysis.builder_name
    lower_bound = parameters.lower_bound_commit_position
    upper_bound = parameters.upper_bound_commit_position

    data_points = flake_analysis.FilterDataPointsWithinCommitPositionRange(
        analysis.data_points, lower_bound, upper_bound)

    calculated_next_commit_position, culprit_commit_position = (
        lookback_algorithm.GetNextCommitPosition(
            data_points, analysis.algorithm_parameters))

    if calculated_next_commit_position is None:
      # The analysis is finished according to the lookback algorithm.
      return self.CreateInputObjectInstance(
          NextCommitPositionOutput,
          next_commit_position=calculated_next_commit_position,
          culprit_commit_position=culprit_commit_position)

    cutoff_commit_position = next_commit_position.GetEarliestCommitPosition(
        lower_bound, upper_bound)

    if calculated_next_commit_position < cutoff_commit_position:
      # Long-standing flake. Do not continue the analysis.
      return self.CreateInputObjectInstance(
          NextCommitPositionOutput,
          next_commit_position=None,
          culprit_commit_position=None)

    # Round off the next calculated commit position to the nearest builds on
    # both sides.
    lower_bound_build, upper_bound_build = build_util.GetBoundingBuilds(
        master_name, builder_name, None, None, calculated_next_commit_position)

    # If the returned bounding builds' commit positions have both been analyzed,
    # then a single build-cycle regression range has been identified. Trigger
    # Heuristic analysis if it has not already been done.
    if next_commit_position.ShouldRunHeuristicAnalysis(
        analysis,
        lower_bound_build.commit_position,
        upper_bound_build.commit_position):  # pragma: no cover.
      # TODO(crbug.com/798228): Run heuristic analysis and consider results
      # first before falling back to the lookback algorithm's suggestions.
      pass

    # Pick the commit position of the returned neighboring builds that has not
    # yet been analyzed if possible, or the commit position itself when not.
    actual_next_commit_position = (
        next_commit_position.GetNextCommitPositionFromBoundingBuilds(
            analysis, lower_bound_build, upper_bound_build,
            calculated_next_commit_position))

    return self.CreateInputObjectInstance(
        NextCommitPositionOutput,
        next_commit_position=actual_next_commit_position,
        culprit_commit_position=culprit_commit_position)

