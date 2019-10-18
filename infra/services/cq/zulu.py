# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Functions to ensure all datetime objects elsewhere are timezone-aware.

Zulu stands for UTC timezone offset of 00:00.
For more - see infra_libs.time_functions package (aka stiptime).
"""

import datetime

import pytz

import infra_libs.time_functions.zulu as ilzulu


def to_utc(d):
  assert is_naive(d)
  return d.replace(tzinfo=pytz.UTC)


def now():
  return to_utc(datetime.datetime.utcnow())


def utc(*args):
  """Y,M,D, h,m,s => UTC-aware datetime."""
  return to_utc(datetime.datetime(*args))


def is_naive(d):
  """Check whether datetime object is timezone (offset) aware."""
  # Hint: nothing should be naive in CQ code.
  return d.tzinfo is None


def parse_stiptime(v):
  return to_utc(ilzulu.parse_zulu_time(v))


def timestamp_usec(d):
  assert isinstance(d, datetime.datetime), (type(d), d)
  return int((d - EPOCH).total_seconds() * 1e6)


EPOCH = to_utc(datetime.datetime.utcfromtimestamp(0))
