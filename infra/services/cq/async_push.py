# Copyright (c) 2012 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""CQ out of band event sending to BigQuery and CQ status app."""

import collections
import enum
import functools
import itertools
import json
import logging
import os
import Queue
import threading
import time
import urllib

from infra_libs import bqh
from infra_libs import event_mon
from infra_libs import httplib2_utils
from infra_libs import ts_mon

from infra_internal.services.cq import errors
from infra_internal.services.cq import zulu
from infra_internal.services.cq.utils import decorators
from infra_internal.services.cq.verification import tryjob_utils


# Patch events that don't require additional parameters.
PATCH_EVENTS_SIMPLE = set((
    'patch_committed',
    'patch_committing',
    'patch_ready_to_commit',
    'patch_start',
    'patch_stop',
    'patch_throttled',
    'patch_tree_closed',
))

# Verifier events that don't require additional parameters.
VERIFIER_EVENTS_SIMPLE = set((
    'verifier_custom_trybots',
    'verifier_error',
    'verifier_notry',
    'verifier_skip',
    'verifier_start',
))

# Map CQ try job names to BigQuery values (formerly event_mon proto enum names).
VERIFIERS = {
    'experimental try job': 'TRIGGER_EXPERIMENT_TRY_JOB',
    'gerrit_cq_ability': 'GERRIT_CQ_ABILITY',
    'tree status': 'TREE_STATUS',
    'try job': 'TRY_JOB',
}

# Map build failure types to BigQuery values (formerly event_mon proto enum
# names).
JOB_FAIL_MAP = {
    'INFRA_FAILURE': 'FAIL_TYPE_INFRA',
    'COMPILE_FAILURE': 'FAIL_TYPE_COMPILE',
    'TEST_FAILURE': 'FAIL_TYPE_TEST',
    'INVALID_TEST_RESULTS': 'FAIL_TYPE_INVALID',
    'PATCH_FAILURE': 'FAIL_TYPE_PATCH'
}

# Data to be inserted in a BigQuery table for a single row/event. Each tuple
# should contain data # of the correct type for each schema field on the
# current table and in the same order as the schema fields.
_CQ_EVENT_FIELDS = tuple([
    'timestamp_millis',
    'action',
    'attempt_start_usec',
    'cq_name',  # != legacy `cq_name`, but Gerrit's <short hostname>/<project>.
    'issue',
    'patchset',
    'dry_run',
    'failure_reason',
    'contributing_buildbucket_ids',
    'earliest_equivalent_patchset',
    'attempt_key',
])
class _CQEvent(collections.namedtuple('CQEvent', _CQ_EVENT_FIELDS)):
  def asdict(self):
    return dict(itertools.izip(_CQ_EVENT_FIELDS, self))


