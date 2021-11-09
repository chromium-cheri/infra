#!/usr/bin/env python3
# Copyright (c) 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json
import sys
from unittest import TestCase, mock

import pytest
import requests

import startup_checks

SENTINEL = object()


def mocked_requests(return_status_code=200,
                    raise_connection_error=False,
                    body=SENTINEL):

  class MockedResponse:

    def __init__(self, raw_response, status_code):
      self._raw = raw_response
      self.status_code = status_code

    def json(self):
      return json.loads(self._raw)

  if body is SENTINEL:
    body = '{"earliest": "94.0.4606.71"}'

  def mocked_get(url):  # pylint: disable=W0613
    if raise_connection_error:
      raise requests.ConnectionError("No connection")
    return MockedResponse(body, return_status_code)

  return mocked_get


class MockStorageClient():

  def get_bucket(self, bucket_name):
    return bucket_name


class MockInvalidStorageClient():

  def get_bucket(self, bucket_name):
    raise Exception()


class LocalBucketChecksTest(TestCase):

  def setUp(self):
    self.monkeypatch = pytest.MonkeyPatch()

  def test_local_bucket(self):
    with self.monkeypatch.context() as m:
      m.setattr(startup_checks, "LOCAL_BUCKET_NAME", "my-bucket")
      self.assertTrue(startup_checks.LocalBucketCheck().is_fulfilled)


class RemoteBucketPermissionCheckTest(TestCase):

  def setUp(self):
    self.monkeypatch = pytest.MonkeyPatch()

  @mock.patch('startup_checks.storage.Client', side_effect=MockStorageClient)
  def test_storage_client(self, *mocks):  # pylint: disable=W0613
    self.assertTrue(startup_checks.RemoteBucketPermissionCheck().is_fulfilled)

  @mock.patch(
      'startup_checks.storage.Client', side_effect=MockInvalidStorageClient)
  def test_missing_permissions(self, *mocks):  # pylint: disable=W0613
    self.assertFalse(startup_checks.RemoteBucketPermissionCheck().is_fulfilled)


class ChromiumDashReachableTest(TestCase):

  @mock.patch('startup_checks.requests.get', side_effect=mocked_requests())
  def test_status_200(self, *mocks):  # pylint: disable=W0613
    self.assertTrue(startup_checks.ChromiumDashReachableCheck().is_fulfilled)

  @mock.patch('startup_checks.requests.get', side_effect=mocked_requests(404))
  def test_status_404(self, *mocks):  # pylint: disable=W0613
    self.assertFalse(startup_checks.ChromiumDashReachableCheck().is_fulfilled)

  @mock.patch(
      'startup_checks.requests.get',
      side_effect=mocked_requests(body="invalid-json"))
  def test_invalid_json_response(self, *mocks):  # pylint: disable=W0613
    self.assertFalse(startup_checks.ChromiumDashReachableCheck().is_fulfilled)

  @mock.patch(
      'startup_checks.requests.get',
      side_effect=mocked_requests(raise_connection_error=True))
  def test_no_connection(self, *mocks):  # pylint: disable=W0613
    self.assertFalse(startup_checks.ChromiumDashReachableCheck().is_fulfilled)


if __name__ == "__main__":
  sys.exit(pytest.main([__file__]))
