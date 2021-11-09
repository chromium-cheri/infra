#!/usr/bin/env python3
# Copyright (c) 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import sys
import json
from unittest import TestCase, mock

import google.cloud.storage

import pytest
import base64
import requests

from mocks.google_cloud_storage import MockedBlob, MockedBucket

with mock.patch("google.cloud.storage"):
  import versions  # pylint: disable=C0415

VALID_REVISION_NO_A = "1b8b78f5838ed0b1c69bb4e51ea0252171854915"
VALID_REVISION_NO_B = "2b8b78f5838ed0b1c69bb4e51ea0252171854915"
INVALID_REVISION_NO_1 = "a18b78f5838ed0b1c69bb4e51ea0252171854915"
INVALID_REVISION_NO_2 = "b18b78f5838ed0b1c69bb4e51ea0252171854915"
INVALID_REVISION_NO_3 = "c18b78f5838ed0b1c69bb4e51ea0252171854915"
INVALID_REVISION_NO_4 = "d18b78f5838ed0b1c69bb4e51ea0252171854915"
INVALID_REVISION_FORMAT_1 = "m18b78f5838ed0b1c69bb4e51ea0252171854915"
INVALID_REVISION_FORMAT_2 = "12af"


class MockedResponse:

  def __init__(self, raw_response, status_code):
    self._raw = raw_response
    self.status_code = status_code

  def json(self):
    return json.loads(self._raw)

  @property
  def content(self):
    return self._raw


class IsValidVersionTest(TestCase):

  def test_status_200(self):
    # Happy path
    self.assertTrue(versions.is_valid_version("1.0.1.0"))
    self.assertTrue(versions.is_valid_version("35.12.2011.19"))

    # Invalid versions
    self.assertFalse(versions.is_valid_version("0.12.2011.19"))  # Major is 0
    self.assertFalse(versions.is_valid_version("35.12.0.19"))  # Patch is 0
    self.assertFalse(versions.is_valid_version("35.012.2011.19"))  # Leading 0
    self.assertFalse(versions.is_valid_version("35.K12.2011.19"))  # Non-digits
    self.assertFalse(versions.is_valid_version("35.2011.19"))  # 3 groups only


class LocalMemoryProviderTest(TestCase):

  def test_get_version(self):
    provider = versions.LocalMemoryProvider()
    provider.version_by_revision = {
        VALID_REVISION_NO_A: "94.0.4606.71",
        INVALID_REVISION_NO_1: None,
    }

    self.assertEqual(provider.get_version(VALID_REVISION_NO_A), "94.0.4606.71")
    self.assertIsNone(provider.get_version(INVALID_REVISION_NO_1))

    S = versions.SKIP_PROVIDER
    self.assertEqual(provider.get_version(INVALID_REVISION_NO_2), S)

  def test_process_version(self):
    provider = versions.LocalMemoryProvider()

    # Version and None is CACHED if returned by ANOTHER provider
    provider.process_version(VALID_REVISION_NO_A, None, "1.1.1.1")
    provider.process_version(VALID_REVISION_NO_B, None, None)

    self.assertEqual(provider.get_version(VALID_REVISION_NO_A), "1.1.1.1")
    self.assertIsNone(provider.get_version(VALID_REVISION_NO_B))

    # Version is NOT CACHED if returned by the SAME provider
    provider = versions.LocalMemoryProvider()
    provider.process_version(INVALID_REVISION_NO_1, provider, "1.1.1.2")

    S = versions.SKIP_PROVIDER
    self.assertEqual(provider.get_version(INVALID_REVISION_NO_1), S)


class LocalBucketProviderTest(TestCase):

  def get_provider(self, initial_blobs=None):
    provider = versions.LocalBucketProvider()
    provider.bucket = MockedBucket(initial_blobs)
    return provider

  def test_get_version(self):
    provider = self.get_provider({
        f"version_by_revision/{VALID_REVISION_NO_A}":
            MockedBlob.from_content(b"94.0.4606.71"),
    })

    self.assertEqual(provider.get_version(VALID_REVISION_NO_A), "94.0.4606.71")

    S = versions.SKIP_PROVIDER
    self.assertEqual(provider.get_version(INVALID_REVISION_NO_1), S)

  def test_process_version(self):
    provider = self.get_provider()

    # Version is CACHED if returned by ANOTHER provider
    provider.process_version(VALID_REVISION_NO_A, None, "1.1.1.1")
    self.assertEqual(provider.get_version(VALID_REVISION_NO_A), "1.1.1.1")

    # Response None is NOT CACHED
    S = versions.SKIP_PROVIDER

    provider.process_version(INVALID_REVISION_NO_1, None, None)
    self.assertEqual(provider.get_version(INVALID_REVISION_NO_1), S)

    # Version is NOT CACHED if returned by the SAME provider
    provider = versions.LocalMemoryProvider()
    provider.process_version(INVALID_REVISION_NO_2, provider, "1.1.1.2")
    self.assertEqual(provider.get_version(INVALID_REVISION_NO_1), S)


