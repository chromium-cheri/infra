# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json

from infra_api_clients.isolate import isolate_util


def GetAllFileAndHashMappings(isolate_output_ref, http_client):
  """Gets the mapping of all files and their hashes and other info.

  Args:
    isolate_output_ref(dict): A dict of isolated data to query the mapping.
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
      isolate_output_ref, http_client)
  return json.loads(content).get('files', {}) if content else None, error


def DownloadFileFromIsolatedServer(isolate_output_ref, http_client, file_name):
  """Downloads file and returns the json object.

  The basic steps to get test results are:
  1. Use isolate_output_ref to get hash to file,
  2. Use hash from step 1 to get the file.

  Args:
    isolate_output_ref(dict): Outputs ref to get mapping from files to hashes.
    http_client(FinditHttoClient): Http client to send requests.
    file_name(str): name of the file to get from isolate.
  """
  # First POST request to get hash for the file.
  file_hash_mapping, error = GetAllFileAndHashMappings(isolate_output_ref,
                                                       http_client)
  file_hash = file_hash_mapping.get(file_name,
                                    {}).get('h') if file_hash_mapping else None
  if not file_hash:
    return None, error

  # Second POST request to get the redirect url for the file.
  file_isolate_output_ref = {
      'digest': file_hash,
      'namespace': isolate_output_ref['namespace'],
      'isolatedserver': isolate_output_ref['isolatedserver']
  }
  return isolate_util.FetchFileFromIsolatedServer(file_isolate_output_ref,
                                                  http_client)
