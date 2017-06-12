# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Actual WSGI app instantiations used from app.yaml.

Function 'frontend.initialize' must be called from a separate module
not imported in tests.
"""

import os
import sys

# AppEngine supplies its own "google" domain.
# Add our vendored protobuf to the list of permissible "google" package paths.
import google

APP_DIR = os.path.dirname(os.path.abspath(__file__))
protobuf_path = os.path.join(
    APP_DIR, 'components', 'third_party', 'protobuf', 'google')
sys.path.append(protobuf_path)
google.__path__.append(protobuf_path)

# Assert that "google.protobuf" imports.
import google.protobuf

import main

html, endpoints, backend = main.initialize()
