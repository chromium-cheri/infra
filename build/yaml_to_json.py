#!/usr/bin/env vpython
# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Small helper script to build.py to parse yaml which runs in vpython
environment because "yaml" library isn't available in system python.

See read_yaml() in build.py
"""

# [VPYTHON:BEGIN]
# wheel: <
#   name: "infra/python/wheels/pyyaml/${vpython_platform}"
#   version: "version:3.12"
# >
# [VPYTHON:END]

import json
import sys
import yaml

json.dump(yaml.safe_load(sys.stdin), sys.stdout)
