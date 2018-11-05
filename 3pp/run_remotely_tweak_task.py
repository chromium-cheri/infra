#!/usr/bin/env python
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json
import sys

d = json.load(sys.stdin)
for s in d['job_slices']:
  cache_list = s['systemland']['task_slice']['properties']['caches']
  for i, itm in cache_list:
    if itm['path'] == 'cache/builder':
      cache_list.pop(i)
      break
json.dump(sys.stdout, d)
