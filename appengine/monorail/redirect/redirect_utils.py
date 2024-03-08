# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Utils for redirect."""
import urllib
from werkzeug.datastructures import MultiDict
from redirect import redirect_project_template

from tracker import tracker_constants
from tracker import tracker_bizobj
from redirect import redirect_custom_labels

PROJECT_REDIRECT_MAP = {
    'pigweed': 'https://issues.pigweed.dev',
    'git': 'https://git.issues.gerritcodereview.com',
    'gerrit': 'https://issues.gerritcodereview.com',
    'skia': 'http://issues.skia.org',
    'fuchsia': 'https://issues.fuchsia.dev',
    'chromium': 'https://issues.chromium.org',
}

MAX_MONORAIL_ISSUE_ID = 10000000

TRACKER_SEARCH_KEY_MAP = {
    'cc': 'cc',
    'owner': 'assignee',
    'commentby': 'commenter',
    'reporter': 'reporter',
    'is': 'is',
}

VALID_IS_SEARCH_VALUE = ['open', 'starred']

DEFAULT_COMPONENT_ID = '1363614'

MERGE_FIELD_PREFIXES = [
    'review', 'approved', 'rejected', 'tbd', 'na', 'merged', 'reject'
]

CUSTOM_FIELD_MAP = {
    'vrp-reward': '1223135',
    'reward_to': '5432589',
    'QA-Channel-': '1252803',
    'Security_Release': '1223088',
    'CVE': '1223136',
    'Milestone': '1223085',
    'ReleaseBlock': '1223086',
    'Merge-Request': '1223134',
    'Merge': '1223087',
    'Respin': '1223034',
    'QA-Version': '1252704',
    'QA-Status': '1252804',
    'TE-Verified': '1225412',
}

def GetRedirectURL(project_name):
  return PROJECT_REDIRECT_MAP.get(project_name, None)


def GetNewIssueParams(params: MultiDict, project_name: str):
  # Use a tuple, because we can have multiple values for a param.
  new_issue_params = []

  append_component = False
  # Get component and template id.
  template_name = params.get('template', type=str)
  if template_name:
    redirect_component_id, redirect_template_id = (
        redirect_project_template.RedirectProjectTemplate.Get(
            project_name, template_name))
    if redirect_component_id:
      new_issue_params.append(('component', redirect_component_id))
      append_component = True
    if redirect_template_id:
      new_issue_params.append(('template', redirect_template_id))

  # Get components param.
  if 'components' in params:
    components_str = params.get('components', type=str)
    components = [component.strip() for component in components_str.split(",")]
    # Get buganizer component id base on components param if no component exist.
    # The redirect is base on first value on the list.
    if components and not append_component:
      component = components[0]
      redirect_component_id, _ = (
          redirect_project_template.RedirectProjectTemplate.Get(
              project_name, component))
      if redirect_component_id:
        new_issue_params.append(('component', redirect_component_id))
        append_component = True
      # TODO(b/283983843): set up the components customfiled while redirect.

  # If no component exists, add the default component.
  # It is required to append component before appending custom fields.
  if not append_component:
    new_issue_params.append(('component', DEFAULT_COMPONENT_ID))

  if params.get('summary', type=str):
    new_issue_params.append(('title', params.get('summary', type=str)))

  if (params.get('description', type=str) or params.get('comment', type=str)):
    new_issue_params.append(
        (
            'description', (
                params.get('description', type=str) or
                params.get('comment', type=str))))

  if params.get('cc', type=str):
    new_issue_params.append(('cc', params.get('cc', type=str)))

  if params.get('owner', type=str):
    new_issue_params.append(
        ('assignee', params.get('owner', type=str).split('@')[0]))

  if params.get('labels', type=str):
    labels = params.get('labels', type=str).split(',')
    for label in labels:
      field_label, field_value = _GetCustomLabelsRedirectInfo(
          'new', project_name, label)
      if field_label and field_value:
        new_issue_params.append((field_label, field_value))

  # TODO(b/283983843): redirect when custom field settled. (components)
  return urllib.parse.urlencode(new_issue_params)

def GetSearchQuery(project_name, params):
  if not params:
    return ''

  search_conds = []

  # can param is the default search query used in monorail.
  # Each project can customize the canned queries.
  # (eg.can=41013401 in Monorail is the Triage Queue.)
  # For redirect we will just support the build in can query as the first step.
  # TODO(b/283983843): support customized can query as needed.
  can_param = params.get(
      'can', type=int, default=tracker_constants.OPEN_ISSUES_CAN)
  # TODO(b/283983843): move the BuiltInQuery to redirect folder.
  default_search_string = tracker_bizobj.GetBuiltInQuery(can_param)
  for cond in default_search_string.split(' '):
    search_conds.append(cond)

  # q param is the user defined search query.
  if params.get('q', type=str):
    search_string = urllib.parse.unquote(params.get('q', type=str))
    for cond in search_string.split(' '):
      search_conds.append(cond)

  query_string = ''
  for cond in search_conds:
    condition_pair = _ConvertSearchCondition(project_name, cond)
    if condition_pair:
      (k, v) = condition_pair
      query_string += ' {0}:{1}'.format(k, v)
  return urllib.parse.urlencode({'q': query_string.strip()})