def mocked_dash_get(url, timeout=10):  # pylint: disable=W0613
  base = "https://chromiumdash.appspot.com/fetch_commit?commit=%s"

  if url == base % VALID_REVISION_NO_A:
    return MockedResponse('{"earliest": "94.0.4606.71"}', 200)

  if url == base % INVALID_REVISION_NO_1:
    return MockedResponse('{"error": "Commit not found."}', 200)

  if url == base % INVALID_REVISION_NO_2:
    return MockedResponse('{"error": "Invalid error"}', 200)

  if url == base % INVALID_REVISION_NO_3:
    return MockedResponse('{"earliest": "940460671"}', 200)

  raise NotImplementedError(f"Url {url} not mocked")


class ChromiumDashProviderTest(TestCase):

  @mock.patch("versions.requests.get", side_effect=mocked_dash_get)
  def test_get_version(self, *mocks):  # pylint: disable=W0613
    provider = versions.ChromiumDashProvider()
    self.assertEqual(provider.get_version(VALID_REVISION_NO_A), "94.0.4606.71")

    S = versions.SKIP_PROVIDER
    self.assertEqual(provider.get_version(INVALID_REVISION_NO_1), S)
    self.assertEqual(provider.get_version(INVALID_REVISION_NO_2), S)
    self.assertEqual(provider.get_version(INVALID_REVISION_NO_3), S)


def mocked_repository_get(url, timeout=10):  # pylint: disable=W0613
  base = ("https://chromium.googlesource.com/chromium/src/+/%s"
          "/chrome/VERSION?format=TEXT")

  if url == base % VALID_REVISION_NO_A:
    return MockedResponse(
        base64.b64encode(b"MAJOR=94\nMINOR=0\nBUILD=4606\nPATCH=71\n"), 200)

  if url == base % INVALID_REVISION_NO_1:
    return MockedResponse(b"", 404)

  if url == base % INVALID_REVISION_NO_2:
    return MockedResponse(base64.b64encode(b"invalid-response"), 200)

  if url == base % INVALID_REVISION_NO_3:
    return MockedResponse(b"invalid-response", 200)

  if url == base % INVALID_REVISION_NO_4:
    raise requests.exceptions.ReadTimeout()

  raise NotImplementedError(f"Url {url} not mocked")


class ChromiumRepositoryProviderTest(TestCase):

  @mock.patch("versions.requests.get", side_effect=mocked_repository_get)
  def test_get_version(self, *mocks):  # pylint: disable=W0613
    provider = versions.ChromiumRepositoryProvider()
    self.assertEqual(provider.get_version(VALID_REVISION_NO_A), "94.0.4606.71")
    self.assertIsNone(provider.get_version(INVALID_REVISION_NO_1))

    S = versions.SKIP_PROVIDER
    self.assertEqual(provider.get_version(INVALID_REVISION_NO_2), S)
    self.assertEqual(provider.get_version(INVALID_REVISION_NO_3), S)
    self.assertEqual(provider.get_version(INVALID_REVISION_NO_4), S)


class FirstProvider:

  def __init__(self):
    self.cache = {}

  def get_version(self, revision):
    if revision == VALID_REVISION_NO_A:
      return "1.1.1.1"
    return versions.SKIP_PROVIDER

  def process_version(self, revision, provider, version):
    self.cache[revision] = (provider, version)


class SecondProvider:

  def get_version(self, revision):
    if revision == VALID_REVISION_NO_B:
      return "94.0.4606.71"
    return versions.SKIP_PROVIDER

  def process_version(self, *args):  # pylint: disable=W0613
    pass


class GetVersionFromRevisionTest(TestCase):

  def setUp(self):
    self.original_providers = versions.VERSION_PROVIDER_PIPELINE
    self.mocked_providers = [FirstProvider(), SecondProvider()]
    versions.VERSION_PROVIDER_PIPELINE = self.mocked_providers

  def test_invalid_revision_format(self):
    get_version = versions.get_version_from_revision
    self.assertIsNone(get_version(INVALID_REVISION_FORMAT_1))
    self.assertIsNone(get_version(INVALID_REVISION_FORMAT_2))

  def test_revision_provider_pipeline(self):
    get_version = versions.get_version_from_revision
    self.assertEqual(get_version(VALID_REVISION_NO_A), "1.1.1.1")
    self.assertEqual(get_version(VALID_REVISION_NO_B), "94.0.4606.71")
    self.assertIsNone(get_version(INVALID_REVISION_NO_1))

    # Check cache
    fp, sp = self.mocked_providers
    self.assertEqual(fp.cache[VALID_REVISION_NO_A], (fp, "1.1.1.1"))
    self.assertEqual(fp.cache[VALID_REVISION_NO_B], (sp, "94.0.4606.71"))
    self.assertEqual(fp.cache[INVALID_REVISION_NO_1], (None, None))
    self.assertNotIn(INVALID_REVISION_NO_2, fp.cache)

  def tearDown(self):
    versions.VERSION_PROVIDER_PIPELINE = self.original_providers


if __name__ == "__main__":
  sys.exit(pytest.main([__file__]))
