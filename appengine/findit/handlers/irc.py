# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


from common.base_handler import BaseHandler, Permission
from libs.irc_client import IRCClient

class IRC(BaseHandler):
  PERMISSION_LEVEL = Permission.ADMIN

  def HandleGet(self):
    with IRCClient(
        'irc.freenode.net', '#chromium', 'findit', 'CulpritFinder') as i:
      i.SendMessage('stgao: testing, please ignore')
