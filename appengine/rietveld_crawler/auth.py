# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime
import json
import subprocess


# Allow 30 seconds of clock skew between client and backend.
_MAX_SKEW_S = datetime.timedelta(seconds=30)


# Mockable datetime.datetime.utcnow for testing.
def _datetime_now():
  return datetime.datetime.utcnow()


class _Authenticator:
  def __init__(self):
    self.token = None
    self.expiry = None

  def _ensure_credentials(self):
    if self.token is not None and _datetime_now() < self.expiry:
      return

    json_output = json.loads(
        subprocess.check_output(
            ['luci-auth', 'token', '--json-output=-']).decode('utf-8'))
    self.token = json_output['token']
    self.expiry = datetime.datetime.utcfromtimestamp(json_output['expiry'])
    # Allow _MAX_SKEW_S seconds of skew between client and server.
    self.expiry -= _MAX_SKEW_S

  def get_auth_headers(self):
    self._ensure_credentials()
    return {'Authorization': f'Bearer {self.token}'}


authenticator = _Authenticator()
