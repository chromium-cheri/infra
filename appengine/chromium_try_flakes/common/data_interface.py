"""
This module provides an interface to whatever we want to use as a cache.
It exports:
  - update_cache()
  - get_new_flake_types_with_counts()
    Returns the new FlakeTypes and the number of entries for each FlakeType.
"""


import zlib
import httplib2

import apiclient.discovery
import oauth2client.appengine

from google.appengine.api import memcache

from model.flake import FlakeType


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
    ' ARRAY_AGG('
    '  STRUCT('
    '   master_name,'
    '   builder_name,'
    '   failure_utc_msec '
    '  )'
    '  LIMIT 2 '
    ' ) '
    'FROM'
    ' plx.google.chrome_infra.cq_flaky_failures.all '
    'GROUP BY'
    ' project,'
    ' normalized_step_name,'
    ' test_name,'
    ' config '
    'LIMIT 5;'
    # Maybe we could add something like
    # WHERE failure_utc_msec < 1 hour ago
    # or add a new field that stores when the entry was created.
)

N_SLICES = 100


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


def _sanitize_row(row):
  """Sanitize a row returned by BigQuery.

  In the format BigQuery returns, a row is a dict with a single entry 'f'
  which contains a list of values. A value is a dict with a single entry 'v'.

    row_1 = {'f': [{'v': 'value 1'},
                   {'v': 'value_2'}]}

  When we use ARRAY_AGG(STRUCT(...)) the value is a list of values, each value
  storing a ilist of rows. The values we GROUP BY are stored as above.

    row_2 = {'f': [{'v': 'some_project'},
                   {'v': 'some_step_name'},
                   {'v': 'some_test_name'},
                   {'v': 'some_config'},
                   # When we aggregate the value stores a list of values
                   {'v': [
                       # Each value contains a row as described above.
                       {'v': {'f': ['v': 'some_master',
                                    'v': 'some_builder']}},
                       {'v': {'f': ['v': 'some_other_master',
                                    'v': 'some_other_builder']}}
                   ]}]}

  This function essentialy gets rid of the 'v's and 'f's. For the examples
  above we'd get:

    sanitized_row_1 = ['value_1',
                       'value_2']

    sanitized_row_2 = ['some_project',
                       'some_step_name',
                       'some_test_name',
                       'some_config',
                       [
                           ['some_master',
                            'some_builder'],
                           ['some_other_master',
                            'some_other_builder'],
                       ]]
  """
  sanitized_row = []
  for column in row['f']:
    column = column['v']
    if isinstance(column, list):
      column = [_sanitize_row(sub_column['v']) for sub_column in column]
    sanitized_row.append(column)
  return sanitized_row


def _get_new_rows():
  row_slices = memcache.get_multi('row%02d' % i for i in range(N_SLICES))
  rows = ''.join(item[1] for item in sorted(row_slices.items()))
  return eval(zlib.decompress(rows))


def update_cache():
  bq_service = _build_bigquery_service()
  rows = zlib.compress(repr([
      _sanitize_row(row)
      for row in _execute_query(bq_service, NEW_FLAKES_QUERY)
  ]))
  slice_size = (len(rows) + N_SLICES - 1) / N_SLICES
  row_slices = dict(
      ('row%02d' % row_i, rows[i:i+slice_size])
      for row_i, i in enumerate(range(0, len(rows), slice_size))
  )
  memcache.set_multi(row_slices)


def get_new_flake_types_with_counts():
  rows = _get_new_rows()
  flake_types = [
      FlakeType(project=row[0],
                normalized_step_name=row[1],
                test_name=row[2],
                config=row[3])
      for row in rows
  ]
  flakes_count = [len(row[4]) for row in rows]
  return flake_types, flakes_count
