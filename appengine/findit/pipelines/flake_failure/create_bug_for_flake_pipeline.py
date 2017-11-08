# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import base64
import logging
import datetime

from google.appengine.ext import ndb
from gae_libs import pipelines
from gae_libs.pipelines import pipeline

from common.findit_http_client import FinditHttpClient
from libs import time_util
from libs.structured_object import StructuredObject
from model.flake.master_flake_analysis import MasterFlakeAnalysis
from model.flake.flake_analysis_request import FlakeAnalysisRequest
from model.flake.flake_culprit import FlakeCulprit
from services.flake_failure import issue_tracking_service
from waterfall import build_util
from waterfall import swarming_util
from waterfall.flake import flake_constants
from waterfall.flake import triggering_sources
from waterfall.flake.analyze_flake_for_build_number_pipeline import (
    AnalyzeFlakeForBuildNumberPipeline)

SUBJECT_TEMPLATE = '%s is Flaky'
BODY_TEMPLATE = ('Findit has detected a flake at test %s.'
                 'Track this analysis here: %s\n\n'
                 'Culprit: %s\n'
                 'Regression range: %s\n\n'
                 'If this result was incorrect, apply the label '
                 'Findit-Incorrect-Result and close the bug.\n\n')


class CreateBugForFlakePipelineInputObject(StructuredObject):
  analysis_urlsafe_key = unicode
  test_location = dict


class CreateBugForFlakePipeline(pipelines.GeneratorPipeline):

  input_type = CreateBugForFlakePipelineInputObject

  def RunImpl(self, input_object):
    """Creates a bug for a flake analysis.

    Creates a bug if certain conditions are satisfied. These conditions are
    logically unordered, and the ordering you see in the pipeline is to
    favor local operations over network requests. This pipeline shouldn't
    be retried since it files a bug with monorail. Instead a bit is set
    in MasterFlakeAnalysis before a filing is attempted `has_attemped_filing`
    in the event in a retry this pipeline will be abandoned entirely.
    """
    analysis = ndb.Key(urlsafe=input_object.analysis_urlsafe_key).get()
    assert analysis

    analysis.LogInfo('RunImpl being called for CreateBugForFlakePipeline')

    if not issue_tracking_service.ShouldFileBugForAnalysis(analysis):
      return

    most_recent_build_number = build_util.GetLatestBuildNumber(
        analysis.master_name, analysis.builder_name)
    if not most_recent_build_number:
      return

    analysis_pipeline = yield AnalyzeFlakeForBuildNumberPipeline(
        input_object.analysis_urlsafe_key, most_recent_build_number, 30, 3600,
        True)
    with pipeline.After(analysis_pipeline):
      next_input_object = pipelines.CreateInputObjectInstance(
          _CreateBugIfStillFlakyInputObject,
          analysis_urlsafe_key=input_object.analysis_urlsafe_key,
          most_recent_build_number=most_recent_build_number)
      yield _CreateBugIfStillFlaky(next_input_object)

    # TODO(crbug.com/780110): Use customized field for querying for duplicates.

    # TODO(crbug.com/780111): Limit the number of bugs filed per day.

    # TODO(crbug.com/780112): Check if a test is disabled before filing.


class _CreateBugIfStillFlakyInputObject(StructuredObject):
  analysis_urlsafe_key = unicode
  most_recent_build_number = int


class _CreateBugIfStillFlaky(pipelines.GeneratorPipeline):
  input_type = _CreateBugIfStillFlakyInputObject

  def RunImpl(self, input_object):
    analysis = ndb.Key(urlsafe=input_object.analysis_urlsafe_key).get()
    assert analysis

    algorithm_settings = analysis.algorithm_parameters.get('swarming_rerun')
    lower_flake_threshold = algorithm_settings.get('lower_flake_threshold')
    upper_flake_threshold = algorithm_settings.get('upper_flake_threshold')
    data_point = analysis.FindMatchingDataPointWithBuildNumber(
        input_object.most_recent_build_number)
    # If we're out of bounds of the lower or upper flake threshold, this test
    # is stable (either passing or failing consistently).
    if (not data_point or data_point.pass_rate > upper_flake_threshold or
        data_point.pass_rate < lower_flake_threshold):
      analysis.LogInfo('Bug not filed because test is stable in latest build.')
      return

    # Get the isolated outputs from the test that was just run.
    task_id = data_point.GetSwarmingTaskId()
    isolate_output = swarming_util.GetIsolatedOutputForTask(
        task_id, FinditHttpClient())
    isolate_output = isolate_output if isolate_output else {}
    disabled_tests = isolate_output.get('disabled_tests', {})
    # Check if the analysis' test is disabled in the current build.
    if analysis.test_name in disabled_tests:
      analysis.LogInfo(
          'Bug not filed because test is disabled in latest build.')
      return

    culprit_url = 'None'
    if analysis.culprit_urlsafe_key:
      culprit = ndb.Key(urlsafe=analysis.culprit_urlsafe_key).get()
      assert culprit

      culprit_url = culprit.url

    # Find the regression range of the suspected data point.
    suspected_data_point = analysis.GetDataPointOfSuspectedBuild()

    regression_range_url = 'None'
    if suspected_data_point:
      lower_git_hash = suspected_data_point.previous_build_git_hash
      upper_git_hash = suspected_data_point.git_hash

      regression_range_url = ('https://crrev.com/%s..%s?pretty=fuller' %
                              (lower_git_hash, upper_git_hash))

    subject = SUBJECT_TEMPLATE % analysis.test_name
    analysis_link = ('https://findit-for-me.appspot.com/waterfall/flake?key=%s'
                     % analysis.key.urlsafe())

    body = BODY_TEMPLATE % (analysis.test_name, analysis_link, culprit_url,
                            regression_range_url)

    # Log our attempt in analysis so we don't retry perpetually.
    analysis.Update(has_attempted_filing=True)
    bug_id = issue_tracking_service.CreateBugForTest(analysis.test_name,
                                                     subject, body)
    if not bug_id:
      analysis.LogError('Couldn\'t create bug!')
      return

    analysis.Update(bug_id=bug_id)
    analysis.LogInfo('Filed bug with id %d' % bug_id)

    flake_analysis_request = FlakeAnalysisRequest.GetVersion(
        key=analysis.test_name)
    assert flake_analysis_request
    flake_analysis_request.Update(
        bug_reported_by=triggering_sources.FINDIT_PIPELINE, bug_id=bug_id)
