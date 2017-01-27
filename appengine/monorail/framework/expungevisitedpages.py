# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Classes to handle cron requests to expunge users' hotlists/issues visited."""

import logging
import time

from framework import jsonfeed

class ExpungeVisitedHotlists(jsonfeed.InternalTask):

  """Look for users with more than 10 visited hotlists and deletes extras."""

  def HandleRequest(self, mr):
    """."""
    tbl = self.serivces.user_svc.recent_hotlists_tbl
    user_id_rows = tbl.Select(mr.cnxn, cols=['user_id'])
    user_ids = list(set([row[0] for row in user_id_rows]))

    for user_id in user_ids:
      viewed_hotlist_rows = tbl.Select(
          mr.cnxn, cols=[], user_id=user_id, order_by=[('viewed', [])])
      if len(viewed_hotlist_rows) > 10:
        cut_off_date = viewed_hotlist_rows[9][2]
        tbl.Delete(
            mr.cnxn, user_id=user_id, where=[('viewed < ', [cut_off_date])])
