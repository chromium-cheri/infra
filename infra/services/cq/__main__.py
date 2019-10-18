# Copyright (c) 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Commit queue executable."""

import sys

from infra_internal.services.cq import cq


if __name__ == '__main__':
  sys.exit(cq.run(sys.argv[1:]))
