import unittest
import completed_cq_attempts as job

class TestCQAttemptAccumulator(unittest.TestCase):
  def test_set_initial_values(self):
    attempt_start_usec = 1493833887558000
    timestamp_msec = 1493833887565
    a = job.CQAttemptAccumulator()
    a.set_initial_values(attempt_start_usec, 489425, True,
                         'chromium', [], timestamp_msec)
    expected_values = {
        'attempt_start_msec': attempt_start_usec / 1000,
        'issue': 489425,
        'dry_run': True,
        'cq_name': 'chromium',
        'subproject': None
    }
    for key, value in expected_values.iteritems():
      self.assertEqual(a.get(key), value)
    self.assertEqual(a.earliest_timestamp, timestamp_msec)
    self.assertEqual(a.latest_timestamp, timestamp_msec)

  def test_set_and_get(self):
    a = job.CQAttemptAccumulator()
    cq_name = 'chromium'
    a.set('cq_name', cq_name)
    self.assertEqual(a.get('cq_name'), cq_name)
    patch_failed_msec = 1493833887558
    a.set('patch_failed_msec', patch_failed_msec)
    self.assertEqual(a.get('patch_failed_msec'), patch_failed_msec)
    with self.assertRaises(KeyError):
      a.set('bad_key', 0)
    with self.assertRaises(KeyError):
      a.get('bad_key')

  def test_get_subproject(self):
    subproject = job.CQAttemptAccumulator.get_subproject(['gpu/kGpuDevice.h'])
    self.assertIsNone(subproject)
    blink_file = 'third_party/WebKit/Source/PaintLayerScrollableArea.h'
    subproject = job.CQAttemptAccumulator.get_subproject([blink_file])
    self.assertEqual(subproject, 'blink')

  def test_update_timestamp_key(self):
    a = job.CQAttemptAccumulator()
    first_key = 'first_verifier_trigger_msec'
    self.assertTrue(first_key in a.firsts)
    last_key = 'last_stop_msec'
    self.assertTrue(last_key in a.lasts)
    cases = [
        (first_key, None, 1493833887565, 1493833887565),
        (first_key, 1493833887565, 1493833887564, 1493833887564),
        (first_key, 1493833887565, 1493833887566, 1493833887565),
        (last_key, None, 1493833887565, 1493833887565),
        (last_key, 1493833887565, 1493833887564, 1493833887565),
        (last_key, 1493833887565, 1493833887566, 1493833887566),
    ]
    for (key, current_ts, action_ts, expected_ts) in cases:
      a.set(key, current_ts)
      a.update_timestamp_key(key, action_ts)
      self.assertEqual(a.get(key), expected_ts)

  def test_update_fail_type(self):
    a = job.CQAttemptAccumulator()
    fail_type = job.FAIL_TYPE_COMPILE
    cases = [
        (None, 1493833887565, fail_type),
        (1493833887565, 1493833887564, None),
        (1493833887565, 1493833887566, fail_type),
    ]
    for (current_ts, fail_ts, expected_fail_type) in cases:
      a.set('fail_type', None)
      a.set('patch_failed_msec', current_ts)
      a.update_fail_type(fail_type, fail_ts)
      self.assertEqual(a.get('fail_type'), expected_fail_type)

  def test_add_action(self):
    a = job.CQAttemptAccumulator()
    new_action = job.PATCH_FAILED
    fail_type = job.FAIL_TYPE_INFRA
    timestamp_msec = 1493833887565
    a.add_action(new_action, fail_type, timestamp_msec)
    for action, key in a.true_if_action.iteritems():
      if action == new_action:
        self.assertTrue(a.get(key))
      else:
        self.assertFalse(a.get(key))
    for action, keys in a.action_timestamp_keys.iteritems():
      if not action == new_action:
        for key in keys:
          self.assertIsNone(a.get(key))
    self.assertEqual(a.get('patch_failed_msec'), timestamp_msec)
    self.assertEqual(a.get('fail_type'), fail_type)

  def test_increment_failures(self):
    a = job.CQAttemptAccumulator()
    failed_jobs = [
        {'master': 'master.chromium.linux'},
        {'fail_type': job.FAIL_TYPE_INFRA},
        {'master': 'master.chromium.mac', 'fail_type': job.FAIL_TYPE_COMPILE},
    ]
    a.increment_failures(failed_jobs)
    self.assertEqual(a.get('total_failures'), 2)
    self.assertEqual(a.get('infra_failures'), 1)
    self.assertEqual(a.get('compile_failures'), 1)
    self.assertEqual(a.get('patch_failures'), 0)

  def test_add_row(self):
    a = job.CQAttemptAccumulator()
    attempt_start_ms = 1493833887558
    patch_start_ms = 1493833887559
    a.add_row({
        'attempt_start_usec': attempt_start_ms * 1000,
        'timestamp_msec': patch_start_ms,
        'files': ['fake_file'],
        'issue': 489425,
        'cq_name': 'chromium',
        'action': job.PATCH_START,
        'fail_type': None,
        'failure_reason': {},
        'dry_run': False,
    })
    expected_values = {
        'attempt_start_msec': attempt_start_ms,
        'issue': 489425,
        'dry_run': False,
        'cq_name': 'chromium',
        'subproject': None,
        'first_start_msec': patch_start_ms,
        'last_start_msec': patch_start_ms,
    }
    self.assertEqual(a.earliest_timestamp, patch_start_ms)
    self.assertEqual(a.latest_timestamp, patch_start_ms)
    for key, value in expected_values.iteritems():
      self.assertEqual(a.get(key), value)
    patch_failed_ms = 1493833887560
    a.add_row({
        'attempt_start_usec': attempt_start_ms * 1000,
        'timestamp_msec': patch_failed_ms,
        'files': ['fake_file'],
        'issue': 489425,
        'cq_name': 'chromium',
        'action': job.PATCH_FAILED,
        'fail_type': job.FAIL_TYPE_TEST,
        'failure_reason': {
            'failed_try_jobs': [
                {'master': 'master.chromium.win',
                 'fail_type': job.FAIL_TYPE_INVALID}
            ]
        },
        'dry_run': False,
    })
    expected_values = {
        'attempt_start_msec': attempt_start_ms,
        'issue': 489425,
        'dry_run': False,
        'cq_name': 'chromium',
        'subproject': None,
        'first_start_msec': patch_start_ms,
        'last_start_msec': patch_start_ms,
        'failed': True,
        'patch_failed_msec': patch_failed_ms,
        'fail_type': job.FAIL_TYPE_TEST,
        'total_failures': 1,
        'invalid_test_results_failures': 1,
    }
    self.assertEqual(a.earliest_timestamp, patch_start_ms)
    self.assertEqual(a.latest_timestamp, patch_failed_ms)
    for key, value in expected_values.iteritems():
      self.assertEqual(a.get(key), value)

  def test_get_difference_sec(self):
    self.assertEqual(job.CQAttemptAccumulator.get_difference_sec(2000, 1000), 1)
    self.assertIsNone(job.CQAttemptAccumulator.get_difference_sec(None, 1000))

  def test_merge(self):
    a = job.CQAttemptAccumulator()
    b = job.CQAttemptAccumulator()
    latest = 1493833887566
    earliest = 1493833887559
    first_start  = 1493833887559
    last_start = 1493833887566
    a.earliest_timestamp = earliest + 1
    a.latest_timestamp = latest
    a.set('first_start_msec', first_start + 1)
    a.set('last_start_msec', last_start - 1)
    a.set('infra_failures', 2)
    b.earliest_timestamp =  earliest
    b.latest_timestamp = latest - 1
    b.set('first_start_msec', first_start)
    b.set('last_start_msec', last_start)
    b.set('infra_failures', 3)
    a.merge(b)
    self.assertEqual(a.earliest_timestamp, earliest)
    self.assertEqual(a.latest_timestamp, latest)
    self.assertEqual(a.get('first_start_msec'), first_start)
    self.assertEqual(a.get('last_start_msec'), last_start)
    self.assertEqual(a.get('infra_failures'), 5)

    c = job.CQAttemptAccumulator()
    latest += 1
    c.latest_timestamp = latest
    c.earliest_timestamp = earliest + 1
    c.set('first_start_msec', first_start + 2)
    c.set('last_start_msec', last_start - 2)
    a.merge(c)
    self.assertEqual(a.earliest_timestamp, earliest)
    self.assertEqual(a.latest_timestamp, latest)
    self.assertEqual(a.get('first_start_msec'), first_start)
    self.assertEqual(a.get('last_start_msec'), last_start)
    self.assertEqual(a.get('infra_failures'), 5)

  def test_as_completed_attempt_row(self):
    a = job.CQAttemptAccumulator()
    stop = 1493833887000
    start = 1493833886000
    a.set('last_stop_msec', stop)
    a.set('attempt_start_msec', start)
    completed_attempt = a.as_completed_attempt_row()
    self.assertEqual(completed_attempt.get('click_to_result_sec'),
                     (stop - start) / 1000)
    for key in a.fields:
      del(completed_attempt[key])
    self.assertEqual(completed_attempt, {})


if __name__ == '__main__':
  unittest.main()
