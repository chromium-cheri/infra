#!/usr/bin/env python3
# Copyright (c) 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import base64
import binascii
import logging
import re
import string
from abc import ABC, abstractmethod
from typing import Optional, Union

import requests
from google.cloud import storage

from config import CHROMIUM_DASH_URL, LOCAL_BUCKET_NAME

VERSION_PATTERN = re.compile(r"^[1-9]\d*\.\d*\.[1-9]\d*\.\d*$")
VERSION_FILE_PATTERN = re.compile(
    r"^MAJOR=(?P<major>\d+)\nMINOR=(?P<minor>\d+)\nBUILD=(?P<build>\d+)\n"
    r"PATCH=(?P<patch>\d+)\n$")


class SkipProvider:
  pass


SKIP_PROVIDER = SkipProvider()


def is_valid_version(version: str) -> bool:
  """Validate that a version matches <major.minor.build.patch>"""
  if VERSION_PATTERN.match(version) is None:
    return False

  # Validate no leading zeros
  major, minor, build, patch = [int(part) for part in version.split(".")]
  return version == f"{major}.{minor}.{build}.{patch}"


class BaseVersionProvider(ABC):

  @abstractmethod
  def get_version(self, revision: str) -> Union[str, SkipProvider, None]:
    """Return the chrome version from a specific provider implementation.

    This method implements the provider-specific code to map a revision to the
    earliest chrome version where the revision is included.

    Args:
      revision (str): 40 character chromium revision

    Returns:
      str, SkipProvider, None: Version or None if commit is invalid or not
                               included in any version, or an error occurred.
                               Return SKIP_PROVIDER if this provider cannot
                               determine the version and should be skipped.
    """

  def process_version(self, revision: str,
                      provider: Optional['BaseVersionProvider'],
                      version: Optional[str]) -> None:
    """Process the version response if this provider is e.g. a caching provider.

    Args:
      revision (str): 40 character chromium revision
      provider (BaseVersionProvider): Provider of the current version
      version (str): Chrome version <major.minor.build.patch>
    """


class LocalMemoryProvider(BaseVersionProvider):
  """Retrieve chrome version from local memory.
  
  This cache is only valid for the lifetime of this app process.
  """

  def __init__(self):
    self.version_by_revision = dict()

  def get_version(self, revision: str) -> Union[Optional[str], SkipProvider]:
    return self.version_by_revision.get(revision, SKIP_PROVIDER)

  def process_version(self, revision: str, provider: 'BaseVersionProvider',
                      version: Optional[str]) -> None:
    # Do not cache responses from the provider itself
    if provider == self:
      return

    # Cache response
    # NOTE: We might want to expire a cached None response in case the revision
    #       will become part of a version. For now, we assume that the process
    #       lifetime will be sufficiently short.
    self.version_by_revision[revision] = version


class LocalBucketProvider(BaseVersionProvider):
  """Retrieve chrome version from the local bucket."""

  def __init__(self):
    self.bucket = storage.Client().get_bucket(LOCAL_BUCKET_NAME)

  def _get_bucket_path(self, revision: str) -> str:
    return f"version_by_revision/{revision}"

  def get_version(self, revision: str) -> Union[Optional[str], SkipProvider]:
    blob = self.bucket.get_blob(self._get_bucket_path(revision))

    if not blob:
      return SKIP_PROVIDER

    return blob.download_as_bytes().decode("utf-8")

  def process_version(self, revision: str, provider: 'BaseVersionProvider',
                      version: Optional[str]) -> None:
    # Do not cache responses from the provider itself or None
    if provider == self or version is None:
      return

    blob = self.bucket.blob(self._get_bucket_path(revision))
    blob.upload_from_string(version)


