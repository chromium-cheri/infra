# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Shared utilities for swarming and isolate."""

from common import http_client_util
from waterfall import waterfall_config


def _GetHttpRetryParameters():
  parameters = {}
  swarming_settings = waterfall_config.GetSwarmingSettings()
  parameters['should_retry'] = swarming_settings.get('should_retry_server')
  parameters['timeout_seconds'] = (
      swarming_settings.get('server_retry_timeout_hours') * 60 * 60)
  parameters['maximum_retry_interval'] = swarming_settings.get(
      'maximum_server_contact_retry_interval_seconds')
  parameters['retry_backoff'] = 60
  return parameters


def SendRequestToServerWithRetry(url, http_client, post_data=None):
  return http_client_util.SendRequestToServer(
      url,
      http_client,
      post_data=post_data,
      retry_parameters=_GetHttpRetryParameters())
