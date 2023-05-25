# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Utils for redirect."""
import urllib

from tracker import tracker_constants
from tracker.tracker_bizobj import GetBuiltInQuery

PROJECT_REDIRECT_MAP = {
    'pigweed': 'https://issues.pigweed.dev',
    'git': 'https://git.issues.gerritcodereview.com',
}

TRACKER_SEARCH_KEY_MAP = {
    'cc': 'cc',
    'owner': 'assignee',
    'commentby': 'commenter',
    'reporter': 'reporter',
    'is': 'is',
}

VALID_IS_SEARCH_VALUE = ['open', 'starred']


def GetRedirectURL(project_name):
  return PROJECT_REDIRECT_MAP.get(project_name, None)

def GetNewIssueParams(params):
  new_issue_params = {}

  if params.get('summary', type=str):
    new_issue_params['title'] = params.get('summary', type=str)

  if (params.get('description', type=str) or params.get('comment', type=str)):
    new_issue_params['description'] = (
        params.get('description', type=str) or params.get('comment', type=str))

  if params.get('cc', type=str):
    new_issue_params['cc'] = params.get('cc', type=str)

  if params.get('owner', type=str):
    new_issue_params['assignee'] = params.get('owner', type=str).split('@')[0]

  # TODO(b/283983843): redirect when custom field settled. (components)
  return urllib.parse.urlencode(new_issue_params)


def GetSearchQuery(params):
  search_conds = []

  # can param is the default search query used in monorail.
  can_param = params.get(
      'can', type=int, default=tracker_constants.OPEN_ISSUES_CAN)
  default_search_string = GetBuiltInQuery(can_param)
  for cond in default_search_string.split(' '):
    search_conds.append(cond)

  # q param is the user defined search query.
  if params.get('q', type=str):
    search_string = urllib.parse.unquote(params.get('q', type=str))
    for cond in search_string.split(' '):
      search_conds.append(cond)

  query_string = ''
  for cond in search_conds:
    k, v = _ParseSearchCond(cond)
    if k and v:
      query_string += ' {0}:{1}'.format(k, v)
  return urllib.parse.urlencode({'q': query_string.strip()})


# Convert monorail search conditions to tracker search conditions.
def _ParseSearchCond(cond):
  cond_pair = []
  # In monorail the search condition can be either ':' or '='.
  if ':' in cond:
    cond_pair = cond.split(':')
  if '=' in cond:
    cond_pair = cond.split('=')

  if len(cond_pair) != 2:
    return None, None
  # '-' stand for NOT.
  pre = '-' if cond_pair[0].startswith('-') else ''
  key_val = cond_pair[0][1:] if cond_pair[0].startswith('-') else cond_pair[0]
  k = TRACKER_SEARCH_KEY_MAP.get(key_val, None)

  if not k:
    return None, None

  v = _GenerateTrackerSearchValue(k, cond_pair[1])
  return pre + k, v


# Convert the search value to tracker search format.
def _GenerateTrackerSearchValue(key, value):
  # TODO(b/283983843): parse more search filter. (components, status)
  if not key:
    return None

  new_value = ''
  if key == 'is':
    return value if value in VALID_IS_SEARCH_VALUE else None
  else:
    new_value = value.replace(',', '|')
  return None if len(new_value) == 0 else '({})'.format(new_value)
