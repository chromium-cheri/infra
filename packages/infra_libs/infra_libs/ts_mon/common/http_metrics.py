# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from infra_libs.ts_mon.common import metrics


# Extending HTTP status codes to client-side errors and timeouts.
STATUS_OK = 200
STATUS_ERROR = 901
STATUS_TIMEOUT = 902
STATUS_EXCEPTION = 909


_client_field_spec = [
    metrics.StringField('name'),
    metrics.StringField('client'),
]

_client_field_spec_with_status = [
    metrics.IntegerField('status'),
    metrics.StringField('name'),
    metrics.StringField('client'),
]

request_bytes = metrics.CumulativeDistributionMetric('http/request_bytes',
    'Bytes sent per http request (body only).',
    _client_field_spec)
response_bytes = metrics.CumulativeDistributionMetric('http/response_bytes',
    'Bytes received per http request (content only).',
    _client_field_spec)
durations = metrics.CumulativeDistributionMetric('http/durations',
    'Time elapsed between sending a request and getting a'
    ' response (including parsing) in milliseconds.',
    _client_field_spec)
response_status = metrics.CounterMetric('http/response_status',
    'Number of responses received by HTTP status code.',
    _client_field_spec_with_status)


_server_field_spec = [
    metrics.IntegerField('status'),
    metrics.StringField('name'),
    metrics.BooleanField('is_robot'),
]

server_request_bytes = metrics.CumulativeDistributionMetric(
    'http/server_request_bytes',
    'Bytes received per http request (body only).',
    _server_field_spec)
server_response_bytes = metrics.CumulativeDistributionMetric(
    'http/server_response_bytes',
    'Bytes sent per http request (content only).',
    _server_field_spec)
server_durations = metrics.CumulativeDistributionMetric('http/server_durations',
    'Time elapsed between receiving a request and sending a'
    ' response (including parsing) in milliseconds.',
    _server_field_spec)
server_response_status = metrics.CounterMetric('http/server_response_status',
    'Number of responses sent by HTTP status code.',
    _server_field_spec)


def update_http_server_metrics(endpoint_name, response_status_code, elapsed_ms,
                               request_size=None, response_size=None,
                               user_agent=None):
  is_robot = False
  if user_agent is not None:
    # We must not log user agents, but we can store whether or not the
    # user agent string indicates that the requester was a Google bot.
    is_robot = (
        'GoogleBot' in user_agent or
        'GoogleSecurityScanner' in user_agent or
        user_agent == 'B3M/prober')

  fields = (response_status_code, endpoint_name, is_robot)

  server_durations.add(elapsed_ms, fields)
  server_response_status.increment(fields)
  if request_size is not None:
    server_request_bytes.add(request_size, fields)
  if response_size is not None:
    server_response_bytes.add(response_size, fields)
