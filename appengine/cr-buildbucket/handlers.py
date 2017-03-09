# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import collections
import datetime
import json
import logging
import math
import posixpath

from google.appengine.api import taskqueue
from google.appengine.ext import ndb

from components import decorators
from components import endpoints_webapp2
from components import utils

import webapp2

import api
import config
import model
import notifications
import service
import swarming


README_MD = (
  'https://chromium.googlesource.com/infra/infra/+/master/'
  'appengine/cr-buildbucket/README.md')


class MainHandler(webapp2.RequestHandler):  # pragma: no cover
  """Redirects to README.md."""

  def get(self):
    return self.redirect(README_MD)


class CronResetExpiredBuilds(webapp2.RequestHandler):
  """Resets expired builds."""

  @decorators.require_cronjob
  def get(self):
    service.reset_expired_builds()


class CronUpdateBuckets(webapp2.RequestHandler):  # pragma: no cover
  """Updates buckets from configs."""

  @decorators.require_cronjob
  def get(self):
    config.cron_update_buckets()


class TaskBackfillTagIndex(webapp2.RequestHandler):
  """Backfills buildset tag indexes.

  This task creates more tasks to process all builds. It uses backfill-tag-index
  task queue, so we can pause/resume the processing.

  Payload must be a JSON object with a property "action" that has a value of
  "start", "segment" or "flush". Other properties of the object depend on
  "action" value, see a method of the same name, e.g. start.
  """

  # Initial limit of how many entries to create in a single iteration.
  INITIAL_ENTRY_LIMIT = 128
  MIN_ENTRY_LIMIT = 10
  # Maximum number of builds to process in a single iteration.
  # Value 3000 is derived from experimentation on the dev server.
  # It prevents "Exceeded soft private memory limit" error.
  BUILD_LIMIT = 3000

  def start(self, payload):
    """Splits build space into segments and enqueues a task for each segment.

    Assumes that build creation rate was about the same forever.

    Payload properties:
      tag: tag to reindex. Required.
      shards: number of workers to create. Must be between 1 and 1024. Required.
    """
    tag = payload['tag']
    shards = payload['shards']
    assert isinstance(tag, basestring), tag
    assert tag
    assert isinstance(shards, int)
    assert shards > 0
    assert shards <= 1024

    first, = model.Build.query().fetch(1, keys_only=True) or [None]
    if not first:  # pragma: no cover
      logging.warning('no builds to backfill')
      return
    # Do not require -key index by using created_time index.
    last, = (model.Build.query().order(model.Build.create_time)
             .fetch(1, keys_only=True))

    space_size = last.id() - first.id()
    seg_size = int(math.ceil(space_size / shards))

    logging.info(
        'build space [%d..%d], size %d, %d shards, segment size %d',
        first.id(), last.id(), space_size, shards, seg_size)

    futs = []
    next_seg_start = first.id()
    for i in xrange(shards):
      seg_start = next_seg_start
      seg_end = seg_start + seg_size
      next_seg_start = seg_end
      logging.info('segment %d: %d-%d', i, seg_start, seg_end)
      futs.append(self.enqueue_self_async(
        'tag:{tag}-seg:{seg_index}-percent:0',
        {
          'action': 'segment',
          'tag': tag,
          'seg_index': i,
          'seg_start': seg_start,
          'seg_end': seg_end,
          'started_ts': utils.datetime_to_timestamp(utils.utcnow()),
        }))
    self.wait_all(futs)
    logging.info('enqueued %d segment tasks for tag %s', shards, tag)

  def segment(self, payload):
    """Processes a chunk of builds in a segment.

    When finished, enqueues a flush task to persist new tag index entires.
    If there are more builds in the segment to process, enqueues itself with a
    new query cursor.

    Payload properties:
      tag: tag to reindex. Required.
      seg_index: index of this shard. Required.
      seg_start: id of the first build in this segment. Required.
      seg_end: id of the first build in the next segment. Required.
      start_from: start from this build towards seg_end. Defaults to seg_start.
      started_ts: timestamp when we started to process this segment.
      limit: maximum number of entries to process.
        Defaults to INITIAL_ENTRY_LIMIT.
      limit_growth: limit growth factor if a chunk was processed on the first
        attempt. 0 means no growth, 1 means double. This value will decrease for
        the next chunk if this chunk was processed not on the first try.
    """
    attempt = int(self.request.headers.get('X-AppEngine-TaskExecutionCount', 0))
    limit = payload.get('limit', self.INITIAL_ENTRY_LIMIT)
    # Decrease the limit as more attempts fail.
    limit = max(self.MIN_ENTRY_LIMIT, limit / (2 ** attempt))

    logging.info(
        'range %d-%d, entry limit %d',
        payload['seg_start'], payload['seg_end'], limit)
    if 'start_from' in payload:
      logging.info('starting from %s', payload['start_from'])

    if attempt > 0:
      logging.warning('attempt %d', attempt)

    # Task timeout is 60 sec. Limit build fetching to 50 sec.
    deadline = utils.utcnow() + datetime.timedelta(seconds=50)

    start_from = payload.get('start_from', payload['seg_start'])
    q = model.Build.query(
        model.Build.key >= ndb.Key(model.Build, start_from),
        model.Build.key < ndb.Key(model.Build, payload['seg_end']))
    iter = q.iter()

    entry_count = 0
    build_count = 0
    new_entries = collections.defaultdict(list)
    while (
        utils.utcnow() < deadline
        and entry_count < limit
        and iter.has_next()
        and build_count < self.BUILD_LIMIT):
      b = iter.next()
      build_count += 1
      for t in b.tags:
        k, v = t.split(':', 1)
        if k != payload['tag']:
          continue
        new_entries[v].append({
          'bucket': b.bucket,
          'build_id': b.key.id(),
        })
        entry_count += 1
    logging.info(
        'collected %d entries from %d builds', entry_count, build_count)

    futs = []
    if new_entries:  # pragma: no branch
      logging.info(
          'enqueuing a task to flush %d tag entries in %d TagIndex entities...',
          entry_count, len(new_entries))
      futs.append(self.enqueue_self_async('tag:{tag}-flush', {
        'action': 'flush',
        'tag': payload['tag'],
        'new_entries': new_entries,
      }))
    if iter.has_next():
      logging.info('enqueuing a task for the next iteration...')

      p = payload.copy()
      p['start_from'] = iter.next().key.id()
      p['limit'] = limit
      limit_growth = p.get('limit_growth', 1.0)
      assert limit_growth >= 0
      if attempt == 0:
        p['limit'] *= (1 + limit_growth)
      else:
        p['limit_growth'] = float(limit_growth) / 2

      seg_len = payload['seg_end'] - payload['seg_start']
      percent = 100 * (p['start_from'] - payload['seg_start']) / seg_len

      futs.append(self.enqueue_self_async(
          'tag:{tag}-seg:{seg_index}-percent:%d' % percent, p))
    else:
      started_time = utils.timestamp_to_datetime(payload['started_ts'])
      logging.info(
          'segment %d is done in %s',
          payload['seg_index'], utils.utcnow() - started_time)

    self.wait_all(futs)

  def flush(self, payload):
    """Saves new tag index entries.

    Payload properties:
      tag: tag to reindex. Required.
      new_entries: a dict {tag_value: [{'bucket': bucket, 'build_id': id}]} of
        new index entries to add. Required.
    """
    @ndb.transactional_tasklet
    def txn_async(tag_value, entries):
      tag = payload['tag'] + ':' + tag_value
      idx = yield model.TagIndex.get_by_id_async(tag)
      idx = idx or model.TagIndex(id=tag)
      existing = {e.build_id for e in idx.entries}
      added = False
      for e_dict in entries:
        if e_dict['build_id'] not in existing:
          idx.entries.append(model.TagIndexEntry(
              bucket=e_dict['bucket'], build_id=e_dict['build_id']))
          added = True
      if not added:
        raise ndb.Return(False)
      idx.entries.sort(key=lambda e: e.build_id, reverse=True)
      yield idx.put_async()
      raise ndb.Return(True)

    logging.info(
        'flushing %d tag entries in %d TagIndex entities',
        sum(len(es) for es in payload['new_entries'].itervalues()),
        len(payload['new_entries'])
    )

    futs = [
      txn_async(tag_value, entries)
      for tag_value, entries in payload['new_entries'].iteritems()
    ]
    self.wait_all(futs)
    updated = sum(1 if f.get_result() else 0 for f in futs)
    logging.info('updated %d TagIndex entities', updated)

  @decorators.require_taskqueue('backfill-tag-index')
  def post(self, **_rest):
    payload = json.loads(self.request.body)
    action = payload.get('action')
    if action == 'start':
      self.start(payload)
    elif action == 'segment':
      self.segment(payload)
    elif action == 'flush':
      self.flush(payload)
    else:  # pragma: no cover
      self.abort(400, 'invalid action: %r' % action)

  def enqueue_self_async(self, path_suffix_fmt, payload):
    path_suffix = path_suffix_fmt.format(**payload)
    assert '/' not in path_suffix
    return enqueue_task_async(
        self.request.headers['X-AppEngine-QueueName'],
        posixpath.join(posixpath.dirname(self.request.path), path_suffix),
        utils.encode_to_json(payload))

  def wait_all(self, futures):
    ndb.Future.wait_all(futures)
    for f in futures:
      f.check_success()


