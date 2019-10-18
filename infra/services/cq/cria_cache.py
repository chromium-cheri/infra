# Copyright (c) 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Caching proxy for Chrome Infra Auth."""

import collections
import datetime
import logging
import threading
import urllib

from infra_internal.services.cq import errors
from infra_internal.services.cq import service_util
from infra_internal.services.cq import zulu


class CachingCrIAProxy(object):
  """Caching proxy for Chrome Infra Auth membership requests.

  See https://chrome-infra-auth.appspot.com/ for more details.
  """

  # The duration after which cached CIA membership entry is invalidated.
  MEMBERSHIP_MAX_VALIDITY = datetime.timedelta(seconds=600)

  # Maximum number of entries in CIA membership cache.
  # Upper estimate for RAM impact for each cached item: 1K
  #   1 item = 7 python objects, including 2 arbitrary strings.
  MEMBERSHIP_MAX_SIZE = 4000

  def __init__(self, hostname, credential_file,
               max_validity=None, max_size=None):
    self._hostname = hostname
    self._credential_file = credential_file
    self._lru = collections.OrderedDict()
    self._lock = threading.RLock()
    self._max_validity = max_validity or self.MEMBERSHIP_MAX_VALIDITY
    self._max_size = max_size or self.MEMBERSHIP_MAX_SIZE
    assert self._max_validity.total_seconds() > 0, self._max_validity
    assert self._max_size > 0, self._max_size
    self.error_manager = errors.ErrorManager('chrome-infra-auth')

  @errors.track_exceptions
  def _is_member_rpc(self, group, identity):
    with service_util.lease(
        self._hostname, 'auth', 'v1', self._credential_file) as client:
      result = client.membership(
          group=group,
          identity=identity
      ).execute(num_retries=5)['is_member']
      logging.debug('cria_is_member(%s, %s) = %r', identity, group, result)
      return bool(result)

  def is_member(self, group, identity):
    now = zulu.now()
    with self._lock:
      try:
        return self._get(group, identity, now)
      except KeyError:
        pass
    result = self._is_member_rpc(group, identity)
    with self._lock:
      self._set(group, identity, now, result)
    return result

  def _get(self, group, identity, now):
    key = (group, identity)
    when, result = self._lru.pop(key)
    if now - when < self._max_validity:
      # Set the item back into the cache to move it to the beginning of the
      # OrderedDict and therefore mark it as most-recently used.
      self._lru[key] = (when, result)
      return result
    raise KeyError

  def _set(self, group, identity, when, result):
    if len(self._lru) >= self._max_size:
      self._lru.popitem(last=False)  # pop oldest entry.
    key = (group, identity)
    self._lru[key] = (when, result)

  def make_group_url(self, group):
    return 'https://%s/auth/groups/%s' % (self._hostname, urllib.quote(group))


class Fake(CachingCrIAProxy):
  """Fake is a caching CrIA proxy which allows mocking RPCs."""
  def __init__(self, memberships=None, max_validity=None, max_size=None):
    super(Fake, self).__init__(
        hostname='host', credential_file='creds',
        max_validity=max_validity, max_size=max_size)
    self._memberships = memberships or {}
    self._failures = []

  def clear_cache(self):
    with self._lock:
      self._lru.clear()

  def set_memberships(self, memberships):
    """Updates memberships as {group: [identity1, identity2, ...]}."""
    with self._lock:
      self._memberships = memberships

  def inject_rpc_failures(self, exception, count=1):
    """Make the next |count| calls to is_member raise given |exception|."""
    with self._lock:
      self._failures = [exception] * count

  # This method overrides parent class one.
  @errors.track_exceptions
  def _is_member_rpc(self, group, identity):
    with self._lock:
      if self._failures:
        raise self._failures.pop()
      return identity in self._memberships.get(group, [])
