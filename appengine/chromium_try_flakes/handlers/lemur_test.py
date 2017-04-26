import datetime
import logging
import webapp2

from model.flake import FlakeType, FlakeInfo, Issue
from issue_tracker import issue_tracker_api, issue as issue_tracker_issue
from common import data_interface


NDB_FETCH_LIMIT = 1000

SUMMARY_TEMPLATE = (
    'New flaky failures have been detected for %(flake_types_count)d flake '
    'types.'
)
RECENT_FLAKES_URL_TEMPLATE = (
    'http://fake_url/recent_flakes'
    '?project=%(project)s'
    '&normalized_step_name=%(normalized_step_name)s'
    '&test_name=%(test_name)s'
    '&config=%(config)s'
)
FLAKE_TYPE_DESCRIPTION_TEMPLATE = (
    'Step Name:      %(step_name)s\n'
    'Test Name:      %(test_name)s\n'
    'Config:         %(config)s\n'
    'Recent Flakes:  %(recent_flakes_url)s\n'
)
ISSUE_DESCRIPTION_TEMPLATE = (
    'We have detected %(new_flakes_count)d recent flakes for the following '
    'flake types:\n\n'
    '%(flake_types_description)s\n'
    'To see the recent flakes, please see the Recent Flake URLs for the '
    'flake types above.\n'
)
NEW_ISSUE_TEMPLATE = (
    '%(summary)s\n\n'
    'This issue was created automatically by the chromium-try-flakes app. '
    'Please find the right owner to fix the respective test/step and assign '
    'this issue to them.\n\n'
    '%(issue_description)s\n'
    'The mapping of issues to flake types can be edited at [Generic URL where '
    'the user can look for the issue, since we dont know issue number yet].\n\n'
)
RECREATE_ISSUE_FOOTER = (
    'This issue was re-created after issue %(old_issue_id)s was closed.\n\n'
)
FLAKY_RUNS_TEMPLATE = (
    '%(new_flakes_count)s flaky runs have been detected.'
)
DAYS_TO_REOPEN_ISSUE = 3


def _get_description_for_flake_type(flake_type):
  recent_flakes_url = RECENT_FLAKES_URL_TEMPLATE % {
      'project': flake_type.project,
      'normalized_step_name': flake_type.normalized_step_name,
      'test_name': flake_type.test_name,
      'config': flake_type.config,
  }
  return FLAKE_TYPE_DESCRIPTION_TEMPLATE % {
      'recent_flakes_url': recent_flakes_url,
      'step_name': flake_type.normalized_step_name,
      'test_name': flake_type.test_name,
      'config': flake_type.config
  }


def _get_issue_description(flake_types, flakes_count):
  flake_types_description = '\n'.join(
      _get_description_for_flake_type(flake_type)
      for flake_type in flake_types)

  return ISSUE_DESCRIPTION_TEMPLATE % {
      'new_flakes_count': flakes_count,
      'flake_types_description': flake_types_description,
  }


def _create_issue_on_tracker(flake_types, flakes_count, old_issue_id=None):
  summary = SUMMARY_TEMPLATE % {'flake_types_count': len(flake_types)}

  issue_description = NEW_ISSUE_TEMPLATE % {
      'summary': summary,
      'issue_description': _get_issue_description(flake_types, flakes_count),
  }

  if old_issue_id:
    issue_description += RECREATE_ISSUE_FOOTER % {
        'old_issue_id': old_issue_id,
    }

  labels = ['lemur-test']

  api = issue_tracker_api.IssueTrackerAPI(flake_types[0].project)
  new_issue = api.create(issue_tracker_issue.Issue({
      'summary': summary,
      'description': issue_description,
      'status': 'Untriaged',
      'labels': labels,
      'components': ['Tests>Flaky']
  }))

  return new_issue.id

def _create_issue(flake_types, flakes_count):
  issue_id = _create_issue_on_tracker(flake_types, flakes_count)
  issue = Issue(flake_types=flake_types, issue_id=issue_id)
  issue.put()


def _recreate_issue(issue, flakes_count):
  issue.last_updated = datetime.datetime.now()
  issue.issue_id = _create_issue_on_tracker(issue.flake_types, flakes_count,
                                            issue.issue_id)


def _follow_duplication_chain(api, starting_issue_id):
  seen_issues = []
  current_issue = api.getIssue(starting_issue_id)
  while current_issue.status == 'Duplicate' and current_issue.merged_into:
    seen_issues.append(current_issue.id)
    if current_issue.merged_into in seen_issues:
      logging.info('Detected issue duplication loop: %s.', seen_issues)
      return None
    current_issue = api.getIssue(current_issue.merged_into)
  return current_issue


def _update_issue(issue_key, flake_types, flakes_count):
  issue_entity = issue_key.get()

  now = datetime.datetime.now()
  api = issue_tracker_api.IssueTrackerAPI(issue_entity.flake_types[0].project)

  issue = _follow_duplication_chain(api, issue_entity.issue_id)
  if issue is None:
    _recreate_issue(issue, flakes_count)
    return

  issue_entity.issue_id = issue.id

  if not issue.open:
    # If the issue was closed, we do not update it. This allows changes made
    # to reduce flakiness to propagate and take effect. If after
    # DAYS_TO_REOPEN_ISSUE days we still detect flakiness, we will create a
    # new issue.
    recent_cutoff = now - datetime.timedelta(days=DAYS_TO_REOPEN_ISSUE)
    if issue_entity.last_updated < recent_cutoff:
      _recreate_issue(issue, flakes_count)
    return

  issue_description = _get_issue_description(flake_types, flakes_count)

  api.update(issue, comment=issue_description)
  issue_entity.last_updated = now


class Update(object):
  def __init__(self):
    self.flakes_count = 0
    self.flake_types = []

  def add(self, flakes_count, flake_type):
    self.flakes_count += flakes_count
    self.flake_types.append(flake_type)


def _query_issues_by_flake_type(flake_types, flakes_count):
  query_futures = [
      Issue.query(Issue.flake_types == flake_type).fetch_async(NDB_FETCH_LIMIT)
      for flake_type in flake_types
  ]
  new_flakes_by_project = {}
  updates_by_issue = {}
  for i in range(len(flake_types)):
    issues = query_futures[i].get_result()
    if not issues:
      project = flake_types[i].project
      new_flakes_by_project.setdefault(project, Update()).add(
          flakes_count[i], flake_types[i])
    else:
      for issue in issues:
        updates_by_issue.setdefault(issue.key, Update()).add(
            flakes_count[i], flake_types[i])
  return new_flakes_by_project, updates_by_issue


def process_new_flakes():
  flake_types, flakes_count = data_interface.get_new_flake_types_with_counts()

  new_flakes_by_project, updates_by_issue = (
      _query_issues_by_flake_type(flake_types, flakes_count))

  for issue_key, update in updates_by_issue.items():
    _update_issue(issue_key, update.flake_types, update.flakes_count)

  for new_flakes in new_flakes_by_project.values():
    _create_issue(new_flakes.flake_types, new_flakes.flakes_count)


class UpdateCache(webapp2.RequestHandler):
  def get(self):
    data_interface.update_cache()


# For testing.
class ProcessNewFlakes(webapp2.RequestHandler):
  def get(self):
    process_new_flakes()
    self.response.write("SUCESS!")
