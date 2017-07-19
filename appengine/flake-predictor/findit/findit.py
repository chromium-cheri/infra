# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Provides API wrapper for FindIt"""

from third_party import httplib2

from endpoints_client import endpoints

from google.appengine.api import app_identity


DISCOVERY_URL = ('https://findit-for-me%s.appspot.com/_ah/api/discovery/v1/'
                 'apis/{api}/{apiVersion}/rest')


class FindItAPI(object):
  """A wrapper around the FindIt api."""
  def __init__(self):
    app_id = app_identity.get_application_id()
    if app_id.endswith('-staging'):
      discovery_url = DISCOVERY_URL % '-staging'
    else:
      discovery_url = DISCOVERY_URL % ''

    self.client = endpoints.build_client(
        'findit', 'v1', discovery_url, http=httplib2.Http(timeout=60))

  def triggerFlakeSwarmingTask(self, request_entity):
    """ Make a request to findIt API and return the response """
    body = {}
    body['master_name'] = request_entity.master_name
    body['builder_name'] = request_entity.builder_name
    body['build_number'] = request_entity.build_number
    body['step_name'] = request_entity.step_name
    body['test_name'] = request_entity.test_name
    return endpoints.retry_request(
        self.client.FlakeSwarmingTaskRequest(body=body))
