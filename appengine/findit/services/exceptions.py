# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""This module Contains Customized Exceptions."""

class RetryException(Exception):
  def __init__(self, message, reason):
    self.error_message = message
    self.error_reason = reason