# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Client library to interact with isolate API."""

import base64
import inspect
import json
import zlib

from gae_libs.caches import CompressedMemCache
from infra_api_clients import http_client_util
from libs.cache_decorator import Cached

MISSING_PARAMS = 2000
_CACHE_EXPIRE_TIME_SECONDS = 24 * 60 * 60


def ProcessRetrievedContent(file_content, http_client):
  """Downloads file from isolated server or process it directly.

  If there is a url provided, send get request to that url to download;
  else the log would be in content so use it directly.
  """
  json_content = json.loads(file_content)
  file_url = json_content.get('url')
  get_content = None
  error = None
  if file_url:
    get_content, error = http_client_util.SendRequestToServer(
        file_url, http_client)
  elif json_content.get('content'):
    get_content = base64.b64decode(json_content['content'])
  return zlib.decompress(get_content) if get_content else None, error


def _ResponseFromIsolateKeyGenerator(func, args, kwargs, namespace=None):
  """Uses digest to generate a key to a cached response from isolate.

  Args:
    func (function): An arbitrary function.
    args (list): Positional arguments passed to ``func``.
    kwargs (dict): Keyword arguments passed to ``func``.
    namespace (str): A prefix to the key for the cache.

  Returns:
    A string to represent a call to the given function with the given arguments.
  """
  params = inspect.getcallargs(func, *args, **kwargs)
  digest = (params.get('isolated_data') or {}).get('digest')
  if not digest:
    return None
  return '%s-%s' % (namespace, digest)


@Cached(
    CompressedMemCache(),
    namespace='Response-from-isolate',
    expire_time=_CACHE_EXPIRE_TIME_SECONDS,
    key_generator=_ResponseFromIsolateKeyGenerator)
def FetchFileFromIsolatedServer(isolated_data, http_client):
  """Sends POST request to isolated server and returns response content.
  Args:
    isolated_data (dict): post data to send to isolate. Its format is like:
      {
          'digest': '9749ed15f7b696dcf6657e8bee85d0b8e924c698',
          'namespace': 'default-gzip',
          'isolatedserver': 'https://isolateserver.appspot.com'
      }
    http_client(RetryHttpClient): http client to send the request.
  """
  if not isolated_data:
    return None, {'code': MISSING_PARAMS, 'message': 'Missing isolated_data.'}

  post_data = {
      'digest': isolated_data['digest'],
      'namespace': {
          'namespace': isolated_data['namespace']
      }
  }
  url = '%s/api/isolateservice/v1/retrieve' % isolated_data['isolatedserver']

  file_content, error = http_client_util.SendRequestToServer(
      url, http_client, post_data=post_data)

  if error:
    return None, error
  # GET Request to get file.
  return ProcessRetrievedContent(file_content, http_client)