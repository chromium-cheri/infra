# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import unittest

from proto import build_pb2
from proto import rpc_pb2

from v2 import validation


class BaseTestCase(unittest.TestCase):
  func_name = None

  def validate(self, msg):
    getattr(validation, self.func_name)(msg, validation.Context())

  def assert_valid(self, msg):
    self.validate(msg)

  def assert_invalid(self, msg, error_pattern):
    with self.assertRaisesRegexp(validation.Error, error_pattern):
      self.validate(msg)


class BuilderIDTests(BaseTestCase):
  func_name = 'validate_builder_id'

  def test_valid(self):
    msg = build_pb2.Builder.ID(
        project='chromium',
        bucket='try',
        builder='linux-rel')
    self.assert_valid(msg)

  def test_no_project(self):
    msg = build_pb2.Builder.ID(
        project='',
        bucket='try',
        builder='linux-rel')
    self.assert_invalid(msg, r'project: not specified')


class GetBuildRequestTests(BaseTestCase):
  func_name = 'validate_get_build_request'

  def test_valid_id(self):
    msg = rpc_pb2.GetBuildRequest(
        id=1,
    )
    self.assert_valid(msg)

  def test_valid_number(self):
    msg = rpc_pb2.GetBuildRequest(
        builder=build_pb2.Builder.ID(
            project='chromium',
            bucket='try',
            builder='linux-rel'),
        build_number=1,
    )
    self.assert_valid(msg)

  def test_id_and_builder(self):
    msg = rpc_pb2.GetBuildRequest(
        id=1,
        builder=build_pb2.Builder.ID(project='chromium'),
    )
    self.assert_invalid(msg, r'mutually exclusive')

  def test_empty(self):
    msg = rpc_pb2.GetBuildRequest()
    self.assert_invalid(msg, r'id or \(builder and build_number\) are required')
