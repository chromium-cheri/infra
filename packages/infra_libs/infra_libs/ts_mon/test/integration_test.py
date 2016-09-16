import argparse
import os
import unittest

from infra_libs import ts_mon

@unittest.skipIf(not os.getenv('INTEGRATION', False),
                 'Integration test is not enabled.')
class IntegrationTest(unittest.TestCase): #pragma: no cover
  """Initialise metrics and send to MonAPI for real."""

  def test_send(self):
    credential_file = os.getenv('CREDENTIAL_FILE_PATH')
    ldap = os.getenv('USER', 'unknown')

    if credential_file is None:
      raise Exception('Integration test is enabled. Please set '
                      'CREDENTIAL_FILE_PATH.')

    opts = argparse.Namespace(
        ts_mon_use_new_proto=True,
        ts_mon_config_file='dont_care',
        ts_mon_autogen_hostname=False,
        ts_mon_flush='manual',
        ts_mon_endpoint='https://prodxmon-pa.googleapis.com/v1:insert',
        ts_mon_credentials=credential_file,
        ts_mon_metric_name_prefix='/ts_mon/test/',
        ts_mon_target_type='task',
        ts_mon_task_service_name='bot',
        ts_mon_task_job_name='test',
        ts_mon_task_region='region',
        ts_mon_task_hostname=ldap,
        ts_mon_task_number=0)
    ts_mon.process_argparse_options(opts)

    counter = ts_mon.CounterMetric('counter')
    counter.increment({'field': 1})
    counter.increment_by(2, {'field': 2})
    counter.increment_by(4, {'field': 3})

    gauge = ts_mon.GaugeMetric('gauge')
    gauge.set(10)

    cumulative_dist = ts_mon.CumulativeDistributionMetric(
        'cumulative_dist',
        bucketer=ts_mon.FixedWidthBucketer(0.1, 10))
    cumulative_dist.add(0.0)
    cumulative_dist.add(0.1)
    cumulative_dist.add(0.2)
    cumulative_dist.add(0.3)
    cumulative_dist.add(0.4)
    cumulative_dist.add(0.5)
    cumulative_dist.add(0.6)
    cumulative_dist.add(0.7)
    cumulative_dist.add(0.8)
    cumulative_dist.add(0.9)
    cumulative_dist.add(1.0)

    ts_mon.flush()

