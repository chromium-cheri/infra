# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

try:
  import six
  assert False, "Script A imported 'six', but has an empty venv!"
except ImportError:
  pass

import os
import subprocess
import sys

print "I'm in script A"

MY_DIR = os.path.dirname(os.path.abspath(__file__))
subprocess.check_call([
  sys.executable, os.path.join(MY_DIR, 'test_handoff.py.triggered')])
