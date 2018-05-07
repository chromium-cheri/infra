# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Utility functions for processing floating point operations."""

EPSILON = 0.000001


def Equals(float_a, float_b):
  return abs(float_a - float_b) <= EPSILON
