# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""An example of using Remote API to query datastore on live App Engine."""

import datetime
import os
import sys

# Append path of Findit root directory to import remote_api.
_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
sys.path.insert(0, _FINDIT_DIR)

# During importing, sys.path will be setup appropriately.
from local_libs import remote_api  # pylint: disable=W
# Set up the Remote API to use services on the live App Engine.
remote_api.EnableFinditRemoteApi()

from common.waterfall import failure_type
from model.wf_analysis import WfAnalysis
from model import result_status

query = WfAnalysis.query(
    WfAnalysis.result_status == result_status.FOUND_UNTRIAGED,
    WfAnalysis.build_start_time >= datetime.datetime(2019, 1, 1, 0, 0, 0))

builders = set()

timeout = datetime.datetime.now() + datetime.timedelta(seconds=15)
it = query.iter()
for a in it:
  print '.',
  sys.stdout.flush()
  if (a.build_failure_type == failure_type.COMPILE and
      a.builder_name not in builders):
    print ''
    print a.builder_name
    builders.add(a.builder_name)
    print datetime.datetime.now() - timeout
  if timeout < datetime.datetime.now():
    print "Reached end of allowed time, dumping results early"
    break
  if not it.probably_has_next():
    print "Reached end of results in query, dumping full results"
    break

with open('whitelist.txt', 'w') as f:
  f.writelines(b + '\n' for b in sorted(builders))
