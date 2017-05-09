# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb

class WfTryBotCache(ndb.Model):
  """Represents a named cache on swarming-backed trybots.

  The purpose is to track which bots have a warm cache, and to accumulate
  statistics about what the time advantage is for using a specific warm cache.
  """
  # There is no point in keeping too long a list of bots.
  MAX_RECENT_BOTS = 10

  # This contains a list of bot_id strings, for the bots that recently completed
  # a build using this cache name successfully. Sorted by how long ago they
  # last completed a job with the named cache.
  recent_bots = ndb.StringProperty(indexed=False, repeated=True)

  # These lists of ints should track how long it takes to complete a task on
  # both cache states so that we can compute the expected time savings of using
  # a warm cache and make better decisions when resources are constrained.
  cold_cache_times = ndb.JsonProperty(indexed=False, compressed=True)
  warm_cache_times = ndb.JsonProperty(indexed=False, compressed=True)

  @staticmethod
  def Get(cache_name):
    key = ndb.Key('WfTryBotCache', cache_name)
    result = key.get()
    if not result:
      result = WfTryBotCache(
          key=key,
          recent_bots=[],
          cold_cache_times=[],
          warm_cache_times=[])
      result.put()
    return result

  def AddBot(self, bot_id):
    """Add a bot to the recent_bots list at the front, truncate if necessary."""

    # Initialize if necessary.
    self.recent_bots = self.recent_bots or []

    # If the bot is already at the front of the list do nothing.
    if self.recent_bots and self.recent_bots[0] == bot_id:
      return

    if bot_id in self.recent_bots:
      self.recent_bots.remove(bot_id)

    self.recent_bots.insert(0, bot_id)

    # Truncate to size.
    if len(self.recent_bots) > self.MAX_RECENT_BOTS:
      self.recent_bots = self.recent_bots[:self.MAX_RECENT_BOTS]
