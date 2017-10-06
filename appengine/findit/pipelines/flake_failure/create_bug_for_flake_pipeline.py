# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import base64
import logging

from google.appengine.ext import ndb
from gae_libs.pipelines import GeneratorPipeline
from libs.structured_object import StructuredObject

from model.flake.master_flake_analysis import MasterFlakeAnalysis
from model.flake.flake_analysis_request import FlakeAnalysisRequest
from model.flake.flake_culprit import FlakeCulprit

from services.flake_failure import issue_tracking_service

from waterfall.flake import triggering_sources


def _HasSufficientConfidenceInCulprit(analysis):
  """Returns true is there's enough confidence in the culprit"""
  return analysis.confidence_in_culprit == 1.0


class CreateBugForFlakePipelineObject(StructuredObject):
  analysis_urlsafe_key = unicode
  test_location = dict


class CreateBugForFlakePipeline(GeneratorPipeline):

  input_type = CreateBugForFlakePipelineObject

  def RunImpl(self, input_object):
    analysis = ndb.Key(urlsafe=input_object.analysis_urlsafe_key).get()
    assert analysis

    analysis.LogInfo('RunImpl being called for CreateBugForFlakePipeline')

    # Check if there's already a bug attached to this issue.
    if issue_tracking_service.BugAlreadyExistsForId(analysis.bug_id):
      analysis.LogInfo(
          'Bailing out because bug with id %d already exists' % analysis.bug_id)
      return

    if issue_tracking_service.BugAlreadyExistsForLabel(analysis.test_name):
      analysis.LogInfo('Bailing out because bug already exists for label %s' %
                       analysis.test_name)
      return

    if not _HasSufficientConfidenceInCulprit(analysis):
      analysis.LogInfo('Bailing out because %d isn\'t high enough confidence' %
                       analysis.confidence_in_culprit)
      return

    subject = '%s is Flaky' % analysis.test_name

    analysis_link = ('https://findit-for-me.appspot.com/waterfall/flake?key=%s'
                     % input_object.analysis_urlsafe_key)
    body = ('Findit has detected a flake at test %s at build %d. Track this'
            'analysis here:\n%s' % (analysis.test_name, analysis.build_number,
                                    analysis_link))

    bug_id = issue_tracking_service.CreateBugForTest(analysis.test_name,
                                                     subject, body)
    if not bug_id:
      analysis.LogError('Couldn\'t create bug!')
      return
    analysis.Update(bug_id=bug_id)

    flake_analysis_request = FlakeAnalysisRequest.GetVersion(
        key=analysis.test_name)
    assert flake_analysis_request
    flake_analysis_request.Update(
        bug_reported_by=triggering_sources.FINDIT_PIPELINE)
    flake_analysis_request.Update(bug_id=bug_id)
