# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import json

from google.appengine.ext import ndb

from gae_libs.handlers.base_handler import BaseHandler
from gae_libs.handlers.base_handler import Permission

from model.flake.detection.flake import Flake
from model.flake.detection.flake_issue import FlakeIssue
from model.flake.detection.flake_occurrence import FlakeOccurrence, FlakeType


class FlakyTest(BaseHandler):
  PERMISSION_LEVEL = Permission.ANYONE

  def HandleGet(self):
    key = self.request.get('key')
    if not key:
      return self.CreateError('Key is a required parameter.')

    flake = ndb.Key(urlsafe=key).get()
    if not flake:
      return self.CreateError('Didn\'t find Flake for key %s.' % key)

    # TODO(crbug.com/): Only load a partial number of these.
    # In the future there might be too many to load at once (unlikely).
    flake_occurrences = FlakeOccurrence.query(ancestor=flake.key).get()

    flake_dict = flake.to_dict()
    flake_dict['occurrences'] = [
        json.dumps(occurrence) for occurrence in flake_occurrences
    ]

    data = {'flake_json': json.dumps(flake_dict)}

    return {'template': 'flake/detection/flaky_test.html', 'data': data}
