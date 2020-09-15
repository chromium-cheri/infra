# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import dataclasses

from google.cloud import datastore

CHROMIUM_URL = 'https://chromium.googlesource.com/chromium/src'


@dataclasses.dataclass
class MockJob:
    key: datastore.Key
    user: str = dataclasses.field(default='test-user@example.com')
    url: str = dataclasses.field(default='https://pinpoint.service/job')

    @property
    def job_id(self):
        return str(self.key.id)
