# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime
import json
import logging

import webapp2

from google.appengine.ext import ndb

from infra_libs.ts_mon import shared
from infra_libs.ts_mon.common import interface


def find_gaps(num_iter):
  """Generate integers not present in an iterable of integers.

  Caution: this is an infinite generator.
  """
  next_num = -1
  for n in num_iter:
    next_num += 1
    while next_num < n:
      yield next_num
      next_num += 1
  while True:
    next_num += 1
    yield next_num


def _assign_task_num(time_fn=datetime.datetime.utcnow):
  expired_keys = []
  unassigned = []
  used_task_nums = []
  time_now = time_fn()
  expired_time = time_now - datetime.timedelta(
      seconds=shared.INSTANCE_EXPIRE_SEC)
  for entity in shared.Instance.query():
    # Don't reassign expired task_num right away to avoid races.
    if entity.task_num >= 0:
      used_task_nums.append(entity.task_num)
    # At the same time, don't assign task_num to expired entities.
    if entity.last_updated < expired_time:
      expired_keys.append(entity.key)
      shared.expired_counter.increment()
      logging.debug(
          'Expiring %s task_num %d, inactive for %s',
          entity.key.id(), entity.task_num,
          time_now - entity.last_updated)
    elif entity.task_num < 0:
      shared.started_counter.increment()
      unassigned.append(entity)

  logging.debug('Found %d expired and %d unassigned instances',
                len(expired_keys), len(unassigned))

  used_task_nums = sorted(used_task_nums)
  for entity, task_num in zip(unassigned, find_gaps(used_task_nums)):
    entity.task_num = task_num
    logging.debug('Assigned %s task_num %d', entity.key.id(), task_num)
  futures_unassigned = ndb.put_multi_async(unassigned)
  futures_expired = ndb.delete_multi_async(expired_keys)
  ndb.Future.wait_all(futures_unassigned + futures_expired)
  logging.debug('Committed all changes')


class SendHandler(webapp2.RequestHandler):
  def get(self):
    if self.request.headers.get('X-Appengine-Cron') != 'true':
      self.abort(403)

    with shared.instance_namespace_context():
      _assign_task_num()

    interface.invoke_global_callbacks()


app = webapp2.WSGIApplication([
    (r'/internal/cron/ts_mon/send', SendHandler),
], debug=True)


class TSMonJSHandler(webapp2.RequestHandler):
  """Proxy handler for ts_mon metrics collected in JavaScript.

  Use this class by subclassing it and overriding self.metrics with
  metrics from ts_mon.common.metrics and implementing self.xsrf_is_valid.
  """

  # key: metric.name, value: metric
  metrics = {}

  def get(self):
    """Returns a JSON response of all the metrics."""
    self.response.headers['Content-Type'] = 'application/json'
    json.dump([{
      'name': metric.name,
      'start_time': metric.start_time,
      'units': metric.units,
    } for metric in self.metrics.itervalues()], self.response)

  def post(self):
    """POST expects a JSON body that includes a dict of key: metric.name and
    value: the value to which to set the metric.
    {
      metric_name: value
    }

    Important!
    The user of this library is responsible for validating XSRF tokens via
    implementing the method self.xsrf_is_valid.
    """

    try:
      body = json.loads(self.request.body)
    except ValueError:
      self.response.set_status(400)
      self.response.write('Invalid JSON.')
      return

    if not self.xsrf_is_valid(body):
      self.response.set_status(403)
      self.response.write('XSRF token invalid.')
      return

    if not isinstance(body, dict):
      self.response.set_status(400)
      self.response.write('Body must be a dictionary.')
      return

    for name, measurement in body['metrics'].iteritems():
      metric = self.metrics.get(name, None)
      if not metric:
        self.response.set_status(400)
        self.response.write('Metric "%s" is not defined.' % name)
        return

      metric.set(measurement.get('value'), fields=measurement.get('fields'))

    self.response.write('Wrote some metrics')

    # TODO(CL-feedback): Verify this is the correct method to call
    interface.flush()
    self.response.set_status(201)

  def xsrf_is_valid(self, _body):
    """Takes a request body and returns whether the included XSRF token
    is valid.

    This method must be implemented by a subclass.
    """
    raise NotImplementedError('xsrf_is_valid must be implemented in a subclass.')
