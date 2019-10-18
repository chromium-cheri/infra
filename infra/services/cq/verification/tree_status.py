# coding=utf8
# Copyright (c) 2012 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Postpone commits until the tree is open."""

import calendar
import json
import logging
import re
import ssl
import time
import urllib2

from infra_internal.services.cq.verification import base


def _time():
  # For mocking in tests.
  return time.time()


class TreeStatusVerifier(base.Verifier):
  """Checks the tree status before allowing a commit."""
  def __init__(self, tree_status_url, attempt):
    super(TreeStatusVerifier, self).__init__(
        'tree status', attempt, base.VerifierState.SUCCEEDED)
    self._tree_status_url = tree_status_url
    self._postpone_message = None

  @classmethod
  def from_config(cls, config, rpc_clients, attempt):
    return cls(config.url, attempt)

  def update(self):
    pass

  def postpone(self):
    """Determine whether to postpone committing.

    Postponing should occur when the tree is already closed or an error occurs
    when requesting the status. In these cases, the commit should be postponed,
    so postpone returns True.

    Returns:
      True if the commit should be postponed, False otherwise
    """
    if self._attempt.mode != self._attempt.Mode.FULL_RUN:
      return False
    if base.should_skip_tree_checks(self._attempt):
      return False

    # Doing this per each attempt independently is stupid,
    # TODO(tandrii): this should really be cached across all CLs.
    try:
      logging.debug('Fetching tree status for %s from %s',
                    self._attempt, self._tree_status_url)
      url = self._tree_status_url.rstrip('/') + '/current?format=json'
      req = urllib2.Request(url)
      req.add_header('User-Agent', 'Commit-Queue Service')
      item = json.load(urllib2.urlopen(req))
      # Convert datetime string to epoch.
      # The time is returned in UTC.
      x = time.strptime(item['date'].split('.', 1)[0], '%Y-%m-%d %H:%M:%S')
      item['date'] = calendar.timegm(x)
      if item['general_state'] not in ['open', 'throttled']:
        logging.info(
            'Not committing %s because the tree was closed %ds ago',
            self._attempt, int(_time() - item['date']))
        self._postpone_message = u'Tree is currently not open: %s' % (
            item['message'])
        return True

      logging.debug('%s is not blocked on tree status - the tree is open',
                    self._attempt)
      self._postpone_message = None
      return False
    except (ssl.SSLError, urllib2.URLError, IOError, ValueError):
      logging.exception(
          'Not committing %s because failed to fetch tree status: %s',
          self._attempt, url)
      self._postpone_message = u'CQ failed to check tree status at %s' % (
          self._tree_status_url)
      return True

  def why_postpone(self):
    return self._postpone_message
