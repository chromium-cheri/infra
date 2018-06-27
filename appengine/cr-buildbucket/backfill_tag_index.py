# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Tag index backfilling."""
import collections
import json
import logging

from google.appengine.ext import deferred
from google.appengine.ext import ndb
import webapp2

import bulkproc
import search

# Maximum number of entries to collect in a single iteration. This helps
# avoiding hitting the limit of task size and caps the number of transactions we
# need to do in a flush task.
ENTRY_LIMIT = 1000

FLUSH_TASK_URL = '/internal/task/flush_tag_index_entries'
PROC_NAME = 'backfill_tag_index'

bulkproc.register(
    PROC_NAME,
    lambda builds, payload: _process_builds(
        builds, payload['tag_key'], ENTRY_LIMIT)
)


def launch(tag_key):  # pragma: no cover
  assert tag_key
  assert ':' not in tag_key
  assert isinstance(tag_key, basestring)
  bulkproc.start(PROC_NAME, {'tag_key': tag_key})


def _process_builds(builds, tag_key, entry_limit):
  entry_count = 0
  new_entries = collections.defaultdict(list)

  for b in builds:  # pragma: no branch
    for t in b.tags:
      k, v = t.split(':', 1)
      if k == tag_key:
        new_entries[v].append([b.bucket, b.key.id()])
        entry_count += 1
        if entry_count >= entry_limit:
          break
    if entry_count >= entry_limit:
      break
  logging.info('collected %d entries', entry_count)

  _enqueue_add_tag_index_entries(tag_key, new_entries)


def _enqueue_add_tag_index_entries(tag_key, new_entries):  # pragma: no cover
  if new_entries:
    deferred.defer(
        _add_tag_index_entries,
        tag_key,
        new_entries,
        _queue=bulkproc.QUEUE_NAME,
    )


def _add_tag_index_entries(tag_key, new_entries):
  """Adds new entries to TagIndex entities."""
  logging.info(
      'flushing %d tag entries in %d TagIndex entities for tag %s',
      sum(len(es) for es in new_entries.itervalues()),
      len(new_entries),
      tag_key,
  )

  futs = [
      _add_entries_to_tag_index_entity_async(
          tag_key + ':' + tag_value, entries
      ) for tag_value, entries in new_entries.iteritems()
  ]
  ndb.Future.wait_all(futs)

  retry_entries = {}
  updated = 0
  for (tag, entries), f in zip(new_entries.iteritems(), futs):
    ex = f.get_exception()
    if ex:
      logging.warning('failed to update TagIndex for %r: %s', tag_key, ex)
      retry_entries[tag] = entries
    elif f.get_result():
      updated += 1
  logging.info('updated %d TagIndex entities', updated)
  if retry_entries:
    logging.warning(
        'failed to update %d TagIndex entities, retrying...',
        len(retry_entries)
    )
    _enqueue_add_tag_index_entries(tag_key, retry_entries)


@ndb.transactional_tasklet
def _add_entries_to_tag_index_entity_async(tag, entries):
  """Adds TagIndexEntries to one TagIndex."""
  idx_key = search.TagIndex.random_shard_key(tag)
  idx = (yield idx_key.get_async()) or search.TagIndex(key=idx_key)
  if idx.permanently_incomplete:
    # no point in adding entries to an incomplete index.
    raise ndb.Return(False)
  existing = {e.build_id for e in idx.entries}
  added = False
  for bucket, build_id in entries:
    if build_id not in existing:
      if len(idx.entries) >= search.TagIndex.MAX_ENTRY_COUNT:
        logging.warning((
            'refusing to store more than %d entries in TagIndex(%s); '
            'marking as incomplete.'
        ), search.TagIndex.MAX_ENTRY_COUNT, idx_key.id())
        idx.permanently_incomplete = True
        idx.entries = []
        yield idx.put_async()
        raise ndb.Return(True)

      idx.entries.append(search.TagIndexEntry(bucket=bucket, build_id=build_id))
      added = True
  if not added:
    raise ndb.Return(False)
  yield idx.put_async()
  raise ndb.Return(True)
