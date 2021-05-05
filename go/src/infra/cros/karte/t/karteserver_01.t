#!/usr/bin/env vpython3

# Copyright 2021 The Chromium OS Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# Check hello-world RPC no auth.

import os
import urllib.request

from commands import *

mydir = os.path.dirname(os.path.abspath(__file__))
os.chdir(mydir)
os.chdir('..')

print("1..2")

check_project_root()

background("./cmd/karteserver/karteserver", silent=True)
sleep(1)

contents = urlopen("http://localhost:8800/hello-world").read()

if b"Hello world" in contents:
    print("ok 1")
else:
    print(f"not ok 1 -- {s(contents)}")

if b"4a9cd07f-6dd9-4d00-9f99-4086b58045cb" in contents:
    print("ok 2")
else:
    print(f"not ok 2 -- {s(contents)}")
