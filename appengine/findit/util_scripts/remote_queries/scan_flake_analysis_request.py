# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os
import sys

sys.path.insert(0, os.path.join(os.path.dirname(__file__), os.path.pardir, os.path.pardir))

from local_libs import remote_api  # pylint: disable=W

from google.appengine.ext import ndb
from model.flake.flake_analysis_request import FlakeAnalysisRequest

# Set up the Remote API to use services on the live App Engine.
remote_api.EnableRemoteApi(app_id='findit-for-me')

flake_reports = {}  # maps from CQ flaky test name to a list of report times.
root_model = FlakeAnalysisRequest._GetRootModel()

more = True
cursor = None
while more:
  # Get the keys of latest version of FlakeAnalysisRequest for the same test.
  results, cursor, more = root_model.query().fetch_page(500, start_cursor=cursor)
  print 'Processing %d records' % len(results)
  keys = []
  for result in results:
    version = result.current
    key = ndb.Key(FlakeAnalysisRequest, version, parent=result.key)
    keys.append(key)

  # Read effective records.
  flakes = ndb.get_multi(keys)
  count = 0
  for flake in flakes:
    if flake.is_step:
      continue
    cq_steps = [s for s in flake.build_steps if s.on_cq]
    if not cq_steps:
      continue
    flake_reports[flake.name] = [s.reported_time for s in cq_steps]
    count += 1
  print 'Adding %d' % count

print len(flake_reports)
