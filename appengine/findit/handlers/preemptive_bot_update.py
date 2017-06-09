# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from common.waterfall import buildbucket_client
from gae_libs.handlers.base_handler import BaseHandler
from gae_libs.handlers.base_handler import Permission
from gae_libs.http.http_client_appengine import HttpClientAppengine
from waterfall import swarming_util


FINDIT_SWARMING_POOL = 'Chrome.Findit'
TARGET_MASTER = 'luci.chromium.try'
PLATFORM_BUILDER_MAP = {
    'Linux': 'LUCI linux_chromium_variable',
    'Mac': 'LUCI mac_chromium_variable',
    'Windows': 'LUCI win_chromium_variable',
}
BOT_UPDATE_RECIPE = 'findit/chromium/preemptive_bot_update'


def _BotUpdateTryJob(bot_id, platform):
  builder_name = PLATFORM_BUILDER_MAP[platform]
  cache_name = swarming_util.GetCacheName(TARGET_MASTER, builder_name)

  return buildbucket_client.TryJob(
      TARGET_MASTER,
      builder_name,
      None,  # revision.
      {'recipe': BOT_UPDATE_RECIPE},  # properties.
      [],  # tags.
      None,  # additional_build_parameters.
      cache_name,
      ['id:%s' % bot_id])  # dimensions.


def _TriggerUpdateJobs():
  tryjobs = []
  http_client = HttpClientAppengine()
  for os_name in PLATFORM_BUILDER_MAP:
    dimensions = ['pool:%s' % FINDIT_SWARMING_POOL,
                  'os:%s' % os_name]
    bots = swarming_util.GetBotsByDimension(dimensions, http_client)
    for b in swarming_util.OnlyAvailable(bots):
      tryjobs.append(_BotUpdateTryJob(b['bot_id'], os_name))
  if tryjobs:
    return buildbucket_client.TriggerTryJobs(tryjobs)
  return []


def _LogResults(results):
    for r in results:
      error, build = r
      if error:
        logging.warning('Failed to trigger preemptive bot update due to %s',
                        error.reason)
        logging.info('Buildbucket failure message: %s' % error.message)
      else:
        logging.info('Triggered preemptive bot update '
                     'cr-buildbucket.appspot.com/b/%s', build.id)


class PreemptiveBotUpdate(BaseHandler):
  """Triggers bot update jobs on idle swarming bots in the Findit pool."""
  PERMISSION_LEVEL = Permission.ADMIN

  def HandleGet(self):
    results = _TriggerUpdateJobs()
    _LogResults(results)
    return {
        'builds': [build for error, build in results if not error],
        'errors': [error for error, build in results if error]
    }