# Convert monorail search conditions to tracker search conditions.
def _ConvertSearchCondition(project_name, cond):
  cond_pair = []
  # In monorail the search condition can be either ':' or '='.
  if ':' in cond:
    cond_pair = cond.split(':')
  if '=' in cond:
    cond_pair = cond.split('=')

  if len(cond_pair) != 2:
    return None
  # '-' stand for NOT.
  pre = '-' if cond_pair[0].startswith('-') else ''
  key_val = cond_pair[0][1:] if cond_pair[0].startswith('-') else cond_pair[0]

  k, v = _GenerateTrackerSearchKeyValuePair(project_name, key_val, cond_pair[1])
  if not k or not v:
    return None

  return pre + k, v


# Convert the search value to tracker search format.
def _GenerateTrackerSearchKeyValuePair(project_name, key, value):
  if len(value) == 0:
    return None, None

  if key == 'label':
    field_label, field_value = _GetCustomLabelsRedirectInfo(
        'search', project_name, value)
    if field_label and field_value:
      return field_label, field_value

  # If the value is not store in datastore check the general filter set.
  new_key = TRACKER_SEARCH_KEY_MAP.get(key, None)
  if not new_key:
    return None, None

  if new_key == 'is':
    return new_key, value if value in VALID_IS_SEARCH_VALUE else None

  new_value = value.replace(',', '|')
  return new_key, '({})'.format(new_value)


def _GetCustomLabelsRedirectInfo(request_type, project_name, label):
  hotlist_id = redirect_custom_labels.RedirectCustomLabelsToHotlists.Get(
      project_name, label)

  if not hotlist_id:
    # Check if the label is mapped to a custom field.
    return _GetCustomLabelsToCustomFieldRedirectInfo(
        request_type, project_name, label)
  else:
    if request_type == 'search':
      return 'hotlistid', hotlist_id
    elif request_type == 'new':
      return 'hotlistIds', hotlist_id
    return None, None


def _GetCustomLabelsToCustomFieldRedirectInfo(
    request_type, project_name, label):
  lower_label = label.lower()
  field_value = ''
  field_id = ''
  if project_name == 'chromium':
    # The order of the conditions is important here.
    # This is in sync with the Chromium Project Metadata Interpreter.
    if lower_label.startswith('reward-'):
      field_value = label[len('reward-'):]
      if field_value.isnumeric():
        field_id = CUSTOM_FIELD_MAP.get('vrp-reward')
    elif lower_label.startswith('reward_to-'):
      field_value = label[len('reward_to-'):]
      if field_value != 'external':
        field_id = CUSTOM_FIELD_MAP.get('reward_to')
    elif lower_label.startswith('release-qa-'):
      field_value = label[len('release-qa-'):]
      field_value = field_value.capitalize()
      field_id = CUSTOM_FIELD_MAP.get('QA-Channel')
    elif lower_label.startswith('release-'):
      field_value = label[len('release-'):]
      field_id = CUSTOM_FIELD_MAP.get('Security_Release')
    elif lower_label.startswith('cve-'):
      field_value = label[len('cve-'):]
      field_id = CUSTOM_FIELD_MAP.get('CVE')
    elif lower_label.startswith('m-'):
      field_value = label[len('m-'):]
      if field_value.isnumeric():
        field_id = CUSTOM_FIELD_MAP.get('Milestone')
    elif lower_label.startswith('releaseblock-'):
      field_value = label[len('releaseblock-'):]
      field_value = field_value.capitalize()
      field_id = CUSTOM_FIELD_MAP.get('ReleaseBlock')
    elif lower_label.startswith('merge-request-'):
      field_value = label[len('merge-request-'):]
      if field_value.isnumeric():
        field_id = CUSTOM_FIELD_MAP.get('Merge-Request')
    elif lower_label.startswith('merge-'):
      field_value = label[len('merge-'):]
      lower_value = field_value.lower()
      if lower_value.startswith('tbd') or lower_value.startswith('na'):
        field_value = field_value.upper()
      else:
        field_value = field_value.capitalize()
      if any(lower_value.startswith(prefix) for prefix in MERGE_FIELD_PREFIXES):
        field_id = CUSTOM_FIELD_MAP.get('Merge')
    elif lower_label.startswith('respin-'):
      field_value = label[len('respin-'):]
      field_id = CUSTOM_FIELD_MAP.get('Respin')
    elif lower_label.startswith('early-respin-'):
      field_value = label[len('early-respin-'):]
      field_value = field_value + '-early'
      field_id = CUSTOM_FIELD_MAP.get('Respin')
    elif lower_label.startswith('version-'):
      field_value = label[len('version-'):]
      field_id = CUSTOM_FIELD_MAP.get('QA-Version')
    elif lower_label.startswith('qa-qualified-'):
      field_value = label[len('qa-qualified-'):]
      field_id = CUSTOM_FIELD_MAP.get('QA-Status')
    elif lower_label.startswith('te-verified-'):
      field_value = label[len('te-verified-'):]
      field_id = CUSTOM_FIELD_MAP.get('TE-Verified')

    if field_id != '' and field_value != '':
      if request_type == 'search':
        return 'customfield' + field_id, field_value
      elif request_type == 'new':
        return 'customFields', field_id + ':' + field_value
      return None, None
    return None, None
  return None, None
