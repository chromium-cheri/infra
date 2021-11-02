#!/usr/bin/env python3
# Copyright (c) 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os

REMOTE_BUCKET_NAME = "chrome-unsigned"
REMOTE_BUCKET_PATH = "desktop-5c0tCh/%s/mac64/devtools-frontend.zip"

# staging: chrome-devtools-frontend-extracted-dev
LOCAL_BUCKET_NAME = os.getenv("LOCAL_BUCKET")

CHROMIUM_DASH_URL = "https://chromiumdash.appspot.com/fetch_commit?commit="
