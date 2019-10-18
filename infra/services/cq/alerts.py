#!/usr/bin/env python
# Copyright (c) 2012 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Send automated email alerts."""

import datetime
import logging
import os
import re
import smtplib
import socket
import sys
import threading
import traceback
from email.mime import multipart
from email.mime import text

from infra_libs.time_functions import zulu as ilzulu

from infra_internal.services.cq import zulu


_SCRIPT_DIR = os.path.dirname(os.path.abspath(__file__))

_SUPPRESS_INTERVAL = datetime.timedelta(minutes=10)

_TO_ADDRESSES = [
  'chrome-infra-cq-alerts@google.com',
]
_WARNING_TO_ADDRESSES = _TO_ADDRESSES
# This must be a google.com address to post to
# chrome-infra-cq-alerts@google.com.  See also http://crbug.com/618273.
_FROM_ADDRESS = 'chrome-infra-cq-alerts@google.com'
_REPLY_TO_ADDRESS = _FROM_ADDRESS
_SMTP_RELAY = 'ns1.golo.chromium.org'

_last_alerts_lock = threading.Lock()
_last_alerts_time = {}


def IsProductionHost():
  """Return True if running on production machine."""
  return bool(re.match(r'cq\d?\.golo\.chromium\.org$', socket.getfqdn()))


def SendAlert(subject, message, alert_key=None, fmt_exc=False, fmt_stack=False):
  _SendEmail(subject, message, _TO_ADDRESSES, alert_key,
             fmt_exc, fmt_stack)


def SendWarning(subject, message, alert_key=None, fmt_exc=False,
                fmt_stack=False):
  _SendEmail(subject, message, _WARNING_TO_ADDRESSES, alert_key,
             fmt_exc, fmt_stack)


def _SendEmail(subject, message, _TO_ADDRESSES, alert_key, fmt_exc, fmt_stack):
  """Sends an alert to troopers.

  Args:
    fmt_stack: if True, add stacktrace from point of invocation to alert.
    fmt_exc: if True, add current exception and its stacktrace to alert.
             This method should only be called from an exception handler.
             It is similar to logging.exception.

  Use the golo smtp relay to prevent accidental leaks from local checkouts.
  """
  current_time = zulu.now()
  if fmt_exc:
    # This works even if there are no exceptions as format_exc returns None.
    message = "%s\nException:\n%s" % (message, traceback.format_exc())
  if fmt_stack:
    # This function is called by either SendAlert or SendWarning,
    # so skip 2 frames from the stacktrace.
    frames = traceback.extract_stack()[:-2]
    stack_trace = ''.join(traceback.format_list(frames))
    message = "%s\nStack trace:\n%s" % (message, stack_trace)
  if alert_key:
    with _last_alerts_lock:
      last_alert_time = _last_alerts_time.get(alert_key, zulu.EPOCH)
      if current_time - last_alert_time <= _SUPPRESS_INTERVAL:
        logging.info('Suppress alert "%s" for %s.', subject, alert_key)
        return
      else:
        _last_alerts_time[alert_key] = current_time

  if not IsProductionHost():
    logging.warning('\n  '.join([
        'Would send alert if running in production.',
        'Subject: %s' % subject, ''] + message.splitlines()[:20]))
    return

  hostname = socket.getfqdn()
  logging.warning('Sending alert (%s): %s', subject, message)
  message_header = '\n'.join('%s: %s' % kv for kv in [
      ('host', hostname),
      ('script', _SCRIPT_DIR),
      ('cwd', os.getcwd()),
      ('argv', sys.argv),
      ('time', ilzulu.to_zulu_string(current_time)),
  ])

  email = multipart.MIMEMultipart()
  email['from'] = _FROM_ADDRESS
  email['to'] = ', '.join(_TO_ADDRESSES)
  email['reply-to'] = _REPLY_TO_ADDRESS
  email['subject'] = '[cq alert] %s' % subject
  email.attach(text.MIMEText('%s\n\n%s' % (message_header, message)))

  try:
    # TODO(tandrii): ideally this should happen async to avoid blocking CQ if
    # SMTP server is hanging.
    server = smtplib.SMTP(_SMTP_RELAY)
    server.sendmail(_FROM_ADDRESS, _TO_ADDRESSES, email.as_string())
    server.quit()
  except:  # pylint: disable=bare-except
    logging.exception('failed to send email alert')
