# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import time

from google.cloud import datastore

import cache
import config


_QUERY_END = 'query end'
_PAGE_SIZE = 1000


def _get_path(entity):
  # entity.key looks like ('Issue', 123, 'PatchSet', 34, 'Patch', 1)
  # We want to return (123, 34, 1)
  return entity.key.flat_path[1::2]


class Query:
  client = datastore.Client(project=config.rietveld_project)

  def __init__(self, kind):
    self.name = kind
    self.cursor_name = self.name + '-cursor'
    self.query = Query.client.query(kind=kind)
    self.query.keys_only()

  def fetch(self):
    cursor = cache.Cache.get(self.cursor_name)
    result = cache.Cache.get(self.name, set())

    yield from result

    start = time.time()
    while cursor != _QUERY_END:
      query_iter = self.query.fetch(limit=_PAGE_SIZE, start_cursor=cursor)
      entities = set(_get_path(entity) for entity in next(query_iter.pages))
      result.update(entities)
      print('%s: Fetched %d entities (at %d entities/min)' %
            (self.name, len(result), 60 * len(result) / (time.time() - start)))
      cursor = query_iter.next_page_token or _QUERY_END
      cache.Cache.set(self.name, result)
      cache.Cache.set(self.cursor_name, cursor)
      yield from entities
