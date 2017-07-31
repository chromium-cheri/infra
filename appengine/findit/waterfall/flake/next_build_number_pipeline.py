# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import logging

from google.appengine.ext import ndb

from gae_libs.pipeline_wrapper import BasePipeline

from waterfall import waterfall_config
from waterfall.flake import flake_analysis_util
from waterfall.flake import lookback_algorithm


class NextBuildNumberPipeline(BasePipeline):

  # Arguments number differs from overridden method - pylint: disable=W0221
  # Unused argument - pylint: disable=W0613
  def run(self,
          analysis_urlsafe_key,
          current_build_number,
          lower_bound_build_number,
          upper_bound_build_number,
          user_specified_iterations,
          step_metadata=None,
          use_nearby_neighbor=False,
          manually_triggered=False,
          force=False):
    """Pipeline for determining the build number to analyze.

    Args:
      analysis_urlsafe_key (str): The url-safe key to the MasterFlakeAnalysis
          being analyzed.
      current_build_number (int): The build number that has just been analyzed.
      lower_bound_build_number (int): The earliest build number to check, or
          None if not specified.
      upper_bound_build_number (int): The latest build number to check, or None
          if not specified.
      user_specified_iterations (int): The number of iterations to rerun as
          specified by the user. If None is passed, Findit will determine the
          number of iterations to rerun.
      step_metadata (dict): Step metadata for the test.
      use_nearby_neighbor (bool): Whether or not use existing swarming reruns
          for builds near the requested build number to analyze.
      manually_triggered (bool): Whether or not this analysis was triggered by
          a human user.
    """
    analysis = ndb.Key(urlsafe=analysis_urlsafe_key).get()
    assert analysis
    master_name = analysis.master_name
    builder_name = analysis.builder_name
    triggering_build_number = analysis.build_number
    step_name = analysis.step_name
    test_name = analysis.test_name

    logging.info('%s/%s/%s/%s/%s completed analysis on build number %s for ',
                 master_name, builder_name, triggering_build_number, step_name,
                 test_name, current_build_number)

    analysis.Update(
        algorithm_parameters=waterfall_config.GetCheckFlakeSettings())
    algorithm_settings = analysis.algorithm_parameters.get('swarming_rerun')

    # Figure out what build_number to trigger a swarming rerun on next, if any.
    data_points_within_range = analysis.GetDataPointsWithinBuildNumberRange(
        lower_bound_build_number, upper_bound_build_number)
    logging.info(('%s/%s/%s/%s/%s Determining next data point to analyze based '
                  'on %s '), master_name, builder_name, triggering_build_number,
                 step_name, test_name, data_points_within_range)
    data_points = flake_analysis_util.NormalizeDataPoints(
        data_points_within_range)
    next_build_number, suspected_build, updated_iterations_to_rerun = (
        lookback_algorithm.GetNextRunPointNumber(data_points,
                                                 algorithm_settings))
    logging.info(('%s/%s/%s/%s/%s next_build_number: %s, suspected_build: %s '
                  'updated_iterations_to_rerun: %s'), master_name, builder_name,
                 triggering_build_number, step_name, test_name,
                 next_build_number, suspected_build,
                 updated_iterations_to_rerun)

    if updated_iterations_to_rerun and user_specified_iterations is None:
      # The lookback algorithm determined the build needs to be rerun with more
      # iterations.
      flake_analysis_util.UpdateIterationsToRerun(analysis,
                                                  updated_iterations_to_rerun)
      analysis.RemoveDataPointWithBuildNumber(next_build_number)
      analysis.put()

    logging.info(('%s/%s/%s/%s/%s Starting RecursiveFlakePipeline on the '
                  'next build number: %s'), master_name, builder_name,
                 triggering_build_number, step_name, test_name,
                 next_build_number)
    return next_build_number
