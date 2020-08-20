# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Event model for Task evaluation."""
import collections

from chromeperf.engine.pb import event_pb2


Event = event_pb2.Event


def SelectEvent(target_task=None):
  event = event_pb2.Event()
  event.type = 'select'
  event.target_task = target_task
  # event.payload is not set.
  return event
