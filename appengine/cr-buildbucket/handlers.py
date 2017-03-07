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


class TaskBackfillTagIndexes(webapp2.RequestHandler):
  """Backfills buildset tag indexes.

  This task creates more tasks to process all builds. It uses backfill-tag-index
  task queue, so we can pause/resume the processing.

  Payload must be a JSON object with a property "action" that has a value of
  "start", "segment" or "flush". Other properties of the object depend on
  "action" value, see a method of the same name, e.g. start.
  """

  # Initial limit of how many entries to create in a single task iteration.
  INITIAL_ENTRY_LIMIT = 128

  def start(self, payload):
    """Splits build space into segments and enqueues a task for each segment.

    Payload properties:
      tag: tag to reindex. Required.
      shards: number of workers to create. Must be between 1 and 128. Required.
    """
    tag = payload['tag']
    shards = payload['shards']
    assert isinstance(tag, basestring), tag
    assert tag
    assert isinstance(shards, int)
    assert shards > 0
    assert shards <= 128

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
        'build space [%d..%d], %d builds, %d shards, segment size %d',
        first.id(), last.id(), space_size, shards, seg_size)

    futs = []
    next_seg_start = first.id()
    for i in xrange(shards):
      seg_start = next_seg_start
      seg_end = seg_start + seg_size
      next_seg_start = seg_end
      futs.append(self.enqueue_self_async(
        'tag:{tag}-shard:{shard_index}-percent:0',
        {
          'action': 'segment',
          'tag': tag,
          'shard_index': i,
          'start': seg_start,
          'end': seg_end,
        }))
    self.wait_all(futs)
    logging.info('enqueue %d shards for tag %s', shards, tag)

  def segment(self, payload):
    """Processes a chunk of builds in a segment.

    For new entries, enqueues flush task. If there are more builds in the
    segment to process, enqueues itself with a new query cursor.

    Payload properties:
      tag: tag to reindex. Required.
      shard_index: index of this shard. Required.
      start: id of the first build in this segment. Required.
      end: id of the first build in the next segment. Required.
      cursor: query cursor to start with.
      limit: maximum number of entries to process.
        Defaults to INITIAL_ENTRY_LIMIT
      limit_growth: limit growth factor if a chunk was processed in the first
        attempt. 0 means no growth, 1 means double. This value will decrease for
        the next chunk if this chunk was processed not on the first try.
    """
    attempt = int(self.request.headers.get('X-AppEngine-TaskExecutionCount', 0))
    if attempt > 0:
      logging.info(
          'range %d-%d, attempt %d, limit %d', payload['start'], payload['end'],
          attempt, payload['limit'])

    limit = payload.get('limit') or self.INITIAL_ENTRY_LIMIT
    # Decrease limit as more attempts fail.
    limit /= 2 ** attempt

    # Task timeout is 10 min. Allow fetching builds for up to 9 min.
    deadline = utils.utcnow() + datetime.timedelta(minutes=9)

    q = model.Build.query(
        model.Build.key >= ndb.Key(model.Build, payload['start']),
        model.Build.key < ndb.Key(model.Build, payload['end']))
    cursor = None
    if payload.get('cursor'):
      cursor = ndb.Cursor(urlsafe=payload['cursor'])
    iter = q.iter(start_cursor=cursor, produce_cursors=True)

    entry_count = 0
    build_count = 0
    new_entries = collections.defaultdict(list)
    last_build_id = payload['start']
    while utils.utcnow() < deadline and entry_count < limit and iter.has_next():
      b = iter.next()
      last_build_id = b.key.id()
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
    if new_entries > 0:  # pragma: no branch
      futs.append(self.enqueue_self_async('tag:{tag}-flush', {
        'action': 'flush',
        'tag': payload['tag'],
        'new_entries': new_entries,
      }))
    if iter.has_next():
      logging.info('scheduling next iteration...')

      p = payload.copy()
      p['cursor'] = iter.cursor_after().urlsafe()
      p['limit'] = limit
      limit_growth = p.get('limit_growth', 1.0)
      assert limit_growth >= 0
      if attempt == 0:
        p['limit'] *= (1 + limit_growth)
      else:
        p['limit_growth'] = float(limit_growth) / 2


      seg_len = payload['end'] - payload['start']
      next_build = iter.next()
      percent = 100 * (next_build.key.id() - payload['start']) / seg_len

      futs.append(self.enqueue_self_async(
          'tag:{tag}-shard:{shard_index}-percent:%d' % percent, p))

    self.wait_all(futs)
    logging.info('processed %d builds', build_count)

  def flush(self, payload):
    """Saves new tag index entries.

    Payload properties:
      tag: tag to reindex. Required.
      new_entries: a dict {tag_value: [{'bucket': bucket', 'build_id'}]} of new
        index entries to add. Required.
    """
    @ndb.transactional_tasklet
    def txn_async(tag_value, entries):
      tag = payload['tag'] + ':' + tag_value
      idx = yield model.TagIndex.get_by_id_async(tag)
      idx = idx or model.TagIndexEntry(id=tag)
      existing = {e.build_id for e in idx.entries}
      added = False
      logging.info(entries)
      for e_dict in entries:
        if e_dict['build_id'] not in existing:
          idx.entries.append(model.TagIndexEntry(
              bucket=e_dict['bucket'], build_id=e_dict['build_id']))
          added = True
      if added:
        idx.entries.sort(key=lambda e: e.build_id, reverse=True)
        yield idx.put_async()

    logging.info(
        'flushing %d tag entries in %d TagIndex entities',
        sum(len(es) for es in payload['new_entries'].itervalues()),
        len(payload['new_entries'])
    )

    self.wait_all([
      txn_async(tag_value, entries)
      for tag_value, entries in payload['new_entries'].iteritems()
    ])
    logging.info('done')

  @decorators.require_taskqueue('backfill-tag-index')
  def post(self, *_rest):
    action = None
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
    logging.info(
        'recursing with suffix %r and payload %s',
        path_suffix, json.dumps(payload, indent=2))
    return enqueue_task_async(
        self.request.headers['X-AppEngine-QueueName'],
        posixpath.join(self.request.path, path_suffix),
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
        r'/internal/task/buildbucket/backfill-tag-index/<:.*>',
        TaskBackfillTagIndexes),
  ]


# mocked in tests.
def enqueue_task_async(queue_name, url, payload):  # pragma: no cover
  task = taskqueue.Task(url=url, payload=payload)
  return task.add_async(queue_name=queue_name)
