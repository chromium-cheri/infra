# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Sharable functions for sending requests using http client."""

from datetime import timedelta
import json
import logging
import time

from libs import time_util

REQUEST_ERROR = 1000


def _GetBackoffSeconds(retry_backoff, tries, maximum_retry_interval):
  """Returns how many seconds to wait before next retry.

  Params:
    retry_backoff (int): The base backoff in seconds.
    tries (int): Indicates how many tries have been done.
    maximum_retry_interval (int): The upper limit in seconds of how long to wait
      between retries.
  """
  return min(retry_backoff * (2**(tries - 1)), maximum_retry_interval)


def SendRequestToServer(url, http_client, post_data=None,
                        retry_parameters=None):
  """Sends GET/POST request to arbitrary url and returns response content.

  We are using this function to send requests to some services that are prone to
  outages, exceptions trying to reach them may occur thus this method should
  retry.

  Args:
    url (str): The url to send the request to.
    http_client (HttpClient): The httpclient object with which to make the
      server calls.
    post_data (dict): Data/params to send with the request, if any.
    retry_parameters (dict): parameters for retry.
  Returns:
    status_code, content (dict), error (dict): Status code, the content from
      the server and the last error encountered trying to retrieve it.
  """

  tries = 1
  error = None

  retry_parameters = retry_parameters or {}
  should_retry = retry_parameters.get('should_retry', False)
  timeout_seconds = retry_parameters.get('timeout_seconds', 0)
  maximum_retry_interval = retry_parameters.get('maximum_retry_interval', 0)
  deadline = time_util.GetUTCNow() + timedelta(seconds=timeout_seconds)
  retry_backoff = retry_parameters.get('retry_backoff', 0)

  headers = {}
  if post_data:
    post_data = json.dumps(post_data, sort_keys=True, separators=(',', ':'))
    headers['Content-Type'] = 'application/json; charset=UTF-8'
    headers['Content-Length'] = len(post_data)

  while True:
    try:
      if post_data:
        status_code, content = http_client.Post(url, post_data, headers=headers)
      else:
        status_code, content = http_client.Get(url, headers=headers)
      if status_code == 200:
        # Also return the last error encountered to be handled in the calling
        # code.
        return content, error
      else:
        # The retry upon 50x (501 excluded) is automatically handled in the
        # underlying http_client, which by default retries 5 times with
        # exponential backoff.
        return None, {
            'code': status_code,
            'message': 'Unexpected status code from http request'
        }
    except Exception as e:  # pragma: no cover
      error = {'code': REQUEST_ERROR, 'message': e.message}

    if should_retry and time_util.GetUTCNow() < deadline:
      # Wait, then retry if applicable.
      wait_time = _GetBackoffSeconds(retry_backoff, tries,
                                     maximum_retry_interval)
      logging.info('Retrying connection to %s in %d seconds', url, wait_time)
      time.sleep(wait_time)
      tries += 1
    else:
      if should_retry:  # pragma: no branch.
        # Indicate in the error that the retry timeout was reached.
        error['retry_timeout'] = True
      break

  logging.error('Failed to get an adequate response from %s. No data could be '
                'retrieved. Error:%s', url, json.dumps(error))
  return None, error
