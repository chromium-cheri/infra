# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Identifies mismatches between main waterfall builders and Findit trybots."""
import itertools
import json
import sys
import os

# Append paths so that dependencies would work.
_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
sys.path.insert(0, _FINDIT_DIR)

from local_libs import remote_api
remote_api.EnableFinditRemoteApi()

from common.findit_http_client import FinditHttpClient
from common.swarmbucket import swarmbucket
from services import bot_db
from services import swarmbot_util
from waterfall import waterfall_config

MATCH_DIMENSIONS = ['os']
FINDIT_POOL_DIMENSION = 'pool:luci.chromium.findit'
CI_BUCKET='luci.chromium.ci'


def FilterDimensions(d):
  """Return a hashable representation of the dimensions that need to be matched.
  """
  return tuple(sorted([x for x in d if x.split(':')[0] in MATCH_DIMENSIONS]))


def CombineDimensions(bot):
  """Generate combinations of multi-valued dimensions.

  For example, a bot may have os:[Mac, Mac-10.12], cpu:[x86, x86-64]
  taking into account these two dimensions, it could serve all of these:
    - os:Mac,cpu:x86
    - os:Mac,cpu:x86-64
    - os:Mac-10.12,cpu:x86
    - os:Mac-10.12,cpu:x86-64

  Also, note each dimension comes as a dict with 'key' and 'value' keys, and the
  value for the 'value' key is a list of the dimension values.
  """
  dimension_values_lists = [
      x['value']
      for dimension_name in MATCH_DIMENSIONS
      for x in bot['dimensions']
      if x['key'] == dimension_name
  ]
  result = []
  for combo in itertools.product(*dimension_values_lists):
    # combo and MATCH_DIMENSIONS have the same length.
    result.append([
        '%s:%s' % (MATCH_DIMENSIONS[i], combo[i])
        for i in range(len(MATCH_DIMENSIONS))
    ])
  return result


def main():
  # 'Full' will display how many bots are covering each builder and how many
  # builders are being covered by each bot.
  full = '--full' in sys.argv
  supported_masters = (
      waterfall_config.GetStepsForMastersRules()['supported_masters'].keys())
  bot_db_builder_pairs = bot_db.GetBuilders(
      master_filter=supported_masters,
      bot_type_filter=['builder', 'builder_tester'])
  bot_db_builder_set = set(
      [builder for _master, builder, _builder_config in bot_db_builder_pairs])

  waterfall_builders = swarmbucket.GetBuilders(CI_BUCKET)

  # Maps dimensions to the set of builders that require it.
  dimensions_to_builders = {}
  for builder_name, builder in waterfall_builders.iteritems():
    if not builder_name in bot_db_builder_set:
      # Not a compiling bot.
      continue
    match_dimensions = FilterDimensions(builder['swarming_dimensions'])
    dimensions_to_builders.setdefault(match_dimensions, set())
    dimensions_to_builders[match_dimensions].add(builder_name)

  # Maps dimensions to the set of bots in the pool that can serve them.
  covered_dimensions = {}
  pool_bots = swarmbot_util.GetBotsByDimension([FINDIT_POOL_DIMENSION],
                                               FinditHttpClient())
  # Any bot can do a job with no dimensions.
  null_dimensions = ()
  covered_dimensions.setdefault(null_dimensions, set())
  for bot in pool_bots:
    covered_dimensions[null_dimensions].add(bot['bot_id'])
    dimensions_combinations = CombineDimensions(bot)
    for dimensions_combo in dimensions_combinations:
      # Make hashable.
      combo_key = FilterDimensions(dimensions_combo)
      covered_dimensions.setdefault(combo_key, set())
      covered_dimensions[combo_key].add(bot['bot_id'])

  # Which builders are covered by which bots.
  builders_to_bots = {}
  # Which bots cover which builders.
  bots_to_builders = {}

  for dimensions, builders in dimensions_to_builders.iteritems():
    bots = covered_dimensions.get(dimensions, set())
    for builder in builders:
      builders_to_bots.setdefault(builder, set())
      builders_to_bots[builder] = builders_to_bots[builder] | bots
    for bot in bots:
      bots_to_builders.setdefault(bot, set())
      bots_to_builders[bot] = bots_to_builders[bot] | builders

  # Create entries for unused bots. Any bot in the pool that is not in the
  # mapping, is a bot that is not covering any builder in the waterfall, and
  # therefore is not needed in the pool.
  for bot in pool_bots:
    bots_to_builders.setdefault(bot['bot_id'], set())

  for builder, bots in builders_to_bots.iteritems():
    if full:
      print 'Builder %s ' % builder, ('is covered by %d bots' % len(bots)
                      if bots else 'is NOT covered')
    elif not bots:
      print 'Uncovered:', builder, waterfall_builders[builder][
          'swarming_dimensions']
  for bot, builders in bots_to_builders.iteritems():
    if full:
      print 'Bot %s ' % bot, ('is covering %d builders' % len(builders)
                  if builders else 'is NOT covering any builders')
    elif not builders:
      print 'Unused:', bot

  return 0


if __name__ == '__main__':
  sys.exit(main())
