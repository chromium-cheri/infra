# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import unittest

import mock

from infra_libs.ts_mon.common import metrics
from infra_libs.ts_mon.common import helpers


class ScopedIncrementCounterTest(unittest.TestCase):

  def test_success(self):
    counter = mock.Mock(metrics.CounterMetric)
    with helpers.ScopedIncrementCounter(counter):
      pass
    counter.increment.assert_called_once_with({'status': 'success'})

  def test_exception(self):
    counter = mock.Mock(metrics.CounterMetric)
    with self.assertRaises(Exception):
      with helpers.ScopedIncrementCounter(counter):
        raise Exception()
    counter.increment.assert_called_once_with({'status': 'failure'})

  def test_custom_status(self):
    counter = mock.Mock(metrics.CounterMetric)
    with helpers.ScopedIncrementCounter(counter) as sc:
      sc.set_status('foo')
    counter.increment.assert_called_once_with({'status': 'foo'})

  def test_set_failure(self):
    counter = mock.Mock(metrics.CounterMetric)
    with helpers.ScopedIncrementCounter(counter) as sc:
      sc.set_failure()
    counter.increment.assert_called_once_with({'status': 'failure'})

  def test_custom_status_and_exception(self):
    counter = mock.Mock(metrics.CounterMetric)
    with self.assertRaises(Exception):
      with helpers.ScopedIncrementCounter(counter) as sc:
        sc.set_status('foo')
        raise Exception()
    counter.increment.assert_called_once_with({'status': 'foo'})

  def test_multiple_custom_status_calls(self):
    counter = mock.Mock(metrics.CounterMetric)
    with helpers.ScopedIncrementCounter(counter) as sc:
      sc.set_status('foo')
      sc.set_status('bar')
    counter.increment.assert_called_once_with({'status': 'bar'})

  def test_custom_label_success(self):
    counter = mock.Mock(metrics.CounterMetric)
    with helpers.ScopedIncrementCounter(counter, 'a', 'b', 'c'):
      pass
    counter.increment.assert_called_once_with({'a': 'b'})

  def test_custom_label_exception(self):
    counter = mock.Mock(metrics.CounterMetric)
    with self.assertRaises(Exception):
      with helpers.ScopedIncrementCounter(counter, 'a', 'b', 'c'):
        raise Exception()
    counter.increment.assert_called_once_with({'a': 'c'})


class ScopedDurationCounterTest(unittest.TestCase):
  def setUp(self):
    # To avoid floating point nightmare, use values which are exact in IEEE754.
    mock.patch('infra_libs.ts_mon.common.helpers._now', autospec=True,
               side_effect=[0.25, 0.50]).start()

  def tearDown(self):
    mock.patch.stopall()

  def test_now_coverage(self):
    mock.patch.stopall()
    with mock.patch('time.time', autospec=True, return_value=10.0):
      self.assertEqual(helpers._now(), 10.0)

  def test_success(self):
    metric = mock.Mock(metrics.CumulativeDistributionMetric)
    with helpers.ScopedDurationsMetric(metric):
      pass
    metric.add.assert_called_once_with(0.25, {'status': 'success'})

  def test_exception(self):
    metric = mock.Mock(metrics.CumulativeDistributionMetric)
    with self.assertRaises(Exception):
      with helpers.ScopedDurationsMetric(metric):
        raise Exception()
    metric.add.assert_called_once_with(0.25, {'status': 'failure'})

  def test_custom_status(self):
    metric = mock.Mock(metrics.CumulativeDistributionMetric)
    with helpers.ScopedDurationsMetric(metric) as sd:
      sd.set_status('foo')
    metric.add.assert_called_once_with(0.25, {'status': 'foo'})

  def test_set_failure(self):
    metric = mock.Mock(metrics.CumulativeDistributionMetric)
    with helpers.ScopedDurationsMetric(metric) as sd:
      sd.set_failure()
    metric.add.assert_called_once_with(0.25, {'status': 'failure'})

  def test_custom_status_and_exception(self):
    metric = mock.Mock(metrics.CumulativeDistributionMetric)
    with self.assertRaises(Exception):
      with helpers.ScopedDurationsMetric(metric) as sd:
        sd.set_status('foo')
        raise Exception()
    metric.add.assert_called_once_with(0.25, {'status': 'foo'})

  def test_multiple_custom_status_calls(self):
    metric = mock.Mock(metrics.CumulativeDistributionMetric)
    with helpers.ScopedDurationsMetric(metric) as sd:
      sd.set_status('foo')
      sd.set_status('bar')
    metric.add.assert_called_once_with(0.25, {'status': 'bar'})

  def test_custom_success(self):
    metric = mock.Mock(metrics.CumulativeDistributionMetric)
    with helpers.ScopedDurationsMetric(metric, 'label', 'ok', 'fail',
                                       units_per_second=1000.0):
      pass
    metric.add.assert_called_once_with(250.0, {'label': 'ok'})

  def test_custom_exception(self):
    metric = mock.Mock(metrics.CumulativeDistributionMetric)
    with self.assertRaises(Exception):
      with helpers.ScopedDurationsMetric(metric, 'label', 'ok', 'fail',
                                         units_per_second=0.5):
        raise Exception()
    metric.add.assert_called_once_with(0.125, {'label': 'fail'})
