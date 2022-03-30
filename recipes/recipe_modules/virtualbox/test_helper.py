# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine.post_process import DropExpectation, StatusFailure
from recipe_engine.post_process import StatusSuccess, StepCommandRE


def json_res(api, out='', success=True, err_msg='Failed step', ret=0):
  """ generate a api.json object to mock outputs """
  return api.json.output({
      'results': {
          'Success': success,
          'Command': 'powershell',
          'ErrorInfo': {
              'Message': err_msg,
          },
          'ReturnCode': ret,
      },
      'stdout_stderr': out,
  })


def MOCK_VBOX_VERSION_CHECK(api, version='', success=True, ret=0):
  return api.step_data(
      'PowerShell> Get Vbox version',
      stdout=json_res(api, version, success, ret=ret))


def MOCK_CERT_WORKAROUND(api, success=True):
  return api.step_data(
      'Install VirtualBox.PowerShell> Workaround for driver cert issue',
      stdout=json_res(api, success=success))


def MOCK_VBOX_INSTALL(api, success=True):
  return api.step_data(
      'Install VirtualBox.PowerShell> Install VirtualBox latest',
      stdout=json_res(api, success=success))
