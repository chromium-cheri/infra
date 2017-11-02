# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


def info(log, name, message):
  if log:
    log.info(name, message)


def warning(log, name, message):
  if log:
    log.warning(name, message)


def error(log, name, message):
  if log:
    log.error(name, message)
