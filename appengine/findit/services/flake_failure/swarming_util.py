# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""This module contains swarming related logic for flake analyzer."""

import json

from common.findit_http_client import FinditHttpClient
from waterfall import swarming_util
from waterfall import waterfall_config

# Swarming URL templates.
BOT_COUNT_URL = 'https://%s/api/swarming/v1/bots/count%s'

DEFAULT_MINIMUM_NUMBER_AVAILABLE_BOTS = 5
DEFAULT_MINIMUM_PERCENTAGE_AVAILABLE_BOTS = 0.1


def GetSwarmingBotCounts(dimensions, http_client):
  """Gets number of swarming bots for certain dimensions.

  Args:
    dimensions (dict): A dict of dimensions.
    http_client (HttpClient): The httpclient object with which to make the
      server calls.
  Returns:
    bot_counts (dict): Dict of numbers of available swarming bots.
  """
  if not dimensions:
    return {}

  url = BOT_COUNT_URL % (swarming_util.SwarmingHost(),
                         swarming_util.DimensionsToQueryString(dimensions))

  content, error = swarming_util.SendRequestToServer(url, http_client)
  if error or not content:
    return {}

  content_data = json.loads(content)

  bot_counts = {
      k: int(content_data.get(k, 0))
      for k in ('busy', 'count', 'dead', 'quarantined')
  }
  bot_counts['available'] = (
      bot_counts['count'] - bot_counts['busy'] - bot_counts['dead'] -
      bot_counts['quarantined'])

  return bot_counts


def BotsAvailableForTask(step_metadata):
  """Check if there are available bots for a swarming task's dimensions."""
  if not step_metadata:
    return False

  minimum_number_of_available_bots = (
      waterfall_config.GetSwarmingSettings().get(
          'minimum_number_of_available_bots',
          DEFAULT_MINIMUM_NUMBER_AVAILABLE_BOTS))
  minimum_percentage_of_available_bots = (
      waterfall_config.GetSwarmingSettings().get(
          'minimum_percentage_of_available_bots',
          DEFAULT_MINIMUM_PERCENTAGE_AVAILABLE_BOTS))
  dimensions = step_metadata.get('dimensions')
  bot_counts = GetSwarmingBotCounts(dimensions, FinditHttpClient())

  total_count = bot_counts.get('count') or -1
  available_count = bot_counts.get('available', 0)
  available_rate = float(available_count) / total_count

  return (available_count > minimum_number_of_available_bots and
          available_rate > minimum_percentage_of_available_bots)
