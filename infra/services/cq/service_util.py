# coding=utf8
# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Utility functions to access app service APIs."""

import collections
import contextlib
import httplib2
import logging
import os
import Queue
import threading

import attr

import apiclient

from infra_libs import httplib2_utils
from infra_libs import luci_auth

from infra_internal.services.cq import constants


@attr.s(frozen=True)
class RPCClients(object):
  status_app = attr.ib(default=None)  # async_push.AsyncPush
  code_review = attr.ib(default=None) # gerrit_util.Gerrit
  buildbucket = attr.ib(default=None) # buildbucket_util.BuildbucketAsyncWrapper
  cria = attr.ib(default=None)        # cria_cache.CachingCrIAProxy


@contextlib.contextmanager
def lease(app_host, api_name, api_version, creds_file, metric_name=None):
  """Lease oauth2client in thread-safe way to be used with context manager.

  Arguments:
    metric_name: (string) or None. If not given, api_name is used instead.


  As of May 2019, CQ is using this to talk only to other LUCI services:
   * status_app, part of CQ.
   * Buildbucket
   * Chrome Infra Auth (aka CrIA)
  TODO(crbug.com/944108): emit  X-Luci-Project header here.
  """
  if not metric_name:
    metric_name = api_name

  key = _CacheKey(app_host, api_name, api_version, creds_file, metric_name)
  with _cached_client_pools_lock:
    pool = _matching_preinstalled_pool(key)
    if pool is None:
      pool = _cached_client_pools[key]
  try:
    s = pool.get_nowait()
  except Queue.Empty:
    s = _CachedService(key)
  try:
    yield s.client
  finally:
    pool.put(s)


_DISCOVERY_URL_TEMPLATE = (
    'https://%s/_ah/api/discovery/v1/apis/{api}/{apiVersion}/rest')


def _get_discovery_url(app_host):
  return _DISCOVERY_URL_TEMPLATE % app_host


_CacheKey = collections.namedtuple(
    '_CacheKey', 'app_host, api_name, api_version, creds_file, metric_name')


class _CachedService(object):
  """Encapsulates client for Cloud Endpoints service with auth handling."""

  def __init__(self, key):
    logging.debug('Creating service for %s', key)
    self._key = key
    if luci_auth.available():  # pragma: no-cover
      http = httplib2_utils.InstrumentedHttp(
          name=key.metric_name,
          timeout=constants.DEFAULT_SOCKET_TIMEOUT.total_seconds())
      self._http = luci_auth.LUCICredentials().authorize(http)
    else:
      # `get_authenticated_http` expects `credentials_filename` relative to
      # `service_accounts_creds_root`.
      creds_root, creds_file = os.path.split(os.path.abspath(key.creds_file))
      self._http = httplib2_utils.get_authenticated_http(
          credentials_filename=creds_file,
          service_accounts_creds_root=creds_root,
          http_identifier=key.metric_name,
          timeout=constants.DEFAULT_SOCKET_TIMEOUT.total_seconds())

    self._client = apiclient.discovery.build(
        key.api_name,
        key.api_version,
        http=self._http,
        discoveryServiceUrl=_get_discovery_url(key.app_host))

  @property
  def client(self):
    return self._client


_cached_client_pools_lock = threading.RLock()
_cached_client_pools = collections.defaultdict(Queue.Queue)
_preinstalled_pools = {}   # See `with_client`.


@contextlib.contextmanager
def with_client(client, *match_lease_args):
  """Context which installs client for |lease| calls to use.

  If any match_lease_args are given, only lease calls with matching args
  will be using provided fake client.

  Expected use is in tests:

      def rpc_being_tested():
        with service_util.lease('luci-config.appspot.com', 'config', 'v1',
                                CREDS) as client:
          return client.rpc_method()

      def test():
        fake = mock.Mock()
        fake.rpc_method.return_value = 'foo'
        with service_util.with_client(fake, 'luci-config.appspot.com'):
          self.assertEqual(rpc_being_tested(), 'foo')

  """
  with _cached_client_pools_lock:
    pid = max(_preinstalled_pools) + 1 if _preinstalled_pools else 0
    _preinstalled_pools[pid] = (match_lease_args, _PreinstalledPool(client))
  try:
    yield
  finally:
    with _cached_client_pools_lock:
      _preinstalled_pools.pop(pid)


def _matching_preinstalled_pool(key):
  with _cached_client_pools_lock:
    for partial_key, pool in _preinstalled_pools.itervalues():
      assert len(partial_key) <= len(key)
      if key[:len(partial_key)] == partial_key:
        return pool
  return None


class _PreinstalledPool(object):
  @attr.s(frozen=True)
  class Service(object):
    client = attr.ib()

  def __init__(self, client):
    self._service = self.Service(client)
  def get_nowait(self):
    return self._service
  def put(self, _):
    pass
