# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

DEPS = ['virtualbox']

PYTHON_VERSION_COMPATIBILITY = 'PY3'


def RunSteps(api):
  api.m.virtualbox()


def GenTests(api):
  yield (api.test('basic'))
