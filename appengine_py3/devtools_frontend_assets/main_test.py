#!/usr/bin/env python3
# Copyright (c) 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import sys

from typing import Optional
from unittest import TestCase, mock

import pytest

import google.cloud.storage

with mock.patch('google.cloud.storage'):
  import main  # pylint: disable=C0415

REVISION = "0123456789abcdef"

HTML_FILE = "demo.html"
UNICODE_FILE = "☕.jpg"

UNKNOWN_EXTENSION = "demo.invalid-extension"


def get_file(revision: str, filename: str) -> Optional[str]:
  valid_filenames = {
      HTML_FILE,
      UNKNOWN_EXTENSION,
      UNICODE_FILE,
  }
  if filename in valid_filenames:
    return f"{filename}@{revision}"

  return None


def flask_request():

  class Request:
    headers = {}

  return Request()


class DevtoolsFrontendServerTest(TestCase):

  @mock.patch('main.get_file', side_effect=get_file)
  def test_serve_rev(self, *mocks):  # pylint: disable=W0613
    with main.app.test_client() as c:
      # Happy path
      response = c.get(f"/serve_rev/@{REVISION}/{HTML_FILE}")
      self.assertEqual(response.status_code, 200)
      self.assertEqual(response.headers.get("Content-Type"), "text/html")
      self.assertEqual(response.data.decode("utf-8"), f"{HTML_FILE}@{REVISION}")

      # Unsupported extension returns as 'text/plain'
      response = c.get(f"/serve_rev/@{REVISION}/{UNKNOWN_EXTENSION}")
      self.assertEqual(response.status_code, 200)
      self.assertEqual(response.headers.get("Content-Type"), "text/plain")

      # Invalid file
      response = c.get(f"/serve_rev/@{REVISION}/invalid-file.txt")
      self.assertEqual(response.status_code, 404)

      # Unicode symbols
      response = c.get(f"serve_rev/@{REVISION}/{UNICODE_FILE}")
      self.assertEqual(response.status_code, 200)
      self.assertEqual(
          response.data.decode("utf-8"), f"{UNICODE_FILE}@{REVISION}")

  def test_index(self):
    with main.app.test_client() as c:
      response = c.get("/")
      self.assertEqual(response.status_code, 200)
      self.assertEqual(response.data.decode("utf-8"), "")


if __name__ == "__main__":
  sys.exit(pytest.main([__file__]))
