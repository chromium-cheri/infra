import base64

from gae_libs.pipelines import GeneratorPipeline
from libs.structured_object import StructuredObject

from monorail_api import IssueTrackerAPI


class CreateBugForFlakePipelineInputObject(StructuredObject):
  analysis_urlsafe_key = str


class CreateBugForFlakePipeline(GeneratorPipeline):

  input_type = CreateBugForFlakePipelineInputObject

  def __init__(self):
    self.issue_tracker_api = IssueTrackerAPI()

  def BugAlreadyExistsForId(self, bug_id):
    if not bug_id:
      return False

  def BugAlreadyExistsForLabel(self, test_name):
    assert test_name
    encoded_test_name = base64.b64encode(test_name)

  def RunImpl(self, input_object):
    analysis = ndb.Key(urlsafe=input_object.analysis_urlsafe_key).get()
    assert analysis

    # Check if there's already a bug attached to this issue.
    if self.BugAlreadyExistsForId(analysis.bug_id):
      return

    # Grab the issue if it exists
    hashed_test_name = base64.b64encode(analysis.test_name)
    open_issues = IssueTrackerAPI.getIssues(
        'findit-flakybugs', label=hashed_test_name, can='open')

    # TODO: Determine if the issue already exists.
    issue_exists = len(open_issues) > 0
    if issue_exists:
      return

    # TODO: File the issue.
    # TODO: Return.