# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import socket


class IRCClient(object):
  """A numb IRC client to connect and send a message to a IRC channel."""

  def __init__(self, server_hostname, channel_name,
               nick_name, description, port=6667):
    self._server_hostname = server_hostname
    self._channel_name = channel_name
    self._nick_name = nick_name
    self._description = description
    self._port = port
    self._joined = False
    self._irc = None

  def Connect(self):
    assert self._irc is None, 'Already connected'
    self._irc = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    self._irc.connect((self._server_hostname, self._port))
    self._irc.sendall('USER {name} {name} {name} : {description}\r\n'.format(
        name=self._nick_name, description=self._description))
    self._irc.sendall('NICK %s\r\n' % self._nick_name)
    self._irc.sendall('JOIN %s\r\n' % self._channel_name)
    self._joined = True
    self._irc.recv(4086)  # no-op, just drain the data.
    logging.info('Joined %s on %s', self._channel_name, self._server_hostname)

  def SendMessage(self, message, receiver=None):
    assert self._irc is not None, 'Not connected yet!'
    receiver = receiver or self._channel_name
    self._irc.sendall('PRIVMSG {receiver} :{message}\r\n'.format(
        receiver=receiver, message=message))
    logging.info('Message sent to %s: %s', receiver, message)

  def Disconnect(self):
    if self._joined:
      self._irc.sendall('PART %s\r\n' % self._channel_name)
      self._irc.sendall('QUIT\r\n')
      logging.info('Leave %s, and quit', self._channel_name)
    if self._irc:
      self._irc.close()

  def __enter__(self):
    self.Connect()
    return self

  def __exit__(self, _exc_type, _exc_val, _exc_tb):
    self.Disconnect()


if __name__ == '__main__':
  with IRCClient('irc.freenode.net', '#chromium', 'findit', 'CulpritFinder') as i:
    i.SendMessage('testing, please ignore', 'stgao')
    i.SendMessage('testing, please ignore')

  print ''
  import pdb; pdb.set_trace()
