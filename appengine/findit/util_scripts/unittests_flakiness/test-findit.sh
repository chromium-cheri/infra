#!/bin/bash

# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# Run Findit's unittests (or a subset thereof) a number of times after a gclient
# sync.

# Skip revision if cannot gclient sync
gclient sync || exit 125

for value in `seq 1 $1`; do
  python test.py test appengine/findit:*$2 --no-coverage || { echo "failed after $value"; exit 1 ; }
done
exit 0
