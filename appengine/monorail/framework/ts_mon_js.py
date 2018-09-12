# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""ts_mon JavaScript handler.
"""

from infra_libs import ts_mon

class MonorailTSMonJSHandler(ts_mon.TSMonJSHandler):
  metrics = [
    ts_mon.GaugeMetric('frontend/cumulative_test', 'Cumulative metric test',
        field_spec=[ts_mon.StringField('client_id')])]