class CQAction(enum.Enum):
  """'action' field for raw events sent to BigQuery."""
  UNKNOWN = 'UNKNOWN_ACTION'
  PATCH_START = 'PATCH_START'
  PATCH_COMMITTED = 'PATCH_COMMITTED'
  PATCH_COMMITTING = 'PATCH_COMMITTING'
  PATCH_READY_TO_COMMIT = 'PATCH_READY_TO_COMMIT'
  PATCH_STOP = 'PATCH_STOP'
  PATCH_THROTTLED = 'PATCH_THROTTLED'
  PATCH_TREE_CLOSED = 'PATCH_TREE_CLOSED'
  PATCH_FAILED = 'PATCH_FAILED'
  VERIFIER_TRIGGER = 'VERIFIER_TRIGGER'
  VERIFIER_PASS = 'VERIFIER_PASS'
  VERIFIER_NOTRY = 'VERIFIER_NOTRY'
  VERIFIER_CUSTOM_TRYBOTS = 'VERIFIER_CUSTOM_TRYBOTS'
  VERIFIER_SKIP = 'VERIFIER_SKIP'
  VERIFIER_ERROR = 'VERIFIER_ERROR'
  VERIFIER_START = 'VERIFIER_START'
  VERIFIER_JOBS_UPDATE = 'VERIFIER_JOBS_UPDATE'
  VERIFIER_RETRY = 'VERIFIER_RETRY'
  VERIFIER_FAIL = 'VERIFIER_FAIL'

  @staticmethod
  def from_status(status):
    _STATUS_ACTION = {
      'patch_start': CQAction.PATCH_START,
      'patch_committed': CQAction.PATCH_COMMITTED,
      'patch_committing': CQAction.PATCH_COMMITTING,
      'patch_ready_to_commit': CQAction.PATCH_READY_TO_COMMIT,
      'patch_stop': CQAction.PATCH_STOP,
      'patch_throttled': CQAction.PATCH_THROTTLED,
      'patch_tree_closed': CQAction.PATCH_TREE_CLOSED,
      'patch_failed': CQAction.PATCH_FAILED,
      'verifier_trigger': CQAction.VERIFIER_TRIGGER,
      'verifier_pass': CQAction.VERIFIER_PASS,
      'verifier_notry': CQAction.VERIFIER_NOTRY,
      'verifier_custom_trybots': CQAction.VERIFIER_CUSTOM_TRYBOTS,
      'verifier_skip': CQAction.VERIFIER_SKIP,
      'verifier_error': CQAction.VERIFIER_ERROR,
      'verifier_start': CQAction.VERIFIER_START,
      'verifier_jobs_update': CQAction.VERIFIER_JOBS_UPDATE,
      'verifier_retry': CQAction.VERIFIER_RETRY,
      'verifier_fail': CQAction.VERIFIER_FAIL,
    }

    action = _STATUS_ACTION.get(status.lower().replace('-', '_'),
                                CQAction.UNKNOWN)
    if action == CQAction.UNKNOWN:
      logging.warning('bigquery: unknown action with status %s', status)
    return action


class _LegacyCQStatusPacket(object):
  def __init__(self, fields, tags=None, tag_fields=False):
    """
    Args
      fields (dict): key-value pairs to send.

    Keyword Args:
      tags (list of strings): list of string like '<key>=<value>', to index.
        A given value of <key> can appear multiple time in the list.
      tag_fields (list of str or bool): list of field names to index, or 'True'
        to index all of them.
    """
    assert isinstance(tag_fields, (bool, list))
    self._tags = set(tags or [])
    self._fields = fields
    if tag_fields:
      for field in fields:
        if tag_fields is True or field in tag_fields:
          self._tags.add('%s=%s' % (field, fields[field]))

  def update(self, packet):
    self._tags.update(packet._tags)
    self._fields.update(packet._fields)

  def to_dict(self):
    return {
        'tags': sorted(self._sanitize_tags(self._tags)),
        'fields': self._sanitize_fields(self._fields),
    }

  @property
  def fields(self):
    # Don't allow modifying our list.
    return self._fields.copy()

  @staticmethod
  def _sanitize_tags(tags):
    """Tags must be strings."""
    return [str(tag) for tag in tags]

  def _sanitize_fields(self, fields):
    """Fields must be json-serializable."""
    # TODO(tandrii): get rid of this by setting only valid field data into the
    # packet dict.
    if isinstance(fields, (basestring, float, int, long, bool, type(None))):
      return fields
    if isinstance(fields, dict):
      return {k: self._sanitize_fields(v) for k, v in fields.iteritems()}
    if isinstance(fields, list):
      return [self._sanitize_fields(v) for v in fields]
    # Otherwise try to force the type into a string.
    return str(fields)

  # See _sanitize_build.
  _legacy_build_fields = frozenset([
    'builder',
    'created_ts',
    'master',
    'result',  # Legacy Rietveld-type integer result field.
  ])
  _legacy_jobstate_to_rietveld = {
    # These values are buildbot constants used for Build and BuildStep.
    # This line was copied from master/buildbot/status/builder.py.
    #   (SUCCESS, WARNINGS, FAILURE, SKIPPED, EXCEPTION,
    #    RETRY, TRY_PENDING) = range(7)
    #   RUNNING = -1
    tryjob_utils.Job.SUCCEEDED: 0,
    tryjob_utils.Job.FAILED: 2,
    tryjob_utils.Job.RUNNING: -1,
    tryjob_utils.Job.PENDING: 6,
    tryjob_utils.Job.TIMED_OUT: 3,
  }

  @classmethod
  def sanitize_build(cls, build):
    """Prepares build for legacy CQ status app.

    * replace build's Job with a string status, to avoid recursion.
    * because resulting dicts are actually consumed by 3rd party,
      emit legacy fields that 3rd party expects.

    Args:
      build: (dict) constructed in buildbucket_util based on fetched build,
        and amended by tryjob_utils.summarize_all_builds.

    Returns:
      A sanitized copy suitable for legacy stuff consumption.
    """
    new_build = {}
    for k, v in build.iteritems():
      assert k != 'master'
      if k == 'state':
        new_build['result'] = cls._legacy_jobstate_to_rietveld[v]
      elif k == 'job_state':
        new_build['job_state'] = v.state.value
      elif k == 'bucket':
        # Don't copy 'bucket' into resulting json. This is for legacy code,
        # that expects only 'master'.
        new_build.setdefault('master', v)
      elif k == 'build_id':
        # Don't send build_id to status app, it's not needed/used there.
        continue
      else:
        new_build[k] = v
    # Ensure required legacy fields are present.
    fields_missing = cls._legacy_build_fields.difference(set(new_build))
    assert not fields_missing, 'Missing fields [%s] in build %s' % (
        ' '.join(sorted(fields_missing)), build.get('build_id') or build)
    return new_build


