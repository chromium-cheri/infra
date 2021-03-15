# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import pytest
import datetime

import apache_beam as beam
from apache_beam.testing import test_pipeline
from apache_beam.io.gcp.datastore.v1new.types import Entity, Key
from apache_beam.testing.util import assert_that, equal_to

from chromeperf_pipelines import write_signal_quality


def test_write_signal_quality():
    with beam.TestPipeline as p:
        input = p | beam.Create([{
            "test": "ChromiumPerf/android-pixel2-perf/blink_perf/1",
            "culprit_found": 1,
            "bisection_count": 2,
        }, {
            "test": "ChromiumPerf/android-pixel2-perf/blink_perf/2",
            "culprit_found": 1,
            "bisection_count": 1,
        }, {
            "test": "ChromiumPerf/android-pixel2-perf/blink_perf/3",
            "culprit_found": 0,
            "bisection_count": 1,
        }])
        write_signal_quality.write_signal_quality("test", input)
