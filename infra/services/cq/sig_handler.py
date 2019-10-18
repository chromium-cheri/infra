# Copyright (c) 2012 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import signal
import threading


_OK_HANDLERS = set((
    signal.SIG_DFL,
    signal.SIG_IGN,
    signal.default_int_handler,
))

# Only manipulated on the main thread, so it doesn't need a lock.
_PREV_HANDLERS = {}

_SET_SIGNALS = set()


def _handler(signal_num, _):
  _SET_SIGNALS.add(signal_num)
  signal.signal(signal_num, _PREV_HANDLERS[signal_num])
  logging.warn(
      '\n'
      'Just got signal #%d'
      'commit-queue will exit at the end of this processing loop.\n'
      'Hit Ctrl-C again to exit immediately.', signal_num
  )


def get_triggered_signals():
  assert isinstance(threading.current_thread(), threading._MainThread), \
      'must be called from main thread only!'
  return _SET_SIGNALS


def install_handlers(*signal_numbers):
  for signal_num in signal_numbers:
    cur_handler = signal.getsignal(signal_num)
    if cur_handler == _handler:
      continue

    assert cur_handler in _OK_HANDLERS, \
        'A signal handler is already installed for signal %d' % signal_num

    _PREV_HANDLERS[signal_num] = cur_handler
    signal.signal(signal_num, _handler)
