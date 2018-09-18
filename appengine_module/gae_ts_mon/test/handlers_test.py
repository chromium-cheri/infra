# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime
import json
import unittest

import gae_ts_mon
import mock
import webapp2

from test_support import test_case

from infra_libs.ts_mon import config
from infra_libs.ts_mon import handlers
from infra_libs.ts_mon import shared
from infra_libs.ts_mon.common import interface
from infra_libs.ts_mon.common import metrics
from infra_libs.ts_mon.common import targets


class HelperFunctionsTest(unittest.TestCase):
  def test_find_gaps(self):
    self.assertEqual(
      list(zip(xrange(5), handlers.find_gaps([1, 3, 5]))),
      list(enumerate([0, 2, 4, 6, 7])))
    self.assertEqual(
      list(zip(xrange(5), handlers.find_gaps([0, 1, 2, 3, 5]))),
      list(enumerate([4, 6, 7, 8, 9])))
    self.assertEqual(
      list(zip(xrange(3), handlers.find_gaps([]))),
      list(enumerate([0, 1, 2])))
    self.assertEqual(
      list(zip(xrange(3), handlers.find_gaps([2]))),
      list(enumerate([0, 1, 3])))


class HandlersTest(test_case.TestCase):
  def setUp(self):
    super(HandlersTest, self).setUp()

    config.reset_for_unittest()
    target = targets.TaskTarget(
        'test_service', 'test_job', 'test_region', 'test_host')
    self.mock_state = interface.State(target=target)
    mock.patch('infra_libs.ts_mon.common.interface.state',
        new=self.mock_state).start()

  def tearDown(self):
    mock.patch.stopall()
    config.reset_for_unittest()
    super(HandlersTest, self).tearDown()

  def test_assign_task_num(self):
    time_now = datetime.datetime(2016, 2, 8, 1, 0, 0)
    time_current = time_now - datetime.timedelta(
        seconds=shared.INSTANCE_EXPIRE_SEC-1)
    time_expired = time_now - datetime.timedelta(
        seconds=shared.INSTANCE_EXPIRE_SEC+1)

    with shared.instance_namespace_context():
      shared.Instance(id='expired', task_num=0, last_updated=time_expired).put()
      shared.Instance(id='inactive', task_num=-1, last_updated=time_expired).put()
      shared.Instance(id='new', task_num=-1, last_updated=time_current).put()
      shared.Instance(id='current', task_num=2, last_updated=time_current).put()

      handlers._assign_task_num(time_fn=lambda: time_now)

      expired = shared.Instance.get_by_id('expired')
      inactive = shared.Instance.get_by_id('inactive')
      new = shared.Instance.get_by_id('new')
      current = shared.Instance.get_by_id('current')

    self.assertIsNone(expired)
    self.assertIsNone(inactive)
    self.assertIsNotNone(new)
    self.assertIsNotNone(current)
    self.assertEqual(2, current.task_num)
    self.assertEqual(1, new.task_num)

  def test_unauthorized(self):
    request = webapp2.Request.blank('/internal/cron/ts_mon/send')
    response = request.get_response(handlers.app)

    self.assertEqual(response.status_int, 403)

  def test_initialized(self):
    def callback(): # pragma: no cover
      pass
    callback_mock = mock.Mock(callback, set_auto=True)
    interface.register_global_metrics_callback('cb', callback_mock)

    request = webapp2.Request.blank('/internal/cron/ts_mon/send')
    request.headers['X-Appengine-Cron'] = 'true'
    self.mock_state.global_monitor = mock.Mock()
    response = request.get_response(handlers.app)

    self.assertEqual(response.status_int, 200)
    callback_mock.assert_called_once_with()

