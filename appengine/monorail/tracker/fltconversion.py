# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""FLT task to be manually triggered to convert launch issues."""

import logging

import settings

from framework import servlet

class FLTConvert(jsonfeed.JsonFeed):
  """FLTConvert converts current Type=Launch issues into Type=FLT-Launch."""

  def AssertBasePermission(self, mr):
    super(FLTConvert, self).AssertBasePermission(mr)
    if not mr.auth.user_pb.is_side_admin:
      raise permissions.PermissionException(
          'Only site admins may trigger issue conversion')

  def HandleRequest(self, _mr):
    """ ."""

    logging.info(settings.app_id)
