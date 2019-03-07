import json
import logging

from collections import defaultdict
from gae_libs import appengine_util
from services import bigquery_helper

class BuildResult():
  """Simple container to hold results from a buildbucket build."""
  def __init__(self, build_name, bb_id, result, failure_reason, failing_steps):
    self.build_name = build_name
    self.bb_id = bb_id
    self.result = result # 'PASS' or 'FAIL'
    if isinstance(failure_reason, unicode):
      self.failure_reason = failure_reason.encode("utf-8")
    else:
      self.failure_reason = failure_reason
    self.failing_steps = failing_steps

# Buildbucket queries are lumped into large batches to speed up the script.
class BBQuery():
  def __init__(self):

    # Query limit is 256K characters. At 19 characters per bb_id [20 with
    # comma], a reasonable limit is 10,000
    self.batch_size = 10000
    self.current_size = 0

    # Each buildbucket ID is mapped to a key.
    self.bb_id_to_key = defaultdict(lambda: [])

    # In progress query. Only valid after Fire() has been called.
    self.rows = None

    self.asdf_bbids_add_count = 0
    self.asdf_bbids_add_count2 = 0
  def ShouldFire(self):
    return len(self.bb_id_to_key) >= self.batch_size

  def AddBBIds(self, bb_ids, key):
    self.asdf_bbids_add_count += 1
    for bb_id in bb_ids:
      if key not in self.bb_id_to_key[bb_id]:
        self.bb_id_to_key[bb_id].append(key)

  def Fire(self):
    logging.info('bbid add count ' + str(self.asdf_bbids_add_count))
    logging.info('bbid add count ' + str(len(self.bb_id_to_key)))
    assert not self.rows
    stringified_bb_ids = ','.join(str(x) for x in self.bb_id_to_key.iterkeys())
    bb_query = 'select id, builder.builder, status, output.properties, (select STRING_AGG(name, "|seperator|") from UNNEST(steps) where status != "SUCCESS") as failing_steps from `cr-buildbucket.chromium.completed_builds_BETA` where id in (%s) order by id desc' % stringified_bb_ids
    success, rows = bigquery_helper.ExecuteQuery(
      appengine_util.GetApplicationId(), bb_query)
    assert success
    self.rows = rows

