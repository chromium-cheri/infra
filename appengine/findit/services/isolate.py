# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json

from infra_api_clients.isolate import isolate_util


def GetAllFileAndHashMappings(isolated_data, http_client):
  """Gets the mapping of all files and their hashes and other info.

  Args:
    isolated_data(dict): A dict of isolated data to query the mapping.
    http_client(RetryHttpClient): Http client to send the request.

  Returns:
    (dict): A dict in the format like:
      {
          'test_a_result': {
              'h': '398430cvdort34f34t',
              ...
          },
           'output.json': {
              'h': '39823d234t34f34t',
              ...
          },
          ...
      }
  """
  content, error = isolate_util.FetchFileFromIsolatedServer(
      isolated_data, http_client)
  if error:
    return None, error
  processed_content, _ = isolate_util.ProcessRetrievedContent(
      content, http_client)
  return json.loads(processed_content).get('files', {}), None


def DownloadFileFromIsolatedServer(isolated_data, http_client, file_name):
  """Downloads file and returns the json object.

  The basic steps to get test results are:
  1. Use isolated_data to get hash to file,
  2. Use hash from step 1 to get the file.

  But in each step, if the returned content is too big, we may not directly get
  the content, instead we get a url and we need to send an extra request to the
  url. This is handled in ProcessRetrievedContent.
  """
  # First POST request to get hash for the file.
  file_hash_mapping, error = GetAllFileAndHashMappings(isolated_data,
                                                       http_client)
  file_hash = file_hash_mapping.get(file_name,
                                    {}).get('h') if file_hash_mapping else None
  if not file_hash:
    return None, error

  # Second POST request to get the redirect url for the file.
  file_isolated_data = {
      'digest': file_hash,
      'namespace': isolated_data['namespace'],
      'isolatedserver': isolated_data['isolatedserver']
  }
  file_content, error = (
      isolate_util.FetchFileFromIsolatedServer(file_isolated_data, http_client))
  if error:
    return None, error
  # GET Request to get file.
  return isolate_util.ProcessRetrievedContent(file_content, http_client)
