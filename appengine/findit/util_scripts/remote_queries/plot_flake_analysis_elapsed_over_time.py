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


def plot_and_show(x, y):
  plt.plot(x, y)
  plt.yscale('log')

  plt.show()


def main():
  start = datetime.datetime(2017, 7, 1)
  end = datetime.datetime(2017, 12, 25)

  # Step size of the dates.
  delta_days = 7

  dates = []
  y = []

  current_timestamp = int(
      time.mktime(start.timetuple()) + delta_days * 24 * 60 * 60)
  previous_dt = start
  current_dt = datetime.datetime.fromtimestamp(current_timestamp)
  while current_dt < end:
    current_dt = datetime.datetime.fromtimestamp(current_timestamp)
    dates.append(current_dt)
    analyses = MasterFlakeAnalysis.query(
        MasterFlakeAnalysis.request_time > previous_dt,
        MasterFlakeAnalysis.request_time < current_dt).fetch()
    avg = [(analysis.end_time - analysis.request_time).total_seconds()
           for analysis in analyses if analysis.end_time]

    y.append((sum(avg) + 0.0) / (len(avg) + 0.0) / 60.0 / 60.0)
    current_timestamp = current_timestamp + delta_days * 24 * 60 * 60
    previous_dt = current_dt
    current_dt = datetime.datetime.fromtimestamp(current_timestamp)

  plot_and_show(dates, y)


if __name__ == '__main__':
  main()
