# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""ts_mon JavaScript handler.
"""

from infra_libs import ts_mon

from framework import xsrf

class MonorailTSMonJSHandler(ts_mon.TSMonJSHandler):
  metrics = {
    'frontend/cumulative_test': ts_mon.GaugeMetric(
        'frontend/cumulative_test', 'Cumulative metric test',
        field_spec=[ts_mon.StringField('client_id')]),
    'frontend/boolean_test': ts_mon.BooleanMetric(
        'frontend/boolean_test', 'Boolean metric test',
        field_spec=[ts_mon.StringField('client_id')]),
  }

  def xsrf_is_valid(self, body):
    """This method expects the body dictionary to include two fields:
    `token` and `user_id`.
    """
    return xsrf.ValidateToken(body.token, body.user_id, xsrf.XHR_SERVLET_PATH)
