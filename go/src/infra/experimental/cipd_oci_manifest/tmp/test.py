#!/usr/bin/env python3
# Copyright 2025 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# Instructions:
#
# Populate subdirectories with cipd package files, e.g.
#
#   $ mkdir something
#   $ cd something
#   $ cipd fetch-package path/to/some/package -version whatever -out something.pkg
#
# Run test.py to generate all manifest flavors.

import glob
import subprocess
from pathlib import Path

ToolPath = Path(__file__).parent.parent.absolute()

FLAVORS = ("oci", "jsonpb", "pb")

for ifile in glob.glob("*/*.pkg"):
  for flavor in FLAVORS:
    args = ["go", "run", str(ToolPath), ifile, flavor]
    print(f"running {' '.join(args)}")
    subprocess.check_call(args)
