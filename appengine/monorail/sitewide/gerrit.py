# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

from __future__ import print_function
from __future__ import division
from __future__ import absolute_import

import base64
import json
import logging
import urllib2
import webapp2


NAME_PREFIX = 'projects/chromium-gerrit/repos/'
JSON_PREFIX = ')]}\''
GITILES_TEMPLATE = 'https://chromium.googlesource.com/%s/+/%s?format=json'


class PushChange(webapp2.RequestHandler):
  def post(self, **kwargs):
    try:
      message = json.loads(self.request.body)['message']
      logging.info(message)
      messageType = message['attributes']['event_type']
      if messageType != 'RefUpdate':
        return

      data = json.loads(base64.b64decode(message['data']))
      logging.info(data)
      masterRef = data['refUpdateEvent']['refUpdates'].get('refs/heads/master')
      if not masterRef:
        return

      repo = data['name'][len(NAME_PREFIX):]
      revision = masterRef['newId']
      logging.info('New commit for %s: %s', repo, revision)

      response = urllib2.urlopen(GITILES_TEMPLATE % (repo, revision)).read()
      response = json.loads(response[len(JSON_PREFIX):])
      logging.info(response['message'])
    except Exception as e:
      logging.error(e)
