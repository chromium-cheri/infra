#!/usr/bin/env python3
# Copyright (c) 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import sys
import io
import zipfile
from unittest import TestCase, mock

from mocks.google_cloud_storage import MockedBlob, MockedBucket

import google.cloud.storage
import pytest

from config import REMOTE_BUCKET_PATH

with mock.patch("google.cloud.storage"):
  import files  # pylint: disable=C0415

VERSION = "1.1.1.1"
REVISION = "1b8b78f5838ed0b1c69bb4e51ea0252171854915"

VALID_FILE_A = "valid-A"
VALID_FILE_B = "valid-B"
INVALID_FILE_1 = "invalid-1"
INVALID_FILE_2 = "invalid-2"

SAMPLE_CONTENT = b"sample-content"


def get_version_from_revision(revision):
  if revision == REVISION:
    return VERSION

  return None


class LocalBucketProviderTest(TestCase):

  def get_provider(self, initial_blobs=None):
    provider = files.LocalBucketProvider()
    provider.local_bucket = MockedBucket(initial_blobs)
    return provider

  def test_get_file(self):
    provider = self.get_provider({
        f"extracted/{REVISION}/{VALID_FILE_A}":
            MockedBlob.from_content(SAMPLE_CONTENT),
    })
    self.assertEqual(provider.get_file(REVISION, VALID_FILE_A), SAMPLE_CONTENT)

    S = files.SKIP_PROVIDER
    self.assertEqual(provider.get_file(REVISION, INVALID_FILE_1), S)

  def test_process_content(self):
    provider = self.get_provider()
    S = files.SKIP_PROVIDER

    # File is CACHED if returned by ANOTHER provider
    provider.process_content(REVISION, VALID_FILE_A, None, SAMPLE_CONTENT)
    self.assertEqual(provider.get_file(REVISION, VALID_FILE_A), SAMPLE_CONTENT)

    # Response None is NOT CACHED
    provider.process_content(REVISION, VALID_FILE_B, None, None)
    self.assertEqual(provider.get_file(REVISION, VALID_FILE_B), S)


class RemoteBucketProviderTest(TestCase):

  def get_provider(self, initial_blobs=None):
    provider = files.RemoteBucketProvider()
    provider.remote_bucket = MockedBucket(initial_blobs)
    return provider

  @mock.patch(
      "files.get_version_from_revision", side_effect=get_version_from_revision)
  def test_get_file(self, *mocks):  # pylint: disable=W0613
    # Create mock zip file
    buffer = io.BytesIO()
    base_dir = (
        "devtools-frontend/gen/third_party/devtools-frontend/src/front_end/")

    with zipfile.ZipFile(buffer, "a") as zip_file:
      zip_file.writestr(f"{base_dir}{VALID_FILE_A}", SAMPLE_CONTENT)

    # Generate provider
    provider = self.get_provider({
        REMOTE_BUCKET_PATH % VERSION:
            MockedBlob.from_content(buffer.getvalue()),
    })
    S = files.SKIP_PROVIDER

    # Happy path
    self.assertEqual(provider.get_file(REVISION, VALID_FILE_A), SAMPLE_CONTENT)

    # File does not exist in archive
    self.assertIsNone(provider.get_file(REVISION, INVALID_FILE_1))

    # Archive does not exist in bucket
    self.assertEqual(provider.get_file("42.1.1.1", VALID_FILE_A), S)


class FirstProvider:

  def __init__(self):
    self.cache = {}

  def get_file(self, version, name):
    if name == VALID_FILE_A:
      return f"{name}@{version}"
    return files.SKIP_PROVIDER

  def process_content(self, version, name, provider, content):
    self.cache[(version, name)] = (provider, content)


class SecondProvider:

  def get_file(self, version, name):
    if name == VALID_FILE_B:
      return f"{name}@{version}"
    return files.SKIP_PROVIDER

  def process_content(self, version, name, provider, content):
    pass


class GetFileTest(TestCase):

  def setUp(self):
    self.original_providers = files.FILE_PROVIDER_PIPELINE
    self.mocked_providers = [FirstProvider(), SecondProvider()]
    files.FILE_PROVIDER_PIPELINE = self.mocked_providers

  def test_invalid_files(self):
    fp = self.mocked_providers[0]

    self.assertIsNone(files.get_file(REVISION, INVALID_FILE_1))
    self.assertEqual(fp.cache[(REVISION, INVALID_FILE_1)], (None, None))

  def test_file_provider_pipeline(self):
    fp, sp = self.mocked_providers

    # Retrieve file from first provider
    self.assertEqual(
        files.get_file(REVISION, VALID_FILE_A), f"{VALID_FILE_A}@{REVISION}")
    # Retrieve file from second provider
    self.assertEqual(
        files.get_file(REVISION, VALID_FILE_B), f"{VALID_FILE_B}@{REVISION}")

    # Check cache
    self.assertEqual(fp.cache[(REVISION, VALID_FILE_A)],
                     (fp, f"{VALID_FILE_A}@{REVISION}"))
    self.assertEqual(fp.cache[(REVISION, VALID_FILE_B)],
                     (sp, f"{VALID_FILE_B}@{REVISION}"))
    self.assertNotIn((REVISION, INVALID_FILE_2), fp.cache)

  def tearDown(self):
    files.FILE_PROVIDER_PIPELINE = self.original_providers


if __name__ == "__main__":
  sys.exit(pytest.main([__file__]))
