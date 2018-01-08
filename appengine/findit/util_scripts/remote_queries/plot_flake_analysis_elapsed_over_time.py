# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import os
import sys

_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
_THIRD_PARTY_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir, 'third_party')
sys.path.insert(1, _FINDIT_DIR)
sys.path.insert(0, _THIRD_PARTY_DIR)

from local_libs import remote_api
# Activate us as findit prod.
remote_api.EnableRemoteApi(app_id='findit-for-me')

import time
import datetime

from model.flake.master_flake_analysis import MasterFlakeAnalysis

import numpy as np
import matplotlib.pyplot as plt
import matplotlib.dates as mdates


def plot_and_show(pairs):
  desc = []
  for x, y, z in pairs:
    desc.append(z)
    plt.plot(x, y)

  plt.legend(desc, loc='upper left')
  plt.ylabel('time (minutes)')
  plt.show()


def main():
  start = datetime.datetime(2017, 8, 1)
  end = datetime.datetime(2018, 1, 1)

  # Step size of the dates.
  delta_days = 7

  nothing_found_dates = []
  regression_found_dates = []
  culprit_found_dates = []

  nothing_found_y = []
  regression_found_y = []
  culprit_found_y = []

  current_timestamp = int(
      time.mktime(start.timetuple()) + delta_days * 24 * 60 * 60)
  previous_dt = start
  current_dt = datetime.datetime.fromtimestamp(current_timestamp)
  while current_dt < end:
    current_dt = datetime.datetime.fromtimestamp(current_timestamp)
    analyses = MasterFlakeAnalysis.query(
        MasterFlakeAnalysis.request_time > previous_dt,
        MasterFlakeAnalysis.request_time < current_dt).fetch()

    nothing_found = []
    regression_range_found = []
    culprit_found = []
    for analysis in analyses:
      if (not analysis.data_points or not analysis.start_time or
          not analysis.end_time):
        continue

      if len(analysis.data_points) <= 1:
        if current_dt not in nothing_found_dates:
          nothing_found_dates.append(current_dt)
        nothing_found.append(analysis)
      elif (analysis.suspected_flake_build_number is not None and
            analysis.culprit_urlsafe_key is None):
        if current_dt not in regression_found_dates:
          regression_found_dates.append(current_dt)
        regression_range_found.append(analysis)
      elif analysis.culprit_urlsafe_key:
        if current_dt not in culprit_found_dates:
          culprit_found_dates.append(current_dt)
        culprit_found.append(analysis)

    avg = [(analysis.end_time - analysis.request_time).total_seconds()
           for analysis in nothing_found if analysis.end_time]
    if avg:
      nothing_found_y.append((sum(avg) + 0.0) / (len(avg) + 0.0) / 60.0 / 60.0)

    avg = [(analysis.end_time - analysis.request_time).total_seconds()
           for analysis in regression_range_found if analysis.end_time]
    if avg:
      regression_found_y.append(
          (sum(avg) + 0.0) / (len(avg) + 0.0) / 60.0 / 60.0)

    avg = [(analysis.end_time - analysis.request_time).total_seconds()
           for analysis in culprit_found if analysis.end_time]
    if avg:
      culprit_found_y.append((sum(avg) + 0.0) / (len(avg) + 0.0) / 60.0 / 60.0)

    current_timestamp = current_timestamp + delta_days * 24 * 60 * 60
    previous_dt = current_dt
    current_dt = datetime.datetime.fromtimestamp(current_timestamp)

  plot_and_show([(nothing_found_dates, nothing_found_y,
                  'nothing found'), (regression_found_dates, regression_found_y,
                                     'regression range found'),
                 (culprit_found_dates, culprit_found_y, 'culprit found')])


if __name__ == '__main__':
  main()
