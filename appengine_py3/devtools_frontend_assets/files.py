#!/usr/bin/env python3
# Copyright (c) 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import io
import logging
import zipfile
from abc import ABC, abstractmethod
from typing import Optional, Union

from google.cloud import storage

from config import LOCAL_BUCKET_NAME, REMOTE_BUCKET_NAME, REMOTE_BUCKET_PATH
from versions import get_version_from_revision


class SkipProvider:
  pass


SKIP_PROVIDER = SkipProvider()


class BaseFileProvider(ABC):

  @abstractmethod
  def get_file(self, revision: str,
               name: str) -> Union[str, SkipProvider, None]:
    """Return the versioned file content for a specific provider implementation.

    This method implements the provider-specific code to retrieve the content
    of a file for a specific revision.

    Args:
      revision (str): Chrome revision
      name (str): filepath without starting slash /

    Returns:
      str, SkipProvider, None: Content or None if file does not exist for the
                               requested revision. Return SKIP_PROVIDER if this
                               provider does not know if the file exists.
    """

  def process_content(self, revision: str, name: str,
                      provider: Optional['BaseFileProvider'],
                      content: Optional[str]) -> None:
    """Process the file content if this provider is e.g. a caching provider.

    Args:
      revision (str): Chrome revision
      name (str): Filepath without starting slash /
      provider (BaseFileProvider): Provider of the file
      content: (str, None): File content or None if no file was retrieved
    """


class LocalBucketProvider(BaseFileProvider):
  """Retrieve and store files from and to a local (cache) bucket."""

  def __init__(self):
    self.local_bucket = storage.Client().get_bucket(LOCAL_BUCKET_NAME)

  def get_local_path(self, revision: str, filename: str) -> str:
    """Return the storage path for a given file within the local bucket."""
    return f"extracted/{revision}/{filename}"

  def get_file(self, revision: str, name: str) -> Union[bytes, SkipProvider]:
    # Retrieve blob content from local bucket
    path = self.get_local_path(revision, name)
    blob = self.local_bucket.get_blob(path)

    if not blob:
      return SKIP_PROVIDER

    return blob.download_as_bytes()

  def process_content(self, revision: str, name: str,
                      provider: Optional['BaseFileProvider'],
                      content: Optional[bytes]) -> None:

    # Save file content on local bucket
    if provider == self:
      return

    if content is None:
      return

    path = self.get_local_path(revision, name)
    blob = self.local_bucket.blob(path)
    blob.upload_from_string(content)


class RemoteBucketProvider(BaseFileProvider):

  def __init__(self):
    self.remote_bucket = storage.Client().get_bucket(REMOTE_BUCKET_NAME)

  def get_file(self, revision: str, name: str) -> Union[bytes, SkipProvider]:
    # Retrieve version for provided revision
    version = get_version_from_revision(revision)
    if not version:
      logging.info(
          "Requested file %s for revison %s, but no version can be determined",
          name, revision)
      return SKIP_PROVIDER

    # Retrieve zip archive
    blob = self.remote_bucket.get_blob(REMOTE_BUCKET_PATH % version)
    if not blob:
      logging.warn(
          "Requested file %s for version %s, but devtools-frontend.zip does "
          "not exist", name, version)
      return SKIP_PROVIDER

    # Extract requested file
    content = blob.download_as_bytes()
    with io.BytesIO(content) as zip_bytes, \
        zipfile.ZipFile(zip_bytes) as zip_file:
      base_dir = (
          "devtools-frontend/gen/third_party/devtools-frontend/src/front_end/")
      path = f"{base_dir}{name}"

      # We do not sanitize the path, since the zipfile library validates the
      # existence of the path by looking up the exact string in the archive's
      # table of contents.
      try:
        return zip_file.read(path)
      except KeyError:  # If the requested file does not exist
        logging.info(
            "Requested file %s for version %s, but file does not "
            "exist in devtools-frontend.zip", name, version)
        return None


# The order is important since the next provider will only be requested if the
# current provider cannot find a matching file. Providers at the top are less
# complete but have a lower latency.
FILE_PROVIDER_PIPELINE = [
    LocalBucketProvider(),
    RemoteBucketProvider(),
]


def get_file(revision: str, filename: str) -> Optional[bytes]:
  """Return the content of a file for a specific revision.

  Iterate over all providers as defined in FILE_PROVIDER_PIPELINE until the file
  is found by calling `get_file`.

  Call `process_content` for all providers in reverse order to postprocess the
  response.

  Args:
    revision (str): Chrome revision <major.minor.build.patch>
    filename (str): filepath without starting slash /

  Returns:
    Optional[bytes]: File content or None if no file was retrieved
  """
  idx = None
  file_content = SKIP_PROVIDER
  for idx, file_provider in enumerate(FILE_PROVIDER_PIPELINE):
    file_content = file_provider.get_file(revision, filename)
    if file_content != SKIP_PROVIDER:
      break

  if file_content == SKIP_PROVIDER:  # No provider can determine the file
    file_provider = None
    file_content = None

  # Call `process_content` in reverse order
  if idx is not None:
    for response_provider in FILE_PROVIDER_PIPELINE[idx::-1]:
      response_provider.process_content(revision, filename, file_provider,
                                        file_content)

  return file_content