class BuildHandler(webapp2.RequestHandler):  # pragma: no cover
  """Redirects to API explorer to see the build."""

  def get(self, build_id):
    api_path = '/_ah/api/buildbucket/v1/builds/%s' % build_id
    return self.redirect(api_path)


def get_frontend_routes():  # pragma: no cover
  routes = [
    webapp2.Route(r'/', MainHandler),
    webapp2.Route(r'/b/<build_id:\d+>', BuildHandler),
    endpoints_webapp2.discovery_service_route(),
  ]
  routes += endpoints_webapp2.api_routes(api.BuildBucketApi)
  routes += endpoints_webapp2.api_routes(swarming.SwarmbucketApi)
  return routes


def get_backend_routes():
  return [
    webapp2.Route(
      r'/internal/cron/buildbucket/reset_expired_builds',
      CronResetExpiredBuilds),
    webapp2.Route(
      r'/internal/cron/buildbucket/update_buckets',
      CronUpdateBuckets),
    webapp2.Route(
      r'/internal/task/buildbucket/notify/<build_id:\d+>',
      notifications.TaskPublishNotification),
    webapp2.Route(
      r'/internal/task/buildbucket/backfill-tag-index/<rest>',
      TaskBackfillTagIndex),
  ]


# mocked in tests.
def enqueue_task_async(queue_name, url, payload):  # pragma: no cover
  task = taskqueue.Task(url=url, payload=payload)
  return task.add_async(queue_name=queue_name)
