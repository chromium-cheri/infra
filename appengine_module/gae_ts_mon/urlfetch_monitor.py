# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import collections
import logging
import time

from google.appengine.api import urlfetch
from oauth2client import client

from infra_libs import httplib2_utils
from infra_libs.ts_mon.common import http_metrics
from infra_libs.ts_mon.common import monitors


# RequestContext holds state about a request between calls to send() and wait().
RequestContext = collections.namedtuple(
    'RequestContext', 'headers body rpc start_time')


class UrlfetchAsyncMonitor(monitors.HttpsMonitor):
  """Sends batches of metrics in parallel using urlfetch."""

  URLFETCH_DEADLINE_SECS = 10
  MAX_REFRESH_ATTEMPTS = 2
  METRIC_FIELDS = {'name': 'acq-mon-api', 'client': 'urlfetch'}

  def __init__(self, endpoint, credential_factory, http=None, ca_certs=None,
               time_fn=time.time):
    self._time_fn = time_fn
    self._endpoint = endpoint
    self._credentials = credential_factory.create(self._SCOPES)
    if http is None:
      http = httplib2_utils.RetriableHttp(
          httplib2_utils.InstrumentedHttp(
              self.METRIC_FIELDS['name'], ca_certs=ca_certs))
    self._http = http

  def _make_fetch_call(self, rpc, body, headers):
    """Instrumented wrapper around urlfetch.make_fetch_call."""

    http_metrics.request_bytes.add(len(body), self.METRIC_FIELDS)

    urlfetch.make_fetch_call(rpc, self._endpoint,
        method=urlfetch.POST,
        payload=body,
        headers=headers)

  def _get_result(self, rpc, start_time):
    """Instrumented wrapper around urlfetch.UserRPC.get_result."""

    try:
      ret = rpc.get_result()
    except Exception:
      fields = {'status': http_metrics.STATUS_EXCEPTION}
      fields.update(self.METRIC_FIELDS)
      http_metrics.response_status.increment(fields)
      raise
    else:
      fields = {'status': ret.status_code}
      fields.update(self.METRIC_FIELDS)
      http_metrics.response_status.increment(fields)
      return ret
    finally:
      http_metrics.durations.add(self._time_fn() - start_time,
                                 self.METRIC_FIELDS)

  def send(self, metric_pb):
    body = self.encode_to_json(metric_pb)

    # Refresh the access token synchronously if we need to.  Use the httplib2
    # client to do that.
    if not self._credentials.access_token:
      logging.info('Attempting refresh to obtain initial access_token')
      self._credentials._refresh(self._http.request)

    headers = {
        'User-Agent': self._credentials.user_agent,
        'Content-Type': 'application/json',
    }
    # Add the Authorization header.
    self._credentials.apply(headers)

    # Start the HTTP request.
    rpc = urlfetch.create_rpc(deadline=self.URLFETCH_DEADLINE_SECS)
    self._make_fetch_call(rpc, body, headers)
    return RequestContext(headers=headers, body=body, rpc=rpc,
                          start_time=self._time_fn())

  def wait(self, ctx):
    rpc = ctx.rpc
    start_time = ctx.start_time

    refresh_attempt = 0
    while True:
      try:
        result = self._get_result(rpc, start_time)
      except Exception:
        logging.exception('UrlfetchAsyncMonitor failed')
        return
      else:
        if result.status_code == 200:
          return
        if result.status_code in client.REFRESH_STATUS_CODES:
          # A stored token may expire between the time it is retrieved and the
          # time the request is made, so we may need to try twice.
          refresh_attempt += 1
          if refresh_attempt > self.MAX_REFRESH_ATTEMPTS:
            return
          # Refresh the access token and make the request again.  We must block
          # on this request.
          logging.info('Refreshing due to a %s (attempt %s/%s)',
              result.status_code, refresh_attempt, self.MAX_REFRESH_ATTEMPTS)
          self._credentials._refresh(self._http.request)
          self._credentials.apply(ctx.headers)
          rpc = urlfetch.create_rpc(deadline=self.URLFETCH_DEADLINE_SECS)
          start_time = self._time_fn()
          self._make_fetch_call(rpc, ctx.body, ctx.headers)
          # Go around the loop again and wait for this RPC.
        else:
          logging.warning('UrlfetchAsyncMonitor received status %d',
                          result.status_code)
          return