class TSMonJSHandlerTest(test_case.TestCase):
  def setUp(self):
    super(TSMonJSHandlerTest, self).setUp()

    config.reset_for_unittest()
    target = targets.TaskTarget(
        'test_service', 'test_job', 'test_region', 'test_host')
    self.mock_state = interface.State(target=target)
    mock.patch('infra_libs.ts_mon.common.interface.state',
        new=self.mock_state).start()

  def tearDown(self):
    mock.patch.stopall()
    config.reset_for_unittest()
    super(TSMonJSHandlerTest, self).tearDown()

  def test_post_metrics_invalid_json(self):
    """Test case when JSON request body is invalid."""
    request = webapp2.Request.blank('/_/ts_mon_js')
    request.body = 'rutabaga'
    response = webapp2.Response()
    ts_mon_handler = handlers.TSMonJSHandler(
        request=request, response=response)
    ts_mon_handler.register_metrics([
      metrics.BooleanMetric(
          'frontend/boolean_test', 'Boolean metric test',
          field_spec=[metrics.StringField('client_id')]),
    ])

    ts_mon_handler.post()

    self.assertEqual(response.status_int, 400)

  def test_post_metrics_invalid_xsrf(self):
    """Test case when XSRF token is invalid."""
    request = webapp2.Request.blank('/_/ts_mon_js')
    request.body = '{}'
    response = webapp2.Response()
    ts_mon_handler = handlers.TSMonJSHandler(
        request=request, response=response)
    ts_mon_handler.xsrf_is_valid = mock.Mock(
        return_value=False)
    ts_mon_handler.register_metrics([
      metrics.BooleanMetric(
          'frontend/boolean_test', 'Boolean metric test',
          field_spec=[metrics.StringField('client_id')]),
    ])

    ts_mon_handler.post()

    self.assertEqual(response.status_int, 403)
    ts_mon_handler.xsrf_is_valid.assert_called_once_with({})

  def test_post_metrics_unregistered_metric_name(self):
    """Test case when a metric name isn't registered."""
    request = webapp2.Request.blank('/_/ts_mon_js')
    request.body = json.dumps({
      'metrics': {
        'frontend/not_defined': {
          'value': True,
          'fields': {
            'client_id': '789',
          },
        }
      },
    })
    response = webapp2.Response()
    ts_mon_handler = handlers.TSMonJSHandler(
        request=request, response=response)
    ts_mon_handler.register_metrics([
      metrics.BooleanMetric(
          'frontend/boolean_test', 'Boolean metric test',
          field_spec=[metrics.StringField('client_id')]),
    ])
    ts_mon_handler.xsrf_is_valid = mock.Mock(
        return_value=True)

    ts_mon_handler.post()

    self.assertEqual(response.status_int, 400)
    self.assertIn('is not defined', response.body)

  def test_post_metrics_invalid_fields(self):
    """Test case when metric name is fine but fields are not."""
    request = webapp2.Request.blank('/_/ts_mon_js')
    request.body = json.dumps({
      'metrics': {
        'frontend/boolean_test': {
          'value': True,
          'fields': {
            'client_id': '789',
            'rutabaga_id': '789',
          },
        },
      },
    })
    response = webapp2.Response()
    ts_mon_handler = handlers.TSMonJSHandler(
        request=request, response=response)
    ts_mon_handler.register_metrics([
      metrics.BooleanMetric(
          'frontend/boolean_test', 'Boolean metric test',
          field_spec=[metrics.StringField('client_id')]),
    ])
    ts_mon_handler.xsrf_is_valid = mock.Mock(
        return_value=True)

    ts_mon_handler.post()

    self.assertEqual(response.status_int, 400)
    self.assertIn('fields do not match', response.body)

  def test_post_rejects_cumulative_without_start_time(self):
    """Test case where start_time is not supplied for CumulativeDistribution."""
    request = webapp2.Request.blank('/_/ts_mon_js')
    request.body = json.dumps({
      'metrics': {
        'frontend/cumulative_test': {
          'value': 321,
          'fields': {
            'client_id': '789',
          },
        },
      },
    })
    response = webapp2.Response()
    ts_mon_handler = handlers.TSMonJSHandler(
        request=request, response=response)
    ts_mon_handler.register_metrics([
      metrics.CumulativeDistributionMetric(
          'frontend/cumulative_test', 'Cumulative metric test',
          field_spec=[metrics.StringField('client_id')]),
    ])
    ts_mon_handler.xsrf_is_valid = mock.Mock(
        return_value=True)

    ts_mon_handler.post()

    self.assertEqual(response.status_int, 400)
    self.assertIn('Cumulative Distributions', response.body)

  def test_post_metrics_normal(self):
    """Test normal POST case."""
    request = webapp2.Request.blank('/_/ts_mon_js')
    request.body = json.dumps({
      'metrics': {
        'frontend/boolean_test': {
          'value': True,
          'fields': {
            'client_id': '789',
          },
        },
        'frontend/cumulative_test': {
          'value': 321,
          'fields': {
            'client_id': '789',
          },
          'start_time': 1537239054,
        },
      },
    })
    response = webapp2.Response()
    ts_mon_handler = handlers.TSMonJSHandler(
        request=request, response=response)
    cumulative_metric = metrics.CumulativeDistributionMetric(
        'frontend/cumulative_test', 'Cumulative metric test',
        field_spec=[metrics.StringField('client_id')])

    print metrics

    cumulative_metric.dangerously_enable_cumulative_set()

    ts_mon_handler.register_metrics([
      cumulative_metric,
      metrics.BooleanMetric(
          'frontend/boolean_test', 'Boolean metric test',
          field_spec=[metrics.StringField('client_id')]),
    ])
    ts_mon_handler.xsrf_is_valid = mock.Mock(
        return_value=True)

    ts_mon_handler.post()

    self.assertEqual(response.status_int, 201)
