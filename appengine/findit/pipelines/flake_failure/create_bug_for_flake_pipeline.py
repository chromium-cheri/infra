import base64

from gae_libs.pipelines import GeneratorPipeline
from libs.structured_object import StructuredObject

from services.flake_failure import issue_tracking_service


class CreateBugForFlakePipelineInputObject(StructuredObject):
  analysis_urlsafe_key = str


class CreateBugForFlakePipeline(GeneratorPipeline):

  input_type = CreateBugForFlakePipelineInputObject

  def RunImpl(self, input_object):
    analysis = ndb.Key(urlsafe=input_object.analysis_urlsafe_key).get()
    assert analysis

    # Check if there's already a bug attached to this issue.
    if issue_tracking_service.BugAlreadyExistsForId(analysis.bug_id):
      return

    if issue_tracking_service.BugAlreadyExistsForLabel(analysis.test_name):
      return

    subject = '%s is Flaky' % analysis.test_name
    body = ('Findit has detected a flake at test %s at build %d' %
            (analysis.test_name, analysis.build_number))
