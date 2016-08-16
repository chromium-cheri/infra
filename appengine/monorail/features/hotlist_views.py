# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Classes to display hotlists in templates."""

import ezt

from framework import template_helpers


class HotlistView(template_helpers.PBProxy):
  """Wrapper class that makes it easier to display a hotlist via EZT."""

  def __init__(self, hotlist_pb, logged_in_user_id=None, viewed_user_id=None):
    super(HotlistView, self).__init__(hotlist_pb)

    self.visible = ezt.boolean(
        (not hotlist_pb.is_private) or
        (logged_in_user_id in (hotlist_pb.owner_ids + hotlist_pb.editor_ids)))
    if not self.visible:
      return

    self.url = '/u/%d/%d' % (hotlist_pb.owner_ids[0], hotlist_pb.hotlist_id)

    self.role_name = ''
    if viewed_user_id in hotlist_pb.owner_ids:
      self.role_name = 'owner'
      self.url = str(hotlist_pb.hotlist_id)
    elif viewed_user_id in hotlist_pb.editor_ids:
      self.role_name = 'editor'

    self.is_starred = ezt.boolean(logged_in_user_id in hotlist_pb.follower_ids)
