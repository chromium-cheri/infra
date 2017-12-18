# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json
import zlib

from google.appengine.ext import ndb

from model.flake import Cache, CacheAncestor


# Ignore FlakeTypes with less than MIN_NUMBER_OF_FLAKES occurrences.
MIN_NUMBER_OF_FLAKES = 3


def _split_list(row, position):
  return tuple(row[:position]), row[position]


def _get_cache_ancestor_key():
  ancestor_key = ndb.Key('CacheAncestor', 'singleton')
  if ancestor_key.get():
    return ancestor_key
  return CacheAncestor(key=ancestor_key).put()


@ndb.transactional
def get_flakes_data():
  ancestor_key = _get_cache_ancestor_key()
  slices = Cache.query(ancestor=ancestor_key).fetch()
  flakes_cache = json.loads(zlib.decompress(''.join(
      s.data for s in sorted(slices, key=lambda s: s.idx))))
  # We create a dict where we index by the 4 first elements of the table, i.e.
  # the flake type.
  # We do this only when the number of flakes for the flake type is at least
  # MIN_NUMBER_OF_FLAKES.
  return dict(
      _split_list(row, position=4)
      for row in flakes_cache
      if len(row[4]) >= MIN_NUMBER_OF_FLAKES
  )
