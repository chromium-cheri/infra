# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


from common.base_handler import BaseHandler, Permission
from libs.irc_client import IRCClient

class IRC(BaseHandler):
  PERMISSION_LEVEL = Permission.ADMIN

  def HandleGet(self):
    channel = self.request.get('channel', 'robertocn')
    nick = self.request.get('nick', 'findit')
    message = self.request.get('irc_message', 'Spam, Glorious Spam!')
    with IRCClient(
        'irc.freenode.net', '#' + channel, nick, nick) as i:
      i.SendMessage(message)
