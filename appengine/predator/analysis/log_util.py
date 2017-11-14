# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging


def Logging(log, name, message, level, stackdriver_logging=True):
  if stackdriver_logging:
    getattr(logging, level)(message)

  if log:
    log.Logging(name, message, level)
