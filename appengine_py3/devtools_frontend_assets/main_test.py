#!/usr/bin/env python3
# Copyright (c) 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import sys

from typing import Optional
from unittest import TestCase, mock
import pytest
import json

import main


def retrieve_file_from_zip(version: str, filename: str) -> Optional[str]:  # pylint: disable=W0613
  if filename == "invalid-file.txt":
    return None
  return filename


def get_version_from_revision(revision: str) -> Optional[str]:
  if revision == 'invalidrevision':
    return None
  return "95.0.4.1"


LOCAL_STORAGE = dict()


def retrieve_file_from_local_storage(version: str,
                                     filename: str) -> Optional[str]:
  key = f"{version}/{filename}"
  content = LOCAL_STORAGE.get(key, None)
  if not content:
    return None
  return f"{content} served from cached"


def save_content_to_local_storage(version: str, filename: str,
                                  content: str) -> None:
  if filename.endswith(".cache"):
    key = f"{version}/{filename}"
    LOCAL_STORAGE[key] = content


def flask_request():

  class Request:
    headers = {}

  return Request()


class MockedResponse:

  def __init__(self, raw_response, status_code):
    self._raw = raw_response
    self.status_code = status_code

  def json(self):
    return json.loads(self._raw)


VALID_REVISION_NO = "418b78f5838ed0b1c69bb4e51ea0252171854915"
INVALID_REVISION_NO = "a18b78f5838ed0b1c69bb4e51ea0252171854915"
INVALID_VERSION_RESPONSE_1 = "b18b78f5838ed0b1c69bb4e51ea0252171854915"
INVALID_VERSION_RESPONSE_2 = "c18b78f5838ed0b1c69bb4e51ea0252171854915"
INVALID_REVISION_FORMAT_1 = "m18b78f5838ed0b1c69bb4e51ea0252171854915"
INVALID_REVISION_FORMAT_2 = "12af"


def mocked_get(url):  # pylint: disable=W0613
  base_url = "https://chromiumdash.appspot.com/fetch_commit?commit="

  if url == f"{base_url}{VALID_REVISION_NO}":
    return MockedResponse('{"earliest": "94.0.4606.71"}', 200)

  if url == f"{base_url}{INVALID_REVISION_NO}":
    return MockedResponse('{"error": "Commit not found."}', 200)

  if url == f"{base_url}{INVALID_VERSION_RESPONSE_1}":
    return MockedResponse('{"error": "Invalid error"}', 200)

  if url == f"{base_url}{INVALID_VERSION_RESPONSE_2}":
    return MockedResponse('{"earliest": "940460671"}', 200)

  raise NotImplementedError(f"Url {url} not mocked")


class DevtoolsFrontendServerTest(TestCase):

  @mock.patch('main.retrieve_file_from_zip', side_effect=retrieve_file_from_zip)
  @mock.patch(
      'main.get_version_from_revision', side_effect=get_version_from_revision)
  @mock.patch(
      'main.retrieve_file_from_local_storage',
      side_effect=retrieve_file_from_local_storage)
  @mock.patch(
      'main.save_content_to_local_storage',
      side_effect=save_content_to_local_storage)
  def test_serve_rev(self, *mocks):  # pylint: disable=W0613
    with main.app.test_client() as c:
      # Happy path
      response = c.get('/serve_rev/@0123456789abcdef/demo.html')
      self.assertEqual(response.status_code, 200)
      self.assertEqual(response.headers.get("Content-Type"), "text/html")
      self.assertEqual(response.data.decode("utf-8"), "demo.html")

      # Unsupported extension returns as 'text/plain'
      response = c.get('/serve_rev/@0123456789abcdef/demo.invalid-extension')
      self.assertEqual(response.status_code, 200)
      self.assertEqual(response.headers.get("Content-Type"), "text/plain")

      # Invalid revision
      response = c.get('/serve_rev/@invalidrevision/demo.txt')
      self.assertEqual(response.status_code, 404)

      # Invalid file
      response = c.get('/serve_rev/@0123456789abcdef/invalid-file.txt')
      self.assertEqual(response.status_code, 404)

      # Check cache
      response = c.get('/serve_rev/@0123456789abcdef/demo.cache')
      self.assertEqual(response.data.decode("utf-8"), "demo.cache")
      response = c.get('/serve_rev/@0123456789abcdef/demo.cache')
      self.assertEqual(
          response.data.decode("utf-8"), "demo.cache served from cached")

      # Unicode symbols
      response = c.get('serve_rev/@0123456789abcdef/☕.jpg')
      self.assertEqual(response.status_code, 200)
      self.assertEqual(response.data.decode("utf-8"), "☕.jpg")

  def test_index(self):
    with main.app.test_client() as c:
      response = c.get('/')
      self.assertEqual(response.status_code, 200)
      self.assertEqual(response.data.decode("utf-8"), "")

  @mock.patch('requests.get', side_effect=mocked_get)
  def test_version_from_revision(self, *mocks):  # pylint: disable=W0613
    version = main.get_version_from_revision(VALID_REVISION_NO)
    self.assertEqual(version, "94.0.4606.71")

    self.assertIsNone(main.get_version_from_revision(INVALID_REVISION_NO))
    self.assertIsNone(main.get_version_from_revision(INVALID_REVISION_FORMAT_1))
    self.assertIsNone(main.get_version_from_revision(INVALID_REVISION_FORMAT_2))

    with self.assertRaises(AssertionError):
      main.get_version_from_revision(INVALID_VERSION_RESPONSE_1)

    with self.assertRaises(AssertionError):
      main.get_version_from_revision(INVALID_VERSION_RESPONSE_2)


if __name__ == "__main__":
  sys.exit(pytest.main())
