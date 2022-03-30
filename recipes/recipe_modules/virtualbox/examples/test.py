# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine.post_process import DropExpectation, StatusFailure
from recipe_engine.post_process import StatusSuccess, StatusException
from RECIPE_MODULES.infra.virtualbox import test_helper as t

DEPS = [
    'virtualbox',
    'recipe_engine/json',
]

PYTHON_VERSION_COMPATIBILITY = 'PY3'


def RunSteps(api):
  api.virtualbox.init('latest')


def GenTests(api):
  # Version check matches with the required vbox version for the run
  yield (api.test('version_match') +
         # mock the version check for vbox
         t.MOCK_VBOX_VERSION_CHECK(api, version='match') +
         # check for successful exit
         api.post_process(StatusSuccess) + api.post_process(DropExpectation))

  # Version check returns unwanted vbox installation
  yield (api.test('version_mismatch', api.expect_exception('VBoxError')) +
         # mock check the version for vbox
         t.MOCK_VBOX_VERSION_CHECK(api, version='mismatch') +
         # ensure that the recipe failed
         api.post_process(StatusException) + api.post_process(DropExpectation))

  # Install vbox successfully
  yield (api.test('install_vbox') +
         # mock the version check, throw failure as vbox doesn't exist
         t.MOCK_VBOX_VERSION_CHECK(api, success=True, ret=1) +
         # mock the certificate install workaround
         t.MOCK_CERT_WORKAROUND(api, success=True) +
         # mock the vbox installation
         t.MOCK_VBOX_INSTALL(api, success=True) +
         # check that the installation was successful
         api.post_process(StatusSuccess) + api.post_process(DropExpectation))

  # Certificate workaround fails during installation
  yield (api.test('cert_workaround_fail', api.expect_exception('VBoxError')) +
         # mock check the vbox version, fail as vbox doesn't exist
         t.MOCK_VBOX_VERSION_CHECK(api, success=True, ret=1) +
         # mock certificate workaround, throw failure
         t.MOCK_CERT_WORKAROUND(api, success=False) +
         # ensure that the recipe failed
         api.post_process(StatusException) + api.post_process(DropExpectation))

  # Install vbox fails
  yield (api.test('install_vbox_fail', api.expect_exception('VBoxError')) +
         # mock vbox version check, throw error as vbox doesn't exist
         t.MOCK_VBOX_VERSION_CHECK(api, success=True, ret=1) +
         # mock certificate workaround
         t.MOCK_CERT_WORKAROUND(api, success=True) +
         # mock vbox installation, fail the installation
         t.MOCK_VBOX_INSTALL(api, success=False) +
         # ensure that the recipe failed
         api.post_process(StatusException) + api.post_process(DropExpectation))
