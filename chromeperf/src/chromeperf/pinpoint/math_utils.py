# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Basic statistics-related math functions used by Pinpoint."""

import math


def Iqr(values):
    """Returns the interquartile range of an iterable of values.

    The quartiles used correspond to "Method 3" in:
      https://en.wikipedia.org/wiki/Quartile
    """
    return Percentile(values, 0.75) - Percentile(values, 0.25)


def Percentile(values, percentile):
    """Returns a percentile of an iterable of values. C = 1/2

    The closest ranks are interpolated as in "C = 1/2" in:
      https://en.wikipedia.org/wiki/Percentile
    """
    values = sorted(values)
    index = float(len(values)) * percentile - 0.5
    floor = max(math.floor(index), 0)
    ceil = min(math.ceil(index), len(values) - 1)
    if floor == ceil:
        return values[int(index)]
    low = values[int(floor)] * (ceil - index)
    high = values[int(ceil)] * (index - floor)
    return low + high
