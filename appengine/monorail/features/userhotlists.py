# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Page for showing a user's hotlists."""

from features import hotlist_views
from framework import servlet


class UserHotlists(servlet.Servlet):
  """Servlet to display all of a user's hotlists."""

  _PAGE_TEMPLATE = 'features/user-hotlists.ezt'

  def GatherPageData(self, mr):
    hotlists = self.services.features.GetHotlistsByUserID(
        mr.cnxn, mr.viewed_user_auth.user_id)
    views = [hotlist_views.HotlistView(
        hotlist_pb, mr.auth.user_id, mr.viewed_user_auth.user_id)
        for hotlist_pb in hotlists]

    return {
        'hotlists': [hotlist_view for hotlist_view in views
                     if hotlist_view.visible],
        'user_tab_mode': 'st6',
        }
