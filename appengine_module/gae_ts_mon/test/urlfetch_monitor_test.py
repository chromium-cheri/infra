# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime
import httplib2
import time
import unittest

import mock
from google.appengine.api import urlfetch
from oauth2client import client
from oauth2client import service_account

from gae_ts_mon import urlfetch_monitor
from infra_libs import httplib2_utils
from infra_libs import ts_mon
from infra_libs.ts_mon.common import http_metrics
from infra_libs.ts_mon.common import monitors
from infra_libs.ts_mon.protos import metrics_pb2


class UrlfetchAsyncMonitorTest(unittest.TestCase):
  def setUp(self):
    ts_mon.reset_for_unittest()

    self.payload = metrics_pb2.MetricsPayload()
    self.http = mock.create_autospec(httplib2.Http)
    self.creds = mock.create_autospec(
        service_account._ServiceAccountCredentials)
    self.creds.user_agent = 'Fake user agent'
    self.creds.access_token = 'truthy'

    def mock_apply(headers):
      headers['Authorization'] = 'blah'
    self.creds.apply.side_effect = mock_apply

    credential_factory = mock.create_autospec(monitors.CredentialFactory)
    credential_factory.create.return_value = self.creds
    mock_time = mock.create_autospec(time.time, side_effect=[4, 8, 16, 32, 64])

    self.monitor = urlfetch_monitor.UrlfetchAsyncMonitor(
        'https://example.com/foo', credential_factory, http=self.http,
        time_fn=mock_time)

    self.mock_create_rpc = mock.patch(
        'google.appengine.api.urlfetch.create_rpc', autospec=True).start()
    self.mock_fetch = mock.patch(
        'google.appengine.api.urlfetch.make_fetch_call', autospec=True).start()

  def tearDown(self):
    mock.patch.stopall()

  def test_send_success(self):
    ret = self.monitor.send(self.payload)
    self.assertIsNotNone(ret)

    self.assertFalse(self.creds._refresh.called)
    self.assertEqual(self.mock_create_rpc.return_value, ret.rpc)
    self.assertEqual('{"payload": {}}', ret.body)
    self.assertEqual({
        'User-Agent': 'Fake user agent',
        'Content-Type': 'application/json',
        'Authorization': 'blah',
    }, ret.headers)

    self.mock_fetch.assert_called_once_with(
        self.mock_create_rpc.return_value,
        'https://example.com/foo',
        method=urlfetch.POST,
        payload=ret.body,
        headers=ret.headers)

    self.assertEquals(15, http_metrics.request_bytes.get({
        'name': 'acq-mon-api',
        'client': 'urlfetch',
    }).sum)

  def test_send_initial_refresh(self):
    self.creds.access_token = None
    ret = self.monitor.send(self.payload)
    self.assertIsNotNone(ret)

    self.creds._refresh.assert_called_once_with(self.http.request)
    self.mock_fetch.assert_called_once_with(
        self.mock_create_rpc.return_value,
        'https://example.com/foo',
        method=urlfetch.POST,
        payload=ret.body,
        headers=ret.headers)

  def test_wait_success(self):
    rpc = mock.Mock()
    rpc.get_result.return_value.status_code = 200
    ctx = urlfetch_monitor.RequestContext(
        headers={'a': 'b'}, body='c', rpc=rpc, start_time=1)
    self.monitor.wait(ctx)

    rpc.get_result.assert_called_once_with()
    self.assertFalse(self.creds._refresh.called)
    self.assertFalse(self.creds.apply.called)
    self.assertFalse(self.mock_fetch.called)

    self.assertEquals(1, http_metrics.response_status.get({
        'name': 'acq-mon-api',
        'client': 'urlfetch',
        'status': 200,
    }))
    self.assertEquals(3, http_metrics.durations.get({
        'name': 'acq-mon-api',
        'client': 'urlfetch',
    }).sum)

  def test_wait_refreshes_once(self):
    rpc = self.mock_create_rpc.return_value
    rpc.get_result.side_effect = [
        mock.Mock(status_code=401),
        mock.Mock(status_code=200),
    ]
    ctx = urlfetch_monitor.RequestContext(
        headers={'a': 'b'}, body='c', rpc=rpc, start_time=1)
    self.monitor.wait(ctx)

    self.assertEquals(2, rpc.get_result.call_count)
    self.creds._refresh.assert_called_once_with(self.http.request)
    self.mock_fetch.assert_called_once_with(
        rpc,
        'https://example.com/foo',
        method=urlfetch.POST,
        payload='c',
        headers={'a': 'b', 'Authorization': 'blah'})

    self.assertEquals(1, http_metrics.response_status.get({
        'name': 'acq-mon-api',
        'client': 'urlfetch',
        'status': 200,
    }))
    self.assertEquals(1, http_metrics.response_status.get({
        'name': 'acq-mon-api',
        'client': 'urlfetch',
        'status': 401,
    }))
    self.assertEquals(11, http_metrics.durations.get({
        'name': 'acq-mon-api',
        'client': 'urlfetch',
    }).sum)

  def test_wait_refreshes_twice(self):
    rpc = self.mock_create_rpc.return_value
    rpc.get_result.side_effect = [
        mock.Mock(status_code=401),
        mock.Mock(status_code=401),
        mock.Mock(status_code=200),
    ]
    ctx = urlfetch_monitor.RequestContext(
        headers={'a': 'b'}, body='c', rpc=rpc, start_time=1)
    self.monitor.wait(ctx)

    self.assertEquals(3, rpc.get_result.call_count)
    self.assertEquals(2, self.creds._refresh.call_count)
    self.assertEquals(2, self.mock_fetch.call_count)
    self.mock_fetch.assert_called_with(
        rpc,
        'https://example.com/foo',
        method=urlfetch.POST,
        payload='c',
        headers={'a': 'b', 'Authorization': 'blah'})

  def test_wait_refreshes_three_times_and_gives_up(self):
    rpc = self.mock_create_rpc.return_value
    rpc.get_result.side_effect = [
        mock.Mock(status_code=401),
        mock.Mock(status_code=401),
        mock.Mock(status_code=401),
    ]
    ctx = urlfetch_monitor.RequestContext(
        headers={'a': 'b'}, body='c', rpc=rpc, start_time=1)
    self.monitor.wait(ctx)

    self.assertEquals(3, rpc.get_result.call_count)
    self.assertEquals(2, self.creds._refresh.call_count)
    self.assertEquals(2, self.mock_fetch.call_count)

  def test_wait_500(self):
    rpc = mock.Mock()
    rpc.get_result.return_value.status_code = 500
    ctx = urlfetch_monitor.RequestContext(
        headers={'a': 'b'}, body='c', rpc=rpc, start_time=1)
    self.monitor.wait(ctx)

    rpc.get_result.assert_called_once_with()
    self.assertFalse(self.creds._refresh.called)
    self.assertFalse(self.creds.apply.called)
    self.assertFalse(self.mock_fetch.called)

    self.assertEquals(1, http_metrics.response_status.get({
        'name': 'acq-mon-api',
        'client': 'urlfetch',
        'status': 500,
    }))

  def test_wait_raises(self):
    rpc = mock.Mock()
    rpc.get_result.side_effect = Exception
    ctx = urlfetch_monitor.RequestContext(
        headers={'a': 'b'}, body='c', rpc=rpc, start_time=1)
    self.monitor.wait(ctx)

    rpc.get_result.assert_called_once_with()
    self.assertFalse(self.creds._refresh.called)
    self.assertFalse(self.creds.apply.called)
    self.assertFalse(self.mock_fetch.called)

  def test_constructor_creates_http(self):
    m = urlfetch_monitor.UrlfetchAsyncMonitor('', mock.Mock())
    self.assertIsInstance(m._http, httplib2_utils.RetriableHttp)
