# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""ts_mon JavaScript proxy handler."""
from __future__ import print_function
from __future__ import division
from __future__ import absolute_import
import json
import cgi
import logging
import time
import flask

from framework import authdata
from framework import sql
from framework import xsrf

from gae_ts_mon.handlers import TSMonJSHandler

from google.appengine.api import users

from infra_libs import ts_mon
from infra_libs.ts_mon.common import interface
from infra_libs.ts_mon.common import distribution
from infra_libs.ts_mon.common import metrics

STANDARD_FIELDS = [
  ts_mon.StringField('client_id'),
  ts_mon.StringField('host_name'),
  ts_mon.BooleanField('document_visible'),
]


# User action metrics.
ISSUE_CREATE_LATENCY_METRIC = ts_mon.CumulativeDistributionMetric(
  'monorail/frontend/issue_create_latency', (
    'Latency between Issue Entry form submission and page load of '
    'the subsequent issue page.'
  ), field_spec=STANDARD_FIELDS,
  units=ts_mon.MetricsDataUnits.MILLISECONDS)
ISSUE_UPDATE_LATENCY_METRIC = ts_mon.CumulativeDistributionMetric(
  'monorail/frontend/issue_update_latency', (
    'Latency between Issue Update form submission and page load of '
    'the subsequent issue page.'
  ), field_spec=STANDARD_FIELDS,
  units=ts_mon.MetricsDataUnits.MILLISECONDS)
AUTOCOMPLETE_POPULATE_LATENCY_METRIC = ts_mon.CumulativeDistributionMetric(
  'monorail/frontend/autocomplete_populate_latency', (
    'Latency between page load and autocomplete options loading.'
  ), field_spec=STANDARD_FIELDS,
  units=ts_mon.MetricsDataUnits.MILLISECONDS)
CHARTS_SWITCH_DATE_RANGE_METRIC = ts_mon.CounterMetric(
  'monorail/frontend/charts/switch_date_range', (
    'Number of times user clicks frequency button.'
  ), field_spec=STANDARD_FIELDS + [ts_mon.IntegerField('date_range')])

# Page load metrics.
ISSUE_COMMENTS_LOAD_EXTRA_FIELDS = [
  ts_mon.StringField('template_name'),
  ts_mon.BooleanField('full_app_load'),
]
ISSUE_COMMENTS_LOAD_LATENCY_METRIC = ts_mon.CumulativeDistributionMetric(
  'monorail/frontend/issue_comments_load_latency', (
    'Time from navigation or click to issue comments loaded.'
  ), field_spec=STANDARD_FIELDS + ISSUE_COMMENTS_LOAD_EXTRA_FIELDS,
  units=ts_mon.MetricsDataUnits.MILLISECONDS)
DOM_CONTENT_LOADED_EXTRA_FIELDS = [
  ts_mon.StringField('template_name')]
DOM_CONTENT_LOADED_METRIC = ts_mon.CumulativeDistributionMetric(
  'frontend/dom_content_loaded', (
    'domContentLoaded performance timing.'
  ), field_spec=STANDARD_FIELDS + DOM_CONTENT_LOADED_EXTRA_FIELDS,
  units=ts_mon.MetricsDataUnits.MILLISECONDS)


ISSUE_LIST_LOAD_EXTRA_FIELDS = [
  ts_mon.StringField('template_name'),
  ts_mon.BooleanField('full_app_load'),
]
ISSUE_LIST_LOAD_LATENCY_METRIC = ts_mon.CumulativeDistributionMetric(
  'monorail/frontend/issue_list_load_latency', (
    'Time from navigation or click to search issues list loaded.'
  ), field_spec=STANDARD_FIELDS + ISSUE_LIST_LOAD_EXTRA_FIELDS,
  units=ts_mon.MetricsDataUnits.MILLISECONDS)


class MonorailTSMonJSHandler(TSMonJSHandler):

  def __init__(self, request=None, response=None):
    super(MonorailTSMonJSHandler, self).__init__(request, response)
    self.register_metrics([
        ISSUE_CREATE_LATENCY_METRIC,
        ISSUE_UPDATE_LATENCY_METRIC,
        AUTOCOMPLETE_POPULATE_LATENCY_METRIC,
        CHARTS_SWITCH_DATE_RANGE_METRIC,
        ISSUE_COMMENTS_LOAD_LATENCY_METRIC,
        DOM_CONTENT_LOADED_METRIC,
        ISSUE_LIST_LOAD_LATENCY_METRIC])

  def xsrf_is_valid(self, body):
    """This method expects the body dictionary to include two fields:
    `token` and `user_id`.
    """
    cnxn = sql.MonorailConnection()
    token = body.get('token')
    user = users.get_current_user()
    email = user.email() if user else None

    services = self.app.config.get('services')
    auth = authdata.AuthData.FromEmail(cnxn, email, services, autocreate=False)
    try:
      xsrf.ValidateToken(token, auth.user_id, xsrf.XHR_SERVLET_PATH)
      return True
    except xsrf.TokenIncorrect:
      return False