def detect_false_rejects():
  logging.warning('start')

  # For each CQ run, we identify all buildbucket IDs, earliest equivalent
  # patchset, and issue number. To calculate result fidelity, we look at
  # repeated builds with the same issue number and earliest equivalent patchset.
  query = (
  """
    WITH committed_cq_attempts AS (
      select issue, patchset, earliest_equivalent_patchset, cq_name
      from `chrome-infra-events.aggregated.cq_attempts`
      where
        REGEXP_CONTAINS(cq_name, r"chromium/chromium/src") AND
        committed AND
        DATE(TIMESTAMP_MILLIS(cast(attempt_start_msec as int64))) >= "2019-02-22" and
        DATE(TIMESTAMP_MILLIS(cast(attempt_start_msec as int64))) < "2019-03-02"
    ),
    relevant_cq_attempts_matching_committed_cq_attempts as (
      select all_cq_attempts.contributing_bbucket_ids, all_cq_attempts.attempt_start_msec, all_cq_attempts.issue, all_cq_attempts.patchset, all_cq_attempts.earliest_equivalent_patchset, all_cq_attempts.fail_type
      from `chrome-infra-events.aggregated.cq_attempts` as all_cq_attempts inner join committed_cq_attempts
        on all_cq_attempts.earliest_equivalent_patchset = committed_cq_attempts.earliest_equivalent_patchset and
        all_cq_attempts.issue = committed_cq_attempts.issue and
        all_cq_attempts.cq_name = committed_cq_attempts.cq_name
      where
        NOT all_cq_attempts.custom_trybots AND
        (all_cq_attempts.fail_type IS NULL OR
        all_cq_attempts.fail_type NOT IN ("MANUAL_CANCEL",
                          "MISSING_LGTM",
                          "NOT_LGTM",
                          "FAILED_PATCH",
                          "INVALID_DELIMITER",
                          "FAILED_PRESUBMIT_BOT",
                          "FAILED_REMOTE_REF_PRESUBMIT",
                          "COMMIT_FALSE",
                          "OPEN_DEPENDENCY",
                          "NO_SIGNCLA"))
    ),
  failed_cq_attempts_matching_committed_cq_attempts as (
    select * from relevant_cq_attempts_matching_committed_cq_attempts
    where fail_type is not null
  )
  select * from failed_cq_attempts_matching_committed_cq_attempts;
  """
  )
  success, rows = bigquery_helper.ExecuteQuery(
      appengine_util.GetApplicationId(), query)
  logging.info('number of items....' + str(len(rows)))
  assert success

  queries_missing_bbids = 0
  all_bbqueries = []
  current_query = None
  for row in rows:  # API request - fetches results
    issue = row['issue']
    earliest_equivalent_patchset = row['earliest_equivalent_patchset']
    buildbucket_ids = row['contributing_bbucket_ids']
    attempt_start_msec = row['attempt_start_msec']
    fail_type = row['fail_type']
    patchset = row['patchset']
    if not buildbucket_ids:
      queries_missing_bbids += 1
      continue

    # Using key=(issue, attempt_start_msec) will make each CQ attempt be
    # considered separately.
    # key=(issue, attempt_start_msec)

    key=(issue, attempt_start_msec, patchset)

    if not current_query:
      current_query = BBQuery()
      all_bbqueries.append(current_query)

    if len(buildbucket_ids) < 5:
      logging.info('very few buildbucket ids {} {}'.format(str(key), str(buildbucket_ids)))
    current_query.AddBBIds(buildbucket_ids, key)
    if current_query.ShouldFire():
      current_query.Fire()
      current_query = None

  if current_query:
    current_query.Fire()

  # We hold all results in memory, as we only expect O(10k) entries.
  # The format of this dictionary is
  #  key = tuple(issue #, earliest_equivalent_patchset)
  #  value = list(BuildResult)
  all_cq_runs = defaultdict(lambda: [])

  logging.info('queries missing bb ids: ' + str(queries_missing_bbids))

  for bb_query in all_bbqueries:
    logging.info('number of rows ' + str(len(bb_query.rows)))
    for bb_result in bb_query.rows:
      builder_name = bb_result['builder']
      status = bb_result['status']
      bb_id = bb_result['id']
      properties_json_string = bb_result['properties']
      failure_reason = 'NO_FAILURE_REASON'
      if properties_json_string:
        properties_json = json.loads(properties_json_string)
        failure_reason = properties_json.get('failure_type', 'NO_FAILURE_REASON')
      failing_steps_str = bb_result['failing_steps']
      if failing_steps_str:
        failing_steps = failing_steps_str.split('|seperator|')
      else:
        failing_steps = []

      # Anything that isn't a PASS is considered a FAIL.
      # TODO: Considering passing through |result| to handle INVALID?
      result = 'PASS' if status == 'SUCCESS' else 'FAIL'

      for key in bb_query.bb_id_to_key[bb_id]:
        build_result = BuildResult(builder_name, bb_id, result, failure_reason, failing_steps)
        all_cq_runs[key].append(build_result)

  all_flaky_builds = defaultdict(lambda: [])

  false_rejects_caused_by_patch_or_compile_error = 0
  example_patch_compile_error = []
  false_rejects_caused_by_internal_errors = 0
  example_internal_error= []
  false_rejects_caused_by_everything_else = 0

  # Sort all build failures by failure_reason, then failing_steps.
  for key, results in all_cq_runs.iteritems():
    # If any build failed with 'PATCH_FAILURE' or 'COMPILE_FAILURE', and we know
    # that a subsequent retry succeeded, then this must be because ToT was broken.
    tot_broken = False
    for build_result in results:
      failure_reason = build_result.failure_reason
      if failure_reason == 'PATCH_FAILURE' or failure_reason == 'COMPILE_FAILURE':
        tot_broken = True
        break

    if tot_broken:
      false_rejects_caused_by_patch_or_compile_error += 1
      example_patch_compile_error.append(key)
      continue

    # If any build failed but didn't have failing steps, then this is likely
    # caused by internal errors.
    missing_failing_steps = False
    for build_result in results:
      if build_result.result == 'PASS':
        continue
      failing_steps = build_result.failing_steps
      if not failing_steps:
        missing_failing_steps = True
        break

    if missing_failing_steps:
      false_rejects_caused_by_internal_errors += 1
      example_internal_error.append(key)
      continue

    false_rejects_caused_by_everything_else += 1
    for build_result in results:
      if build_result.result == 'PASS':
        continue
      failure_reason = build_result.failure_reason

      failing_steps = build_result.failing_steps
      for failing_step in failing_steps:
        if failing_step == 'Uncaught Exception' or failing_step == 'Failure reason' or failing_step == 'infra status' or '(retry summary)' in failing_step or '(retry with patch summary)' in failing_step:
          continue
        sanitized_name = failing_step.split(' ')[0]
        build_name = build_result.build_name
        bb_id = build_result.bb_id

        # Ignore build_name [e.g. win7, linux, etc.]
        final_key = (failure_reason, sanitized_name)
        all_flaky_builds[final_key].append(bb_id)


  def print_5_examples(examples):
    for i in range(min(len(examples), 5)):
      logging.info('  https://chromium-cq-status.appspot.com/v2/patch-status/chromium-review.googlesource.com/{}/{}'.format(examples[i][0], examples[i][2]))

  logging.info('total false rejects: ' + str(len(all_cq_runs)))
  logging.info('false_rejects_caused_by_patch_or_compile_error ' + str(false_rejects_caused_by_patch_or_compile_error))
  print_5_examples(example_patch_compile_error)
  logging.info('false_rejects_caused_by_internal_errors ' + str(false_rejects_caused_by_internal_errors))
  print_5_examples(example_internal_error)
  logging.info('false_rejects_caused_by_everything_else ' + str(false_rejects_caused_by_everything_else))
