# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import base64
import json

from google.appengine.api import users

from common.base_handler import BaseHandler, Permission
from gae_libs.http.http_client_appengine import HttpClientAppengine
from model.wf_step import WfStep
from waterfall import buildbot


class FailureLog(BaseHandler):
  PERMISSION_LEVEL = Permission.CORP_USER

  def _GetFormattedJsonLogIfSwarming(self, step):
    if not step.isolated or step.log_data == 'flaky':
      return step.log_data

    json_log = json.loads(step.log_data)

    json_test_logs = {}
    for test_name, test_log_encoded in json_log.iteritems():
      json_test_logs[test_name] = base64.b64decode(test_log_encoded)
    # Replaces the '\n's which are introduced by json.dumps.
    return json.dumps(json_test_logs, indent=4).replace(r'\n', '\n        ')

  def HandleGet(self):
    """Fetch the log of a failed step as a JSON result."""
    step = self.request.get('step', '')
    step_info = step.split('/')
    if not step_info or len(step_info) != 4:
      return BaseHandler.CreateError(
          'Step "%s" is not pointing to a step.' % step, 501)
    master_name, builder_name, build_number, step_name = step_info

    if users.is_current_user_admin():
      step = WfStep.Get(master_name, builder_name, build_number,
                        step_name)

      if not step:
        return BaseHandler.CreateError('No failure log available.', 404)

      failure_log = self._GetFormattedJsonLogIfSwarming(step)
    elif users.GetCurrentUser().email().endswith(
        '@google.com'):  # pragma: no branch
      failure_log = buildbot.GetStepLog(
          master_name, builder_name, build_number, step_name,
          HttpClientAppengine())

    data = {
        'master_name': master_name,
        'builder_name': builder_name,
        'build_number': build_number,
        'step_name': step_name,
        'step_logs': failure_log,
    }
    return {'template': 'failure_log.html', 'data': data}
