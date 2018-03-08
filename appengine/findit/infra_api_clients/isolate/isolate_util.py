# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Client library to interact with isolate API."""

import base64
import json
import logging
import zlib

from common import http_client_util

MISSING_PARAMS = 2000


def _FetchFileFromIsolatedServer(isolated_data, http_client):
  """Sends POST request to isolated server and returns response content.

  This function is used for fetching
    1. hash code for the file,
    2. the redirect url.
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

  return http_client_util.SendRequestToServer(
      url, http_client, post_data=post_data)


def _ProcessRetrievedContent(file_content, http_client):
  """Downloads file from isolated server or process it directly.

  If there is a url provided, send get request to that url to download log;
  else the log would be in content so use it directly.
  """
  json_content = json.loads(file_content)
  file_url = json_content.get('url')
  if file_url:
    get_content, _ = http_client_util.SendRequestToServer(file_url, http_client)
  elif json_content.get('content'):
    get_content = base64.b64decode(json_content['content'])
  else:
    get_content = None  # Just for precausion.
  try:
    return json.loads(zlib.decompress(get_content)) if get_content else None
  except ValueError:
    logging.info(
        'swarming result is invalid: %s' % zlib.decompress(get_content))
    return None


def DownloadFileFromIsolatedServer(isolated_data,
                                   http_client,
                                   file_name='output.json'):
  """Downloads file and returns the json object.

  The basic steps to get test results are:
  1. Use isolated_data to get hash to file,
  2. Use hash from step 1 to get test results.

  But in each step, if the returned content is too big, we may not directly get
  the content, instead we get a url and we need to send an extra request to the
  url. This is handled in _ProcessRetrievedContent.
  """
  # First POST request to get hash for the file.
  content, error = _FetchFileFromIsolatedServer(isolated_data, http_client)
  if error:
    return None, error

  processed_content = _ProcessRetrievedContent(content, http_client)
  file_hash = processed_content.get('files', {}).get(
      file_name, {}).get('h') if processed_content else None
  if not file_hash:
    return None, None

  # Second POST request to get the redirect url for the file.
  second_isolated_data = {
      'digest': file_hash,
      'namespace': isolated_data['namespace'],
      'isolatedserver': isolated_data['isolatedserver']
  }

  file_content, error = (
      _FetchFileFromIsolatedServer(second_isolated_data, http_client))
  if error:
    return None, error
  # GET Request to get file.
  return _ProcessRetrievedContent(file_content, http_client), None
