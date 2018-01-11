# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from monorail_api import IssueTrackerAPI

from common import monitoring
from gae_libs import appengine_util
from gae_libs.handlers.base_handler import BaseHandler, Permission


CLIENT_TO_METRIC_TO_QUERY = {
    'clusterfuzz': {
        'wrong_cls':
            ('Test=Predator-Auto-Components '
             'Test=Predator-Wrong-Components opened>today-1'),
        'wrong_components':
            ('Test=Predator-Auto-Owner Test=Predator-Wrong-CLs '
             'opened>today-1')
    }
}


class UpdateMonorailMetrics(BaseHandler):
  PERMISSION_LEVEL = Permission.APP_SELF

  def HandleGet(self):
    """Update the metrics based on monorail bugs."""
    issue_tracker_api = IssueTrackerAPI(
        'chromium', use_staging=appengine_util.IsStaging())

    for client, metric_to_query in CLIENT_TO_METRIC_TO_QUERY.iteritems():
      for metric, query in metric_to_query.iteritems():
        issues = issue_tracker_api.getIssues(query)
        print 'issues', len(issues), 'client_id', client, 'metric', metric
        getattr(monitoring, metric).increment_by(
            len(issues), {'client_id': client})
