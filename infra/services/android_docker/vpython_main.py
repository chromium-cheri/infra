#!/usr/bin/env vpython
# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""This file serves as an alternative entry-point for the swarm_docker package.

It replaces infra's VENV (invoked via the //run.py tool) with vpython. The
following vpython spec handles the needed non-std py libs, while the system
path manipulation below it handles the path setup.

This should allow the package to be invoked by either vpython or //run.py.

TODO(crbug.com/977627): Migrate all *_docker packages to vpython and tear out
VENV support if things work well.
"""

import os
import sys

ROOT_INFRA_DIR = os.path.abspath(
    os.path.join(os.path.dirname(__file__), '..', '..', '..'))
sys.path.insert(0, ROOT_INFRA_DIR)

from infra.services.android_docker import __main__ as android_docker_main
from infra.services.swarm_docker import main_helpers


if __name__ == '__main__':
  with main_helpers.main_wrapper():
    sys.exit(android_docker_main.main())