class FlaskMonorailTSMonJSHandler():

  def __init__(self, services):
    self._metrics = None
    self.response = None
    self.request = flask.request
    self.services = services
    self.register_metrics(
        [
            ISSUE_CREATE_LATENCY_METRIC, ISSUE_UPDATE_LATENCY_METRIC,
            AUTOCOMPLETE_POPULATE_LATENCY_METRIC,
            CHARTS_SWITCH_DATE_RANGE_METRIC, ISSUE_COMMENTS_LOAD_LATENCY_METRIC,
            DOM_CONTENT_LOADED_METRIC, ISSUE_LIST_LOAD_LATENCY_METRIC
        ])

  def register_metrics(self, metrics_list):
    """Registers ts_mon metrics, required for use.

    Args:
      metrics_list: a list of definitions, from ts_mon.metrics.
    """
    interface.register_global_metrics(metrics_list)
    self._metrics = self._metrics or {}
    for metric in metrics_list:
      if metric.is_cumulative():
        metric.dangerously_enable_cumulative_set()
      self._metrics[metric.name] = metric

  def xsrf_is_valid(self, body):
    """This method expects the body dictionary to include two fields:
    `token` and `user_id`.
    """
    cnxn = sql.MonorailConnection()
    token = body.get('token')
    user = users.get_current_user()
    email = user.email() if user else None

    services = self.services
    auth = authdata.AuthData.FromEmail(cnxn, email, services, autocreate=False)
    try:
      xsrf.ValidateToken(token, auth.user_id, xsrf.XHR_SERVLET_PATH)
      return True
    except xsrf.TokenIncorrect:
      return False

  def time_fn(self):
    """Defaults to time.time. Can be overridden for testing."""
    return time.time()

  def _start_time_is_valid(self, start_time):
    """Validates that a start_time is not in the future and not
    more than a month in the past.
    """
    now = self.time_fn()
    if start_time > now:
      return False

    one_month_seconds = 60 * 60 * 24 * 30
    one_month_ago = now - one_month_seconds
    if start_time < one_month_ago:
      return False

    return True

  def PostMonorailTSMonJSHandler(self):
    """POST expects a JSON body that's a dict which includes a key "metrics".
    This key's value is an array of objects with schema:
    {
      "metrics": [{
        "MetricInfo": {
          "Name": "monorail/frontend/float_test",
          "ValueType": 2
        },
        "Cells": [{
          "value": 1,
          "fields": {},
          "start_time": 1538430628174
        }]
      }]
    }

    Important!
    The user of this library is responsible for validating XSRF tokens via
    implementing the method self.xsrf_is_valid.
    """
    self.response = flask.make_response()
    self.response.headers.add('Content-Security-Policy', "default-src 'none'")
    self.response.content_type = 'text/plain; charset=UTF-8'

    if not self._metrics:
      self.response.status_code = 400
      self.response.response = 'No metrics have been registered.'
      logging.warning('gae_ts_mon error: No metrics have been registered.')
      return

    try:
      body = json.loads(self.request.get_data(as_text=True))
    except ValueError:
      self.response.status_code = 400
      self.response.response = 'Invalid JSON.'
      logging.warning('gae_ts_mon error: Invalid JSON.')
      return self.response

    if not self.xsrf_is_valid(body):
      self.response.status_code = 403
      self.response.response = 'XSRF token invalid.'
      logging.warning('gae_ts_mon error: XSRF token invalid.')
      return self.response

    if not isinstance(body, dict):
      self.response.status_code = 400
      self.response.response = 'Body must be a dictionary.'
      logging.warning('gae_ts_mon error: Body must be a dictionary.')
      return self.response

    if 'metrics' not in body:
      self.response.status_code = 400
      self.response.response = 'Key "metrics" must be in body.'
      logging.warning('gae_ts_mon error: Key "metrics" must be in body.')
      logging.warning('Request body: %s', body)
      return self.response

    for metric_measurement in body.get('metrics'):
      name = metric_measurement.get('MetricInfo').get('Name')
      metric = self._metrics.get(name, None)

      if not metric:
        self.response.status_code = 400
        self.response.response = (
            'Metric "%s" is not defined.' % cgi.escape(name))
        logging.warning('gae_ts_mon error: Metric "%s" is not defined.', name)
        return self.response

      for cell in metric_measurement.get('Cells', []):
        fields = cell.get('fields', {})
        value = cell.get('value')

        metric_field_keys = set(fs.name for fs in metric.field_spec)
        if set(fields.keys()) != metric_field_keys:
          self.response.status_code = 400
          self.response.response = (
              'Supplied fields do not match metric "%s".' % cgi.escape(name))
          logging.warning(
              'gae_ts_mon error: Supplied fields do not match metric "%s".',
              name)
          logging.warning('Supplied fields keys: %s', list(fields.keys()))
          logging.warning('Metric fields keys: %s', metric_field_keys)
          return self.response

        start_time = cell.get('start_time')
        if metric.is_cumulative() and not start_time:
          self.response.status_code = 400
          self.response.response = 'Cumulative metrics must have start_time.'
          logging.warning(
              'gae_ts_mon error: Cumulative metrics must have start_time.')
          logging.warning('Metric name: %s', name)
          return self.response

        if metric.is_cumulative() and not self._start_time_is_valid(start_time):
          self.response.status_code = 400
          self.response.response = (
              'Invalid start_time: %s.' % cgi.escape(str(start_time)))
          logging.warning(
              'gae_ts_mon error: Invalid start_time: %s.', start_time)
          return self.response

        # Convert distribution metric values into Distribution classes.
        if (isinstance(metric, (metrics.CumulativeDistributionMetric,
                                metrics.NonCumulativeDistributionMetric))):
          if not isinstance(value, dict):
            self.response.status_code = 400
            self.response.response = (
                'Distribution metric values must be a dict.')
            logging.warning(
                'gae_ts_mon error: Distribution metric values must be a dict.')
            logging.warning('Metric value: %s', value)
            return
          dist_value = distribution.Distribution(bucketer=metric.bucketer)
          dist_value.sum = value.get('sum', 0)
          dist_value.count = value.get('count', 0)
          dist_value.buckets.update(value.get('buckets', {}))
          metric.set(dist_value, fields=fields)
        else:
          metric.set(value, fields=fields)

        if metric.is_cumulative():
          metric.dangerously_set_start_time(start_time)

    self.response.status_code = 201
    self.response.response = 'Ok.'
    return self.response
