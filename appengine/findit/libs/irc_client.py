# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import socket
import time


# This is the maximum size of an IRC message.
BUFFER_SIZE = 512

# Some hosts take several seconds to send MOTD and joining the channel.
TIMEOUT = 30

# Try to connect this many times before giving up.
RETRIES = 3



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
    self._timeout = 0
    self._retries_left = RETRIES


  def Connect(self):
    assert self._irc is None, 'Already connected'
    self._irc = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    self._irc.connect((self._server_hostname, self._port))
    self._irc.settimeout(TIMEOUT)
    self._irc.sendall('USER {name} {name} {name} : {description}\r\n'.format(
        name=self._nick_name, description=self._description))
    self._irc.sendall('NICK %s\r\n' % self._nick_name)
    self._irc.sendall('JOIN %s\r\n' % self._channel_name)
    self.WaitForJoin()
    self._joined = True
    logging.info('Joined %s on %s', self._channel_name, self._server_hostname)

  def WaitForJoin(self):
    """Wait for confirmation that we joined the channel.

    If we send a message before the sender confirms we joined the channel, the
    message may be dropped.
    """
    while True:
      messages = self._irc.recv(BUFFER_SIZE)
      # Loop through the messages until we find confirmation of joining the
      # channel.
      for message in messages.splitlines():
        try:
          _prefix, _sequence, nick, at, channel, _ = message.split(' ', 5)
          if (nick == self._nick_name
              and at == '@'
              and channel == self._channel_name):
            return
        except ValueError:  # The message had a different format, ignore.
          continue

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
    # There's not much benefit in testing this branch.
    if self._irc:  # pragma: no branch
      self._irc.close()

  def __enter__(self):
    while True:
      try:
        self.Connect()
        return self
      except socket.timeout:
        self._retries_left -= 1
        self.Disconnect()
        self._irc = None
        if self._retries_left < 1:
          raise

  def __exit__(self, _exc_type, _exc_val, _exc_tb):
    self.Disconnect()
