import apache_beam as beam
import collections
import re
import sets

UNKNOWN_ACTION = 0
CQ_START = 1
CQ_STOP = 2
PATCH_COMMITTED = 3
PATCH_COMMITTING = 4
PATCH_FAILED = 5
PATCH_READY_TO_COMMIT = 6
PATCH_START = 7
PATCH_STOP = 8
PATCH_THROTTLED = 9
PATCH_TREE_CLOSED = 10
VERIFIER_CUSTOM_TRYBOTS = 11
VERIFIER_ERROR = 12
VERIFIER_FAIL = 13
VERIFIER_JOBS_UPDATE = 14
VERIFIER_PASS = 15
VERIFIER_RETRY = 16
VERIFIER_SKIP = 17
VERIFIER_START = 18
VERIFIER_TIMEOUT = 19
VERIFIER_TRIGGER = 20
VERIFIER_NOTRY = 21

FAIL_TYPE_UNKNOWN = 0
FAIL_TYPE_INFRA = 1
FAIL_TYPE_COMPILE = 2
FAIL_TYPE_TEST = 3
FAIL_TYPE_INVALID = 4
FAIL_TYPE_PATCH = 5

class CQAttemptAccumulator(object):
  def __init__(self):
    self.fields = collections.defaultdict(lambda: None)
    self.other = collections.defaultdict(lambda: None)
    self.earliest_timestamp = None
    self.latest_timestamp = None
    self.other_keys = sets.Set([
        'first_verifier_trigger_msec',
        'patch_verifier_pass_msec',
        'patch_started_to_commit_msec',
        'patch_committed_msec',
        'patch_failed_msec',
    ])
    self.field_keys = sets.Set([
        'cq_name',
        'issue',
        'dry_run',
        'was_throttled',
        'waited_for_tree',
        'no_tryjobs_launched',
        'committed',
        'failed',
        'custom_trybots',
        'first_start_msec',
        'last_stop_msec',
        'infra_failures',
        'compile_failures',
        'test_failures',
        'invalid_test_results_failures',
        'patch_failures',
        'fail_type',
        'subproject',
        'attempt_start_msec',
        'total_failures',
        'first_stop_msec',
        'last_start_msec',
        'first_stop_msec',
        'cq_pickup_latency_sec',
        'cq_launch_latency_sec',
        'verifier_pass_latency_sec',
        'tree_check_and_throttle_latency_sec',
        'vcs_commit_latency_sec',
        'click_to_failure_sec',
        'click_to_patch_committed_sec',
        'click_to_result_sec',
    ])
    self.true_if_action = {
        PATCH_THROTTLED: 'was_throttled',
        PATCH_TREE_CLOSED: 'waited_for_tree',
        VERIFIER_NOTRY: 'no_tryjobs_launched',
        PATCH_COMMITTED: 'committed',
        PATCH_FAILED: 'failed',
        VERIFIER_CUSTOM_TRYBOTS: 'custom_trybots',
    }
    self.action_timestamp_keys = {
        PATCH_START: ['first_start_msec', 'last_start_msec'],
        PATCH_STOP: ['first_stop_msec', 'last_stop_msec'],
        VERIFIER_TRIGGER: ['first_verifier_trigger_msec'],
        VERIFIER_PASS: ['patch_verifier_pass_msec'],
        PATCH_COMMITTING: ['patch_started_to_commit_msec'],
        PATCH_COMMITTED: ['patch_committed_msec'],
        PATCH_FAILED: ['patch_failed_msec'],
    }
    self.fail_count_keys = {
        FAIL_TYPE_INFRA: 'infra_failures',
        FAIL_TYPE_COMPILE: 'compile_failures',
        FAIL_TYPE_TEST: 'test_failures',
        FAIL_TYPE_INVALID: 'invalid_test_results_failures',
        FAIL_TYPE_PATCH: 'patch_failures',
    }
    self.lasts = ['last_stop_msec', 'last_start_msec', 'fail_type']
    self.firsts = [
        'first_start_msec',
        'first_stop_msec',
        'first_verifier_trigger_msec',
        'patch_verifier_pass_msec',
        'patch_started_to_commit_msec',
        'patch_committed_msec',
        'patch_failed_msec',
    ]
    self.sums = [
        'infra_failures',
        'compile_failures',
        'test_failures',
        'invalid_test_results_failures',
        'patch_failures',
        'total_failures',
    ]
    Difference = collections.namedtuple(
        'Difference', ['key', 'minuend', 'subtrahend'])
    self.differences = [
      Difference(
        'cq_pickup_latency_sec',
        'first_start_msec',
        'attempt_start_msec'
      ),
      Difference(
        'cq_launch_latency_sec',
        'first_verifier_trigger_msec',
        'attempt_start_msec'
      ),
      Difference(
        'verifier_pass_latency_sec',
        'patch_verifier_pass_msec',
        'attempt_start_msec'
      ),
      Difference(
        'tree_check_and_throttle_latency_sec',
        'patch_started_to_commit_msec',
        'patch_verifier_pass_msec'
      ),
      Difference(
        'vcs_commit_latency_sec',
        'patch_committed_msec',
        'patch_started_to_commit_msec'
      ),
      Difference(
        'click_to_failure_sec',
        'patch_failed_msec',
        'attempt_start_msec'
      ),
      Difference(
        'click_to_patch_committed_sec',
        'patch_committed_msec',
        'attempt_start_msec'
      ),
      Difference(
        'click_to_result_sec',
        'last_stop_msec',
        'attempt_start_msec'
      )
    ]
    for key in self.sums:
      self.set(key, 0)
    for key in self.true_if_action.values():
      self.set(key, False)

  def set(self, key, value):
    if key in self.field_keys:
      self.fields[key] = value
    elif key in self.other_keys:
      self.other[key] = value
    else:
      raise KeyError

  def get(self, key):
    if key in self.field_keys:
      return self.fields[key]
    elif key in self.other_keys:
      return self.other[key]
    else:
      raise KeyError

  @staticmethod
  def get_subproject(files):
    for f in files:
      if re.match('third_party/WebKit*', f):
        return 'blink'

  # safety checks?
  def set_initial_values(self, attempt_start_usec, issue, dry_run, cq_name,
                         files, timestamp):
    self.set('attempt_start_msec', attempt_start_usec / 1000)
    self.set('issue', issue)
    self.set('dry_run', dry_run)
    self.set('cq_name', cq_name)
    self.set('subproject', self.get_subproject(files))
    self.earliest_timestamp = timestamp
    self.latest_timestamp = timestamp

  def update_timestamp_key(self, key, timestamp_msec):
    current = self.get(key)
    if current is None or (key in self.firsts and timestamp_msec < current) or \
        (key in self.lasts and timestamp_msec > current):
      self.set(key, timestamp_msec)

  def update_fail_type(self, fail_type, timestamp_msec):
    current = self.get('patch_failed_msec')
    if current is None or timestamp_msec >= current:
      self.set('fail_type', fail_type)

  def add_action(self, action, fail_type, timestamp_msec):
    if action in self.true_if_action.keys():
      self.set(self.true_if_action[action], True)
    if action in self.action_timestamp_keys:
      for key in self.action_timestamp_keys.get(action):
        self.update_timestamp_key(key, timestamp_msec)
    if action == PATCH_FAILED:
      self.update_fail_type(fail_type, timestamp_msec)

  def increment_failures(self, failed_jobs):
    for job in failed_jobs:
      if job.get('master'):
        self.set('total_failures', self.get('total_failures') + 1)
      key = self.fail_count_keys.get(job.get('fail_type'))
      if key:
        self.set(key, self.get(key) + 1)

  def add_row(self, row):
    timestamp = row.get('timestamp_msec')
    if self.earliest_timestamp is None:
      self.set_initial_values(row.get('attempt_start_usec'), row.get('issue'),
                              row.get('dry_run'), row.get('cq_name'),
                              row.get('files'), timestamp)
    self.add_action(row.get('action'), row.get('fail_type'),
                    timestamp)
    self.latest_timestamp = max(self.latest_timestamp, timestamp)
    self.earliest_timestamp = min(self.earliest_timestamp, timestamp)
    failed_jobs = (row.get('failure_reason').get('failed_try_jobs') if
                   row.get('failure_reason') else [])
    self.increment_failures(failed_jobs)

  def __eq__(self, other):
    return self.__dict__ == other.__dict__

  def merge(self, other):
    if other.earliest_timestamp < self.earliest_timestamp:
      self.earliest_timestamp = other.earliest_timestamp
    if other.latest_timestamp > self.latest_timestamp:
      self.latest_timestamp = other.latest_timestamp
    for key in self.firsts:
      if not self.get(key) or other.get(key) < self.get(key):
        self.set(key, other.get(key))
    for key in self.lasts:
      if not self.get(key) or other.get(key) > self.get(key):
        self.set(key, other.get(key))
    for key in self.sums:
      self.set(key, self.get(key) + other.get(key))

  @staticmethod
  def get_difference_sec(a, b):
    if not a or not b:
      return None
    return (a - b) / 1000

  def as_completed_attempt_row(self):
    for d in self.differences:
      self.set(d.key, self.get_difference_sec(self.get(d.minuend),
                                              self.get(d.subtrahend)))
    return dict(self.fields)

