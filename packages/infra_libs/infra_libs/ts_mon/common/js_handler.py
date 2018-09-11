# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

import json
import webapp2

from ts_mon.interface import flush


class TSMonJSHandler(webapp2.RequestHandler):

  """Use this class by superclassing it and overriding self.metrics with
  metrics from ts_mon.common.metrics."""

  # key: metric.name, value: metric
  metrics = {}

  # TODO(CL): Unit tests.
  def get(self):
    """Returns a JSON response of all the metrics."""
    self.response.headers['Content-Type'] = 'application/json'
    json.dump([
      {
        name: metric.name,
      }
      for _, metric in metrics.iteritems()
    ], self.response)

  # TODO(CL): Unit tests.
  def post(self):
    """POST expects a JSON body that's a dict of key: metric.name and
    value: the value to which to set the metric.
    {
      metric_name: value
    }

    [Important!] The user of this library is responsible for validating XSRF
    tokens.
    """
    # TODO(CL): how do we let users define their own XSRF handling?

    body = json.loads(self.request.body)
    # TODO(CL): Maybe xsrf handling here

    for name, value in body.metrics.iteritems():
      if name not in self.metrics:
        self.response.set_status(400)
        self.response.write('Metric "%s" is not defined.' % name)

      metric.set(value)

    self.response.write('Wrote some metrics')
    # TODO(CL): Verify this is the correct metric to call
    flush()