class ChromiumDashProvider(BaseVersionProvider):
  """Retrieve chrome version from chromiumdash (part of infra_internal)."""

  def get_version(self, revision: str) -> Union[Optional[str], SkipProvider]:
    try:
      response = requests.get(CHROMIUM_DASH_URL + revision).json()
    except Exception as e:
      logging.error('Invalid chromiumdash response %s', e)
      return SKIP_PROVIDER

    if "error" in response:
      if response["error"] == "Commit not found.":
        logging.info('Revision %s is not included in a version (yet)', revision)
        return SKIP_PROVIDER

      logging.error('Revision %s raised unexpected behaviour with chromiumdash',
                    revision)
      return SKIP_PROVIDER

    version = response.get("earliest")
    if not is_valid_version(version):
      logging.error("Invalid version %s received from chromiumdash", version)
      return SKIP_PROVIDER

    return version


class ChromiumRepositoryProvider(BaseVersionProvider):
  """Retrieve chromium version from the official repository.
  
  While we aim to retrieve the first version where a revision is included, the
  VERSION file for a specific revision returns the most recent version before
  and including this revision. E.g.

  03:14:41 → ee5e6b… → version push to 97.0.4692.0
  03:18:42 → f43c8b… → some patch
  04:52:41 → 57aabc… → version push to 97.0.4692.1

  This method returns the previous version 97.0.4692.0 for revision f43c8b…
  instead of 97.0.4692.1. However, only releases are are installed and they
  always refer to the correct revisions (ee5e6b… and 57aabc…).
  """

  def get_version(self, revision: str) -> Union[Optional[str], SkipProvider]:
    url = (f"https://chromium.googlesource.com/chromium/src/+/{revision}"
           f"/chrome/VERSION?format=TEXT")
    try:
      response = requests.get(url, timeout=2)
      if response.status_code == 404:
        logging.info('Revision %s not found in chromium repository', revision)
        return None
    except requests.exceptions.ReadTimeout:
      logging.warning(
          '2s timeout reached for revision %s in chromium '
          'repository', revision)
      return SKIP_PROVIDER

    # Parse version
    try:
      content = base64.b64decode(response.content).decode("utf-8")
    except binascii.Error:
      logging.error('VERSION file for revision %s is not base64 encoded',
                    revision)
      return SKIP_PROVIDER

    match = VERSION_FILE_PATTERN.match(content)
    if not match:
      logging.error('Cannot parse VERSION file for revision %s, found %s',
                    revision, content)
      return SKIP_PROVIDER

    version_parts = match.groupdict()
    return ".".join([
        version_parts["major"], version_parts["minor"], version_parts["build"],
        version_parts["patch"]
    ])


# The order is important since the next provider will only be requested if the
# current provider cannot find a matching version. Providers at the top are less
# complete but have a lower latency.
VERSION_PROVIDER_PIPELINE = [
    LocalMemoryProvider(),
    LocalBucketProvider(),
    ChromiumDashProvider(),
    ChromiumRepositoryProvider(),
]


def get_version_from_revision(revision: str) -> Optional[str]:
  """Return the earliest chrome version where the revision is included.

  Iterate over all providers as defined in VERSION_PROVIDER_PIPELINE until a
  version is found by calling `get_version`.

  Call `process_version` for all providers in reverse order to postprocess the
  response.

  Args:
    revision (str): 40 character chromium revision

  Returns:
    Optional[str]: Version or None if commit is invalid or not included in a
                   version.
  """
  # Validate revision format
  hexdigits = set(string.hexdigits.lower())
  if len(revision) != 40 or not all(d in hexdigits for d in revision):
    logging.info('Invalid revision format %s', revision)
    return None

  idx = None
  version = SKIP_PROVIDER
  for idx, version_provider in enumerate(VERSION_PROVIDER_PIPELINE):
    version = version_provider.get_version(revision)
    if version != SKIP_PROVIDER:
      break

  if version == SKIP_PROVIDER:  # No provider can determine the version
    version_provider = None
    version = None

  # Call `process_version` in reverse order
  if idx is not None:
    for response_provider in VERSION_PROVIDER_PIPELINE[idx::-1]:
      response_provider.process_version(revision, version_provider, version)

  return version
