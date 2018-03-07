# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Client library to interact with swarming API."""

import json
import urllib

from common import http_client_util

# Swarming URL templates.
BOT_COUNT_URL = 'https://%s/api/swarming/v1/bots/count%s'
NEW_TASK_URL = 'https://%s/api/swarming/v1/tasks/new'
TASK_ID_URL = 'https://%s/api/swarming/v1/task/%s/request'
LIST_TASK_URL = 'https://%s/api/swarming/v1/tasks/list%s'
TASK_RESULT_URL = 'https://%s/api/swarming/v1/task/%s/result'


def GetSwarmingTaskRequest(host, task_id, http_client):
  """Returns request data of the given task."""
  url = TASK_ID_URL % (host, task_id)
  content, error = http_client_util.SendRequestToServer(url, http_client)

  return json.loads(content) if not error else None


def TriggerSwarmingTask(host, request, http_client):
  """Triggers a new Swarming task for the given request.

  Args:
    request (SwarmingTaskRequest): A Swarming task request.
    http_client (FinditHttpClient): An http client with automatic retry.
  """

  response_data, error = http_client_util.SendRequestToServer(
      NEW_TASK_URL % host, http_client, post_data=request.Serialize())

  if not error:
    return json.loads(response_data)['task_id'], None

  return None, error


def GetSwarmingTaskResultById(host, task_id, http_client):
  """Gets swarming result, checks state and returns outputs ref if needed."""
  base_url = TASK_RESULT_URL % (host, task_id)
  json_data = {}

  data, error = http_client_util.SendRequestToServer(base_url, http_client)

  if not error:
    json_data = json.loads(data)

  return json_data, error


def GetBotCounts(host, dimensions_str, http_client):
  """Gets number of swarming bots for certain dimensions.

  Args:
    dimensions_str (str): A string for queried dimensions.
    http_client (HttpClient): The httpclient object with which to make the
      server calls.
  Returns:
    bot_counts (dict): Dict of numbers of available swarming bots.
  """
  url = BOT_COUNT_URL % (host, dimensions_str)

  content, error = http_client_util.SendRequestToServer(url, http_client)
  if error or not content:
    return {}

  return json.loads(content)


def ListTasks(host, tags_str, http_client):
  """List tasks based on tags.

  Args:
    tags_str (str): A string for queried tags.
    http_client (HttpClient): The httpclient object with which to make the
      server calls.
  Returns:
    items (dict): All tasks with the queried tags. In a format as:
    [{
      'swarming_task_id': ...,
      'completed_ts': ...,
      'started_ts': ...,
      ...
    }, ...]
  """
  base_url = LIST_TASK_URL % (host, tags_str)

  items = []
  cursor = None

  while True:
    if not cursor:
      url = base_url
    else:
      url = base_url + '&cursor=%s' % urllib.quote(cursor)
    new_data, _ = http_client_util.SendRequestToServer(url, http_client)

    if not new_data:
      break

    new_data_json = json.loads(new_data)
    if new_data_json.get('items'):
      items.extend(new_data_json['items'])

    if new_data_json.get('cursor'):
      cursor = new_data_json['cursor']
    else:
      break

  return items