class CombineEventsToAttempt(beam.CombineFn):
  def create_accumulator(self):
    return CQAttemptAccumulator()

  def add_input(self, accumulator, i):
    for row in i:
      accumulator.add_row(row)
    return accumulator

  def merge_accumulators(self, accumulators):
    if len(accumulators) == 0:
      return self.create_accumulator()
    if len(accumulators) == 1:
      return accumulators[0]
    merged = accumulators[0]
    for a in accumulators[1:]:
      merged.merge(a)
    return merged

  def extract_output(self, a):
    return a.as_completed_attempt_row()

def main():
  q = "SELECT attempt_start_usec, action, issue, dry_run, cq_name, files, \
       timestamp_msec, failure_reason \
       FROM `chrome-infra-events.test_data.fake_cq_events` \
       WHERE attempt_start_usec IS NOT NULL"
  p = beam.Pipeline(argv=['--project', 'chrome-infra-events'])
  _ = (p
   | beam.Read(beam.io.BigQuerySource(query=q,
                                      flatten_results=False,
                                      use_standard_sql=True))
   | beam.Map(lambda e: (e['attempt_start_usec'], e))
   | beam.GroupByKey()
   | beam.CombinePerKey(CombineEventsToAttempt())
   | beam.io.WriteToText('o.txt'))
  p.run()

if __name__ == '__main__':
  main()