def make_event_cq_name(gerrit_host, gerrit_project):
  """Make cq_name for events sent by CQ.

  This uniquely identifies a project on Google hosted Gerrit instances
  *.googlesource.com.

  Note: previously, cq.cfg's value of now deprecated `cq_name` field was used
    here.
  """
  parts = gerrit_host.split('.', 1)
  assert len(parts) == 2
  # example.com is used in tests.
  assert parts[1] in ('googlesource.com', 'example.com'), parts[1]
  assert parts[0].endswith('-review'), parts[0]
  return '%s/%s' % (parts[0][:-len('-review')], gerrit_project)


class AsyncPush(object):
  """Thread-safe asynchroneous pusher of events.

  Currently, sends events to:
    * legacy CQ Status app
    * BigQuery raw events table.
  """

  bigquery_upload_durations = ts_mon.CumulativeDistributionMetric(
      'commit_queue/bigquery/upload/durations',
      'Time taken to upload an event to bigquery.',
      [ts_mon.StringField('status')],
      bucketer=ts_mon.GeometricBucketer(10**0.04),
      units=ts_mon.MetricsDataUnits.SECONDS)

  # Provides ability to mock in tests which control direct instantiation of
  # AsyncPush.
  _NOW = time.time

  def __init__(
      self, url=None, password=None, bigquery_client=None, now=None):
    """Initialize async event pusher object.

    Arguments:
      url (str): url of CQ status app.
      password (str): password for authenticatin to CQ status app.
      bigquery_client: if given, events will be sent to BigQuery using this
        client.
    """
    self.error_manager = errors.ErrorManager('AsyncPush')
    self._now = now or self._NOW

    self._url = url
    self._password = password
    self._http = httplib2_utils.InstrumentedHttp('CQ-Status')
    self._async_cq_status_sender = _AsyncBatchProcessor(
        name='cq-status',
        max_batch_size=10,
        process_batch=self._send_batch_to_cq_status)

    self._bigquery_client = bigquery_client

    self._async_bq_sender = _AsyncBatchProcessor(
        name='bq',
        max_batch_size=10,
        process_batch=self._send_batch_to_bigquery)

  def _cq_events(self, attempt, event_name, failure_reason=None,
                 contributing_buildbucket_ids=None):
    action = CQAction.from_status(event_name)
    return [
        _CQEvent(
            timestamp_millis=int(self._now() * 1000),
            action=action.value,
            attempt_start_usec=zulu.timestamp_usec(cl.triggered_at),
            cq_name=make_event_cq_name(cl.hostname, cl.project),
            issue=str(cl.number),
            patchset=str(cl.patchset),
            dry_run=cl.dry_run,
            failure_reason=failure_reason,
            contributing_buildbucket_ids=contributing_buildbucket_ids or [],
            earliest_equivalent_patchset=min(cl.get_try_job_valid_patchsets()),
            attempt_key=attempt.monitoring_attempt_key,
        )
        for cl in attempt.cls
    ]

  @property
  def url(self):
    return self._url

  @staticmethod
  def is_deprecated_for_bigquery(action):
    """Events which were sent to event_mon, but not BigQuery."""
    _DEPRECATED = set([
      CQAction.PATCH_READY_TO_COMMIT.value,
      CQAction.VERIFIER_SKIP.value,
      CQAction.VERIFIER_ERROR.value,
      CQAction.VERIFIER_START.value,
      CQAction.VERIFIER_RETRY.value,
      CQAction.VERIFIER_FAIL.value,
    ])
    return action in _DEPRECATED

  def is_blacklisted_for_bigquery(self, action):
    return (self.is_deprecated_for_bigquery(action) or
            action == CQAction.UNKNOWN.value)

  def close(self):
    self._async_cq_status_sender.close()
    self._async_bq_sender.close()

  def send_patch_event(self, attempt, name, message=None):
    """Send a simple patch event."""
    assert name in PATCH_EVENTS_SIMPLE, (
        'send_patch_event: unexpected event: %s' % name)
    self._dispatch_legacy_cl_event(
        attempt, name, _LegacyCQStatusPacket({}), message)
    return self._dispatch_cl_events(self._cq_events(attempt, name))

  def send_patch_failed_event(self, attempt, message=None):
    fail_type = attempt.failed_reason.get('fail_type')
    verifier = attempt.failed_reason.get('verifier')
    failed_try_jobs = attempt.failed_reason.get('failed_try_jobs') or []
    legacy_failed_tryjobs = []
    for job in failed_try_jobs:
      job = job.copy()
      job['master'] = job.pop('bucket')
      legacy_failed_tryjobs.append(job)
    extra_packet = _LegacyCQStatusPacket({
        'reason': {
            'fail_type': fail_type,
            'verifier': verifier,
            'failed_try_jobs': legacy_failed_tryjobs,
        }
    })
    self._dispatch_legacy_cl_event(
        attempt, 'patch_failed', extra_packet, message)

    failure_reason = {
        'verifier': VERIFIERS.get(verifier, 'UNKNOWN_VERIFIER'),
        'fail_type': (fail_type.upper().replace('-', '_') if fail_type else
                      'UNKNOWN_FAIL_TYPE'),
        'failed_try_jobs' : [{
            # TODO(tandrii): change to bucket in new BQ schema crbug.com/804289.
            'master': job.get('bucket'),
            'builder': job.get('builder'),
            'build_id': int(job.get('build_id')),
            'fail_type': JOB_FAIL_MAP.get(job.get('failure_type')),
        } for job in failed_try_jobs],
    }
    return self._dispatch_cl_events(
        self._cq_events(attempt, 'patch_failed', failure_reason=failure_reason))

  def send_verifier_event(self, attempt, verifier, name, message=None):
    assert name in VERIFIER_EVENTS_SIMPLE, (
        'send_verifier_event: unexpected event: %s' % name)
    packet = _LegacyCQStatusPacket(
        {'verifier': verifier}, tag_fields=['verifier'])
    self._dispatch_legacy_cl_event(attempt, name, packet, message)

    return self._dispatch_cl_events(self._cq_events(attempt, name))

  def send_verifier_trigger(self, attempt, verifier, required_build_set):
    # This is legacy CQ status app, which was broken by move to trybot_config.
    trybots = {}
    for rb in required_build_set.get_directly_triggerable():
      trybots.setdefault(rb.bucket_name, {})[rb.builder_name] = ['defaulttests']
    packet = _LegacyCQStatusPacket(
        {'verifier': verifier, 'trybots': trybots},
        tag_fields=['verifier'])
    self._dispatch_legacy_cl_event(attempt, 'verifier_trigger', packet)

    return self._dispatch_cl_events(
        self._cq_events(attempt, 'verifier_trigger'))

  def send_verifier_retry(self, attempt, verifier, bucket, builder):
    packet = _LegacyCQStatusPacket({
        'verifier': verifier,
        'master': bucket,
        'builder': builder}, tag_fields=['verifier'])
    self._dispatch_legacy_cl_event(attempt, 'verifier_retry', packet)

  def send_verifier_jobs_update(self, attempt, verifier, jobs_by_builder):
    legacy_jobs = collections.defaultdict(list)
    contributing_bbucket_ids = []
    for job in jobs_by_builder.itervalues():
      contributing_bbucket_ids.extend(job.get_prev_build_ids_set())
      contributing_bbucket_ids.extend(job.get_build_ids_set())
      # TODO(sergiyb): Do not add child builds that were already added via
      # parent build. This causes duplicate entries.
      legacy_jobs[job.state.value].extend(job.builds)

    self._dispatch_legacy_cl_event(
        attempt,
        'verifier_jobs_update',
        _LegacyCQStatusPacket({
          'verifier': verifier,
          'jobs': {
            state: map(
              # NOTE: 'builder' part of key is to disambiguite bad tests
              # which re-use the same build id.
              # TODO(tandrii): get rid of such tests.
              _LegacyCQStatusPacket.sanitize_build,
              sorted(bs, key=lambda b: (b.get('build_id'), b.get('builder'))))
            for state, bs in legacy_jobs.iteritems()
          }
        }, tag_fields=['verifier']))

    return self._dispatch_cl_events(self._cq_events(
      attempt, 'verifier_jobs_update',
      contributing_buildbucket_ids=sorted(set(contributing_bbucket_ids))))

  def send_verifier_result(self, attempt, verifier, result, global_retry_quota):
    extra_packet = _LegacyCQStatusPacket({
        'verifier': verifier,
        'global_retry_quota': global_retry_quota}, tag_fields=['verifier'])
    action = 'verifier_%s' % result
    self._dispatch_legacy_cl_event(attempt, action, extra_packet)

    return self._dispatch_cl_events(self._cq_events(attempt, action))

  def send_cq_start(self, config):
    return self._dispatch_cq_process_event('cq_start', config)

  def send_cq_stop(self, config):
    return self._dispatch_cq_process_event('cq_stop', config)

  def _dispatch_cq_process_event(self, status, config):
    assert status
    status_packet = _LegacyCQStatusPacket({
      # Now that CQ is about to support multiple Gerrit projects,
      # usign Gerrit host/project here doesn't make sense.
      # So, use instead LUCI config project name.
      # This is a breaking change, but this data only goes to deprecated
      # CQ status app and affects only raw event view, not individual CL status
      # still used by people.
      'project': config.project,
      'action': status,
      'timestamp': self._now(),
      'config_revision': config.revision,
    }, tag_fields=['project', 'action'])
    self._enqueue_legacy_event(status_packet)

  def _dispatch_legacy_cl_event(
      self, attempt, action, extra_packet, message=None):
    for cl in attempt.cls:
      fields = {
          'action': action,
          'owner': cl.owner,
          'attempt_start_ts': zulu.timestamp_usec(cl.triggered_at),
          'project': make_event_cq_name(cl.hostname, cl.project),
          'issue': cl.number,
          'patchset': cl.patchset,
          'dry_run': cl.dry_run,
          'timestamp': self._now(),
          'codereview_hostname': cl.hostname,
      }
      if message is not None:
        fields['message'] = message
      status_packet = _LegacyCQStatusPacket(
        fields=fields,
        tag_fields=['action', 'owner', 'project', 'issue', 'patchset',
                    'codereview_hostname'],
      )
      status_packet.update(extra_packet)
      self._enqueue_legacy_event(status_packet)

  @decorators.exponential_retry(delay=0.1, tries=5)
  @errors.track_exceptions
  def _send_batch_to_bigquery(self, rows):
    # Called by _async_bq_sender thread.
    with ts_mon.ScopedMeasureTime(self.bigquery_upload_durations):
      if self._bigquery_client and rows:
        bqh.send_rows(self._bigquery_client, 'raw_events', 'cq',
                      [tuple(row) for row in rows])

  @errors.capture_exceptions
  def _enqueue_bigquery_event(self, event):
    self._async_bq_sender.enqueue(event)

  def _dispatch_cl_events(self, events):
    if not self._bigquery_client:
      return
    for event in events:
      if not self.is_blacklisted_for_bigquery(event.action):
        self._enqueue_bigquery_event(event)

  def _enqueue_legacy_event(self, packet):
    self._async_cq_status_sender.enqueue(packet)

  @decorators.exponential_retry()
  def _send_batch_to_cq_status(self, batch_items):
    if not self._url or not self._password:
      # CQ status app not configured; ignore batch.
      return
    post_url = self._url.rstrip('/') + '/post'
    data = [('p', json.dumps(packet.to_dict())) for packet in batch_items]
    data.append(('password', self._password))
    self._http.request(post_url, 'POST', body=urllib.urlencode(data))


