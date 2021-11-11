#!/usr/bin/env python3
# Copyright (c) 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import requests
from google.cloud import storage

from config import CHROMIUM_DASH_URL, LOCAL_BUCKET_NAME, REMOTE_BUCKET_NAME


class LocalBucketCheck:
  """Check for `LOCAL_BUCKET` environment"""
  message = ("No local storage bucket provided; set environment variable "
             "`LOCAL_BUCKET`")

  @property
  def is_fulfilled(self) -> bool:
    return bool(LOCAL_BUCKET_NAME)


class RemoteBucketPermissionCheck:
  """Check access to the remote bucket"""
  message = (
      f"No permissions to access remote bucket {REMOTE_BUCKET_NAME}; check "
      "permissions")

  @property
  def is_fulfilled(self) -> bool:
    try:
      bucket = storage.Client().get_bucket(REMOTE_BUCKET_NAME)
      print(bucket)
      return bool(bucket)
    except Exception:
      return False


class ChromiumDashReachableCheck:
  """Check availability of chromiumdash"""
  message = (
      f"No permissions to access remote bucket {REMOTE_BUCKET_NAME}; check "
      "permissions")

  @property
  def is_fulfilled(self) -> bool:
    url = f"{CHROMIUM_DASH_URL}1d32b169326531e600d836bd395efc1b53d0f6ef"
    response = None
    try:
      response = requests.get(url)
      response_json = response.json()
    except Exception:
      return False

    if response.status_code != 200:
      return False

    return response_json.get("earliest") == "94.0.4606.71"


def run() -> None:
  checks = [
      LocalBucketCheck(),
      RemoteBucketPermissionCheck(),
      ChromiumDashReachableCheck(),
  ]

  failed_checks = [c for c in checks if not c.is_fulfilled]
  error_lines = [
      f" * {c.__class__.__name__}: {c.message}" for c in failed_checks
  ]

  assert len(failed_checks) == 0, (
      f"{len(failed_checks)} startup check(s) failed:\n" +
      "\n".join(error_lines))
