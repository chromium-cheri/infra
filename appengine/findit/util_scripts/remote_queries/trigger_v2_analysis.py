# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""An example of using Remote API to query datastore on live App Engine."""

import json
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

from gae_libs import appengine_util
from google.appengine.api import taskqueue

if len(sys.argv) != 3:
  print ('Usage: %s <builder_id> <build_id>\n'
         'Where <builder_id> is in the format '
         '"luci.<project>.<bucket>/<builder_name>"\n'
         '  e.g. "luci.chromium.ci/Linux Builder".\n'
         'And <build_id> is a buildbucket build_id such as '
         '"8901932875589541680"' % sys.argv[0])
  sys.exit(1)

# Parse arguments
_script, builder_id, build_id = sys.argv[:3]
project_bucket, builder_name = builder_id.split('/')
_luci, project, bucket = project_bucket.split('.')

taskqueue.add(
    name='buildfailure-%s-manual' % build_id,
    url='/findit/internal/v2/task/build-completed',
    payload=json.dumps({
        'project': project,
        'bucket': bucket,
        'builder_name': builder_name,
        'build_result': 'FAILED',
    }),
    target=appengine_util.GetTargetNameForModule('findit-backend'),
    queue_name='failure-detection-queue')
