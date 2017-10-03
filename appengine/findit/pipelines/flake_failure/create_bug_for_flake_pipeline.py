import base64
import logging
from google.appengine.ext import ndb

from gae_libs.pipelines import GeneratorPipeline
from libs.structured_object import StructuredObject

from services.flake_failure import issue_tracking_service

from model.flake.master_flake_analysis import MasterFlakeAnalysis
from model.flake.flake_analysis_request import FlakeAnalysisRequest
from model.flake.flake_culprit import FlakeCulprit


class CreateBugForFlakePipelineTestLocationObject(StructuredObject):
  file = str
  line = int


class CreateBugForFlakePipelineObject(StructuredObject):
  analysis_urlsafe_key = unicode
  test_location = CreateBugForFlakePipelineTestLocationObject


class CreateBugForFlakePipeline(GeneratorPipeline):

  input_type = CreateBugForFlakePipelineObject

  def RunImpl(self, input_object):
    analysis = ndb.Key(urlsafe=input_object.analysis_urlsafe_key).get()
    assert analysis

    logging.info('RunImpl being called for CreateBugForFlakePipeline')

    # Check if there's already a bug attached to this issue.
    if issue_tracking_service.BugAlreadyExistsForId(analysis.bug_id):
      return

    if issue_tracking_service.BugAlreadyExistsForLabel(analysis.test_name):
      return

    if analysis.confidence_in_culprit < 1.0:
      return

    subject = '%s is Flaky' % analysis.test_name

    analysis_link = ('https://findit-for-me.appspot.com/waterfall/flake?key=%s'
                     % input_object.analysis_urlsafe_key)
    body = ('Findit has detected a flake at test %s at build %d. Track this'
            'analysis here:\n%s' % (analysis.test_name, analysis.build_number,
                                    analysis_link))

    assert analysis.culprit_urlsafe_key
    culprit = ndb.Key(FlakeCulprit, urlsafe=analysis.culprit_urlsafe_key).get()
    assert culprit

    component = issue_tracking_service.FindComponentForCulprit(culprit)
    assignee = issue_tracking_service.FindAsigneeForCulprit(culprit)
    bug_id = issue_tracking_service.CreateBugForTest(
        analysis.test_name, subject, body, assignee, component)
    if not bug_id:
      analysis.LogError('Couldn\'t create bug for component %s, assignee %s' %
                        (component, assignee))
      return
    analysis.bug_id = bug_id

    flake_analysis_request = ndb.Key(
        FlakeAnalysisRequest, id=analysis.test_name).get()
    assert flake_analysis_request
    flake_analysis_request.bug_reporter = 'Findit'
    flake_analysis_request.bug_id = bug_id
