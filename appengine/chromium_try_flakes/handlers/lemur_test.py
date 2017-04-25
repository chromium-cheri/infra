import datetime
import httplib2
import logging
import webapp2

import apiclient.discovery
import oauth2client.appengine

from google.appengine.ext import ndb
from model.flake import FlakeType, FlakeInfo, Issue


BQ_PROJECT_ID = 'chromium-try-flakes'
# Set 50 second timeout for the query, which leaves 10 seconds for overhead
# before HTTP timeout. The query will actually continue to run after the timeout
# and we wait for results in a loop.
BQ_TIMEOUT = 50 * 1000

NEW_FLAKES_QUERY = (
    'SELECT'
    ' project,'
    ' normalized_step_name,'
    ' test_name,'
    ' config,'
    ' master_name '
    'FROM'
    ' plx.google.chrome_infra.cq_flaky_failures.all;'
    # Maybe we could add something like
    # WHERE failure_utc_msec > 1 hour ago
    # or add a new field that stores when the entry was created.
)


def _build_bigquery_service():  # pragma: no cover
  credentials = oauth2client.appengine.AppAssertionCredentials(
      scope='https://www.googleapis.com/auth/bigquery')
  http = credentials.authorize(http=httplib2.Http(timeout=60))
  return apiclient.discovery.build('bigquery', 'v2', http=http)

def _execute_query(bq_service, query, params=None):
  body = {
    'timeoutMs': BQ_TIMEOUT,
    'query': query,
    'useLegacySql': False,
  }
  if params:
    body['queryParameters'] = params
  response = bq_service.jobs().query(
      projectId=BQ_PROJECT_ID, body=body).execute(num_retries=5)
  job_id = response['jobReference']['jobId']
  if response.get('jobComplete'):
    # Query returned results immediately.
    rows = response.get('rows', [])
    page_token = response.get('pageToken')
  else:
    # Query is still running. Wait for results. We do not put a timeout this
    # loop since AppEngine will terminate ourselves automatically after
    # overall request timeout is reached.
    while True:
      results_response = bq_service.jobs().getQueryResults(
          projectId=BQ_PROJECT_ID, jobId=job_id,
          timeoutMs=BQ_TIMEOUT).execute(num_retries=5)
      if results_response.get('jobComplete'):
        rows = results_response.get('rows', [])
        page_token = results_response.get('pageToken')
        break
  # Get additional results if any.
  while page_token:
    results_request = bq_service.jobs().getQueryResults(
        projectId=BQ_PROJECT_ID, jobId=job_id, pageToken=page_token)
    results_response = results_request.execute(num_retries=5)
    rows.extend(results_response.get('rows', []))
    page_token = results_response.get('pageToken')
  return rows


def _get_or_create_flake_type(flake_type):
  """I don't want to create multiple FlakeTypes with the same information.
  I'm not even sure if it's useful to store them in the Datastore by themselves,
  and not only as part of the Issues."""
  flake_types = FlakeType.query(FlakeType.project == flake_type.project,
                                FlakeType.normalized_step_name
                                    == flake_type.normalized_step_name,
                                FlakeType.test_name == flake_type.test_name,
                                FlakeType.config == flake_type.config).fetch(1)
  if flake_types:
    flake_type = flake_types[0]
  else:
    flake_type.put()
  return flake_type

def _flake_from_row(row):
  flake_type = FlakeType(project=row['f'][0]['v'],
                         normalized_step_name=row['f'][1]['v'],
                         test_name=row['f'][2]['v'],
                         config=row['f'][3]['v'])
  flake_type = _get_or_create_flake_type(flake_type)
  return FlakeInfo(master_name=row['f'][4]['v'],
                   flake_type=flake_type)

def _get_new_flakes():
  bq_service = _build_bigquery_service()
  rows = _execute_query(bq_service, NEW_FLAKES_QUERY)
  return [_flake_from_row(row) for row in rows]

def _group_flakes_by_flake_type(flakes):
  flakes_by_flake_type = {}
  for flake in flakes:
    flakes_by_flake_type.setdefault(flake.flake_type.key, []).append(flake)
  return flakes_by_flake_type

def _get_issues_for_flake_type(flake_type, limit=10):
  cutoff_point = datetime.datetime.now() - datetime.timedelta(days=3)
  issues = Issue.query(Issue.flake_types == flake_type,
                       Issue.is_closed == False).fetch(limit)
  issues += Issue.query(Issue.flake_types == flake_type,
                        Issue.is_closed == True,
                        Issue.last_updated < cutoff_point).fetch(limit)
  return issues

def _group_flake_types_by_issue(flake_types):
  flake_types_by_issue = {}
  new_flake_types = []
  for flake_type in flake_types:
    issues = _get_issues_for_flake_type(flake_type)
    if not issues:
      new_flake_types.append(flake_type)
    else:
      for issue in issues:
        flake_types_for_issue = flake_types_by_issue.setdefault(issue.key, [])
        flake_types_for_issue.append(flake_type)
  return flake_types_by_issue, new_flake_types

def _get_flakes_for_flake_types(flake_types, flakes_by_flake_type):
  return [
      flake
      for flake_type in flake_types
      for flake in flakes_by_flake_type[flake_type.key]
  ]

def _update_issue(issue_key, flakes):
  """Here we would update the issue on monorail, and do all the useful stuff.
  """
  issue = issue_key.get()
  print
  print "FOUND NEW FLAKES FOR ", issue
  for flake in flakes:
    print flake
  issue.last_updated = datetime.datetime.now()
  issue.put()

def _create_issue(new_flake_types, flakes):
  issue = Issue(flake_types=new_flake_types)
  issue.put()
  _update_issue(issue.key, flakes)

def process_new_flakes():
  flakes = _get_new_flakes()
  flakes_by_flake_type = _group_flakes_by_flake_type(flakes)
  flake_types = [
      flake_type_key.get()
      for flake_type_key in flakes_by_flake_type.keys()
  ]
  (flake_types_by_issue, new_flake_types) = (
      _group_flake_types_by_issue(flake_types))

  for (issue_key, flake_types) in flake_types_by_issue.items():
    flakes = _get_flakes_for_flake_types(flake_types, flakes_by_flake_type)
    _update_issue(issue_key, flakes)

  if new_flake_types:
    flakes = _get_flakes_for_flake_types(new_flake_types,
                                         flakes_by_flake_type)
    _create_issue(new_flake_types, flakes)


# For testing.
class ProcessNewFlakes(webapp2.RequestHandler):
  def get(self):
    process_new_flakes()
