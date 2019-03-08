# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


class StepFailureTypeEnum(object):
  COMPILE = 'compile'
  TEST = 'test'
  INFRA = 'infra'


class FailureCategoryEnum(object):
  CONSISTENT_FAILURE = 'failure'
  FLAKY_FAILURE = 'flake'
  UNKNOWN = 'unknown'
