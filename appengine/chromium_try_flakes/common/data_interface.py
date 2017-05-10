"""
This module provides an interface to whatever we want to use as a cache.
It exports:
  - update_cache()
  - get_flakes_data()
"""

import datetime
import math
import httplib2
import zlib

import apiclient.discovery
import oauth2client.appengine

from collections import namedtuple

from google.appengine.api import app_identity
from google.appengine.ext import ndb

from model.flake import Cache, CacheAncestor


BQ_PROJECT_ID = app_identity.get_application_id()
# Set 50 second timeout for the query, which leaves 10 seconds for overhead
# before HTTP timeout. The query will actually continue to run after the timeout
# and we wait for results in a loop.
BQ_TIMEOUT = 50 * 1000

NEW_FLAKES_QUERY = (
    'SELECT'
    '  project,'
    '  step_name,'
    '  test_name,'
    '  config,'
    '  ARRAY_AGG('
    '    STRUCT('
    '      master_name,'
    '      builder_name,'
    '      fail_build_id,'
    '      pass_build_id,'
    '      patch_url,'
    '      failure_utc_msec '
    '    )'
    '    ORDER BY'
    '      failure_utc_msec DESC '
    '    LIMIT 10'
    '  ) '
    'FROM'
    '  plx.google.chrome_infra.cq_flaky_failures.all '
    'GROUP BY'
    '  project,'
    '  step_name,'
    '  test_name,'
    '  config'
    ' LIMIT 5;'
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
  storing a list of rows.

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


def _row_to_key_value_tuple(row, split_point):
  """Converts a row to a key-value tuple.

  The first entry of the tuple, i.e the key, is a tuple formed from the first
  |split_point| elements.
  The second entry of the tuple, i.e. the value, is the rest of the row.

  For example, for:

    row = ['value_1', 'value_2', 'value_3', 'value_4', 'value_5']

  _row_to_key_value_tuple(row, split_point=2) will then return

    (('value_1', 'value_2'), ['value_3', 'value_4', 'value_5'])
  """
  return tuple(row[:split_point]), row[split_point]


def _get_cache_ancestor_key():
  ancestor_key = ndb.Key('CacheAncestor', 'singleton')
  if ancestor_key.get():
    return ancestor_key
  return CacheAncestor(key=ancestor_key).put()


@ndb.transactional
def _flush_cache():
  ancestor_key = _get_cache_ancestor_key()
  slices = Cache.query(ancestor=ancestor_key).fetch()
  ndb.delete_multi(slices)


@ndb.transactional
def _update_cache(data, slice_size):
  ancestor_key = _get_cache_ancestor_key()
  slices = [
      Cache(idx=slice_index, data=data[i:i+slice_size],
            parent=ancestor_key)
      for slice_index, i in enumerate(range(0, len(data), slice_size))
  ]
  ndb.put_multi(slices)

def update_cache():
  bq_service = _build_bigquery_service()
  flakes_cache = zlib.compress(repr(dict(
      # We create a dict where we index by the 4 first elements of the table,
      # i.e. the flake type.
      _row_to_key_value_tuple(_sanitize_row(row), split_point=4)
      for row in _execute_query(bq_service, NEW_FLAKES_QUERY)
  )))
  slice_size = int(math.ceil(len(flakes_cache) / float(N_SLICES)))
  _flush_cache()
  _update_cache(flakes_cache, slice_size)


@ndb.transactional
def get_flakes_data():
  ancestor_key = _get_cache_ancestor_key()
  slices = Cache.query(ancestor=ancestor_key).fetch()
  flakes_cache = ''.join(
      s.data for s in sorted(slices, key=lambda s: s.idx))
  return eval(zlib.decompress(flakes_cache))
