# Copyright (c) 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os

from config import BUILD_BUCKET_NAME, LOCAL_BUCKET_NAME, CHROMIUM_DASH_URL
from google.cloud import storage
import requests


NO_CLOUD = os.getenv("NO_CLOUD") == "1" 

class LocalBucketCheck:
  """Check for `LOCAL_BUCKET` environment"""
  message = (
      "No local storage bucket provided; set environment variable "
      "`LOCAL_BUCKET` or `NO_CLOUD=1`"
  )

  @property
  def is_fulfilled(self) -> bool:
    return bool(NO_CLOUD) or bool(LOCAL_BUCKET_NAME)


class BuildBucketPermissionCheck:
  """Check access to the build bucket"""
  message = (
      f"No permissions to access build bucket {BUILD_BUCKET_NAME}; check "
      "permissions or set `NO_CLOUD=1`"
  )

  @property
  def is_fulfilled(self) -> bool:
    if NO_CLOUD:
      return True

    try:
      bucket = storage.Client().get_bucket(BUILD_BUCKET_NAME)
      return bool(bucket)
    except Exception:
      return False


class ChromiumDashReachableCheck:
  """Check availability of chromiumdash"""
  message = (
      f"No permissions to access build bucket {BUILD_BUCKET_NAME}; check "
      "permissions or set `NO_CLOUD=1`"
  )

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
      BuildBucketPermissionCheck(),
      ChromiumDashReachableCheck(),
  ]

  failed_checks = [c for c in checks if not c.is_fulfilled]
  error_lines = [
    f" * {c.__class__.__name__}: {c.message}"
    for c in failed_checks
  ]

  assert len(failed_checks) == 0, (
    f"{len(failed_checks)} startup check(s) failed:\n" + 
    "\n".join(error_lines)
  )
