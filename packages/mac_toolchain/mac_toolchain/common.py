# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging


def setup_logging(quiet, logger=logging.getLogger()):
  logging.basicConfig()
  logger.setLevel(logging.WARNING if quiet else logging.DEBUG)
