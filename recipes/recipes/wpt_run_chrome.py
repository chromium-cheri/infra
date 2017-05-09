# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Runs all web-platform-tests on stable Chrome then uploads results to GS.

TODO(jeffcarp): Elaborate
"""

import contextlib

# TODO(jeffcarp): update this list once we know what we need
DEPS = [
  'build/chromium',
  'depot_tools/bot_update',
  'depot_tools/gclient',
  'depot_tools/git',
  'recipe_engine/json',
  'recipe_engine/path',
  'recipe_engine/properties',
  'recipe_engine/python',
]


def RunSteps(api):
  # Install Chrome Stable (from CIPD?)
  # Install ChromeDriver (from CIPD?)

  # Install or use gsutil
  # Authorize gclient/gsutil for project wptdashboard

  # Install Xvfb

  # Check out WPT from our mirror

  # Run wrapper script, including steps:
  # 1. Run Xvfb in the background
  Xvfb :99.0 -screen 0 1024x768x16 &

  # 2. Install wptrunner locally
  (cd $wpt_path/tools/wptrunner && pip install -e ./)

  # 3. Run all tests with wptrunner
  wptrunner (--flags)

  # 4. Feed log file through log file organizer (log lines -> json object summary)
  RESULTS_FILENAME="$WPTD_PATH/results-$SHORT_SHA-$PLATFORM_ID.json"
  cat $LOGFILE | grep "test_status" | $WPTD_PATH/run/log_organize.py $RESULTS_FILENAME

  # 5. Upload results to GS
  $GSUTIL_BINARY cp -z json -a public-read $RESULTS_FILENAME $GS_GZ_FILEPATH

  # 6. Stop Xvfb
  kill %1



def GenTests(api):
  # TODO
  pass
  '''
  yield (
      api.test('wpt-export') +
      api.properties(
          mastername='chromium.infra.cron',
          buildername='wpt-export',
          slavename='fake-slave') +
      api.step_data('create PR or merge in-flight PR'))
  '''
