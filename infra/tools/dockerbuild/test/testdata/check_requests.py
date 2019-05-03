#!/usr/bin/env vpython
# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import sys
import requests

# We MUST hit something over https:// to test the most important code path.
if requests.get('https://www.google.com').status_code == 200:
  print('Google is up!')
  sys.exit(0)
else:
  print('Oh no, google is down')
  sys.exit(1)