class _AsyncBatchProcessor(object):
  """Thread-safe async processor of events in batches."""

  _TERMINATE = object()
  _backlog_length = ts_mon.GaugeMetric(
      'commit_queue/async_push/backlog',
      'Number of messages pending async push',
      [ts_mon.StringField('queue')])

  def __init__(self, name, max_batch_size, process_batch):
    # self.error_manager is used by errors.capture_exceptions decorator.
    self.error_manager = errors.ErrorManager(name)
    self._name = name
    self._queue = Queue.Queue()
    self._max_batch_size = max_batch_size
    self._process_batch = process_batch
    self._thread = threading.Thread(name='async-%s' % name, target=self._work)
    self._thread.daemon = True
    self._thread.start()

  def enqueue(self, item):
    self._queue.put(item)
    self._backlog_length.set(self._queue.qsize(), fields={'queue': self._name})

  def close(self):
    # Tell worker thread to terminate as soon as queue is processed.
    self._queue.put(self._TERMINATE)
    self._thread.join()

  def _work(self):
    stop = False
    while not stop:
      batch, stop = self._next_batch()
      if batch:
        if self._queue.qsize() > 0:
          logging.debug(
              'async worker %s got batch of %d, and %d still in queue',
              self._name, len(batch), self._queue.qsize())
        self._safe_process_batch(batch)
        # Call task_done() for clean termination in tests.
        for _ in batch:
          self._queue.task_done()
    logging.info('async worker %s terminated', self._name)

  def _next_batch(self):
    """Returns next batch and whether thread has to stop."""
    fetched = [self._queue.get()]
    try:
      while len(fetched) < self._max_batch_size:
        fetched.append(self._queue.get_nowait())
    except Queue.Empty:
      pass
    self._backlog_length.set(self._queue.qsize(), fields={'queue': self._name})
    batch = []
    stop = False
    for item in fetched:
      # Skip all _TERMINATE items, but take notice of them.
      if item is self._TERMINATE:
        # For tests only: call task_done() so test can wait
        # for event to processed w/o having to stop the worker.
        self._queue.task_done()
        stop = True
      else:
        batch.append(item)
    return batch, stop

  @errors.capture_exceptions
  def _safe_process_batch(self, batch):
    return self._process_batch(batch)
