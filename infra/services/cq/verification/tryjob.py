# coding=utf8
# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Verifier which triggers and monitors completion of tryjobs."""

import collections
import logging

from infra_libs import ts_mon

from infra_internal.services.cq import alerts
from infra_internal.services.cq import buildbucket_util
from infra_internal.services.cq import errors
from infra_internal.services.cq import zulu
from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.verification import base
from infra_internal.services.cq.verification import tryjob_utils
from infra_internal.services.cq.verification.tryjob_utils import Job


KNOWN_JOB_FAILURE_TYPES = (
    'COMPILE_FAILURE', 'TEST_FAILURE', 'INVALID_TEST_RESULTS', 'PATCH_FAILURE')


# For keeping track of exceptions and alerting as necessary.
_error_manager = errors.ErrorManager('tryjob')


class TryjobVerifier(base.Verifier, tryjob_utils.TryjobMetricsMixin):

  builders_metric = ts_mon.BooleanMetric(
      'commit_queue/try_jobs/default_builders',
      'The default set of CQ builders based on cq.cfg.', [
          # Different set of builders may apply for different refs (branches)
          # in the future.
          ts_mon.StringField('ref'),
          # For pure LUCI buildbuckets, like luci.chromium.try,
          #  -> project='chromium', bucket='try'.
          # For legacy buildbucket names, typically used by buildbot masters,
          #  -> project='', bucket='master.tryserver.chromium.linux'.
          ts_mon.StringField('project'),
          ts_mon.StringField('bucket'),
          ts_mon.StringField('builder'),
          # True if builder depends on path_regexp or path_regexp_exclude.
          ts_mon.BooleanField('path_cond')])

  def __init__(self, attempt, config, buildbucket=None, status_app=None,
               caching_cria_proxy=None):
    # TODO(tandrii): once we get rid of legacy CQ status app, change the name
    # from "try job" to "tryjob".
    super(TryjobVerifier, self).__init__(
        'try job', attempt,
        # This verifier doesn't do any verifications in UNTRUSTED_PROCESSING
        # state, so it can proceed straight to PRIVILEGED_PROCESSING.
        # See also update() method.
        state=base.VerifierState.PRIVILEGED_PROCESSING)

    # Potentially shared with other instances.
    assert isinstance(config, cq_pb2.Verifiers.Tryjob)
    self._config = config
    self._buildbucket = buildbucket
    self._status_app = status_app
    self._caching_cria_proxy = caching_cria_proxy

    # State of the verification for specific attempt.
    self._why_not_text = None
    self._requirement = None
    self._search_future = None
    self._last_reported_jobs = None

    # Populate builders metric from config.
    for builder in self._config.builders:
      project, short_bucket, builder_name = builder.name.split('/')
      fields = {
        'project': project,
        'bucket': short_bucket,
        'builder': builder_name,
        'path_cond': bool(0 < (
            len(builder.location_regexp) + len(builder.location_regexp_exclude)
        )),
      }
      for cl in attempt.cls:
        # TODO(tandrii): also expose Gerrit host/project.
        fields['ref'] = cl.target_ref
        self.builders_metric.set(True, fields=fields)

  @classmethod
  def from_config(cls, config, rpc_clients, attempt):
    return cls(attempt, config, rpc_clients.buildbucket, rpc_clients.status_app,
               rpc_clients.cria)

  def why_postpone(self):
    return self._why_not_text

  def _choose_equivalent_factory(self):
    """Returns function for deciding which builder to choose."""
    def choose(equi_config, default, equivalent):
      if (equi_config.owner_whitelist_group
          and not self._is_owned_by(equi_config.owner_whitelist_group)):
        return default

      if _is_attempt_in_experiment(
          equi_config.percentage, self._attempt, equi_config.name):
        logging.debug('Choosing equivalent_to builder %s for %s', equivalent,
                      self._attempt)
        return equivalent
      return default
    return choose

  def _is_owned_by(self, group):
    for cl in self._attempt.cls:
      if not self._caching_cria_proxy.is_member(group, cl.owner):
        return False
    return True

  def _ensure_requirement(self):
    if self._requirement is not None:
      return
    try:
      self._requirement = tryjob_utils.compute_requirement(
        self._config, self._attempt,
        choose_equivalent_builder=self._choose_equivalent_factory(),
        is_owner_in_group=self._is_owned_by)
    except tryjob_utils.InvalidCQIncludeTrybotsDirective as error:
      self._status_app.send_verifier_event(
          self._attempt, self.name, 'verifier_error')
      self._attempt.set_failed_verification(self.name, 'invalid-delimiter')
      self._set_state(base.VerifierState.FAILED, error.get_human_message())
      self._requirement = tryjob_utils.Requirement()
      return
    except:
      errors.report_error_to_mon()
      raise

    logging.debug('for %s computed %s', self._attempt, self._requirement)
    if self._requirement.is_custom:
      self._attempt.set_has_custom_trybots(True)
      self._status_app.send_verifier_event(
          self._attempt, self.name, 'verifier_custom_trybots')
    if self._requirement.is_no_try:
      self._status_app.send_verifier_event(
          self._attempt, self.name, 'verifier_notry')

    if not self._requirement.get_directly_triggerable():
      self._status_app.send_verifier_event(
          self._attempt, self.name, 'verifier_skip')
      self._set_state(base.VerifierState.SUCCEEDED)
      return

    if self._requirement.is_custom:
      logging.debug(
          '%s is using %s', self._attempt,
          tryjob_utils.RequiredBuild.format_many(
              self._requirement.get_additional_builds(), 'custom bots'))

    if self._requirement.get_skipped_builds():
      logging.debug(
          '%s is skipping %s', self._attempt,
          tryjob_utils.RequiredBuild.format_many(
              self._requirement.get_skipped_builds(), 'bots'))

    # TODO(tandrii): nothing has been triggered yet, update text appropriately.
    self._why_not_text = 'just triggered'

    # Do not trigger try jobs yet - other quicker verifiers may still
    # fail (like ReviewerLgtmVerifier), and we shouldn't trigger try
    # jobs for already failed CLs.
    # TODO(tandrii): fix this, as this is not sufficient protection because
    # other verifiers may fail as well.
    self._status_app.send_verifier_event(
        self._attempt, self.name, 'verifier_start')

  def _log_job_update(self, jobs_by_builder):
    """Sends 'job_update' status if relevant jobs have changed.

    Maintains _last_reported_jobs.
    """
    filtered = {(bucket, builder): job
                for (bucket, builder), job in jobs_by_builder.iteritems()
                if self._requirement.search(bucket, builder)}
    if frozenset(filtered) == frozenset(self._last_reported_jobs or {}):
      for key, job in filtered.iteritems():
        rjob = self._last_reported_jobs[key]
        if (rjob.get_prev_build_ids_set() != job.get_prev_build_ids_set()
            or rjob.get_build_ids_set() != job.get_build_ids_set()):
          break
      else:
        # No reporting required, the same data.
        return
    # There is a difference.
    self._status_app.send_verifier_jobs_update(
        self._attempt, self.name, filtered)
    self._last_reported_jobs = filtered

  @staticmethod
  def _fail_details_from_failed_jobs(jobs_fatal):
    # Collect and report only the actual builds that fail, which may
    # be the children of builds listed in jobs_fatal.
    error_message_lines = [u'Try jobs failed on following builders:']
    failed_try_jobs = []
    for job_state in jobs_fatal.itervalues():
      for build in job_state.builds or []:
        if job_state == Job.TIMED_OUT:
          # Time out in CQ, Buildbot or Buildbucket is an infra failure.
          logging.debug(
              'Job %d timed out, marking as INFRA_FAILURE', build.get('url'))
          failure_type = 'INFRA_FAILURE'
        else:
          # Parse the type of failure self-reported by the recipe. Be
          # conservative and consider all unknown failure types as infra.
          failure_type = build.get('build_properties', {}).get('failure_type')
          if failure_type not in KNOWN_JOB_FAILURE_TYPES:
            logging.debug(
                '%s is not a known failure type for job %s, using '
                'INFRA_FAILURE instead', failure_type, build.get('url'))
            failure_type = 'INFRA_FAILURE'

        failed_try_jobs.append({
            'bucket': build['bucket'],
            'builder': build['builder'],
            'build_id': build['build_id'],
            'url': build.get('url', 'No build URL'),
            'failure_type': failure_type,
        })

        url = build.get(
            'url',
            ('<Buildbucket build #%d has no URL '
             '(maybe misspelled builder name?)>' % build['build_id']))
        error_message_lines.append(u'  %s/%s %s %s' % (
            build['bucket'], build['builder'], job_state.state.value, url))
        msg = build.get('summary_markdown')
        if msg:
          error_message_lines.extend('    ' + l for l in msg.splitlines())

    error_message = u'\n'.join(error_message_lines)
    fail_type = 'failed-jobs'
    return error_message, fail_type, failed_try_jobs

  def _fail(self, error_message, fail_type,
            failed_try_jobs, used_global_retry_quota):
    # This will only be called once, because after state changes to FAILED,
    # verifier no longer runs.
    self._set_state(base.VerifierState.FAILED, error_message)
    logging.debug('Tryjob verifier failed for %s', self._attempt)
    self._status_app.send_verifier_result(
        self._attempt, self.name, 'fail', used_global_retry_quota)
    self._attempt.set_failed_verification(
        self.name, fail_type, failed_try_jobs)

  def _succeed(self, used_global_retry_quota):
    # This will only be called once, because after state != SUCCEEDED,
    # verifier no longer runs.
    self._set_state(base.VerifierState.SUCCEEDED)
    self._status_app.send_verifier_result(
        self._attempt, self.name, 'pass', used_global_retry_quota)

  def _trigger_jobs(self, trigger_build_set, trigger_type='trigger'):
    logging.debug('tryjob verifier on %s is about to %s tryjobs %s',
                  self._attempt, trigger_type, trigger_build_set)
    error = self._buildbucket.trigger_try_jobs(
        self._attempt, trigger_build_set, experimental=False)
    if error:
      return error
    self._report_triggered(trigger_build_set, trigger_type, experimental=False)
    self._status_app.send_verifier_trigger(
        self._attempt, self.name, trigger_build_set)
    return None

  def update(self):
    """Verifies incrementally.

    Expects to be called repeatedly.
    """
    if not self.state.is_processing():
      return

    with _error_manager.capture_exceptions() as ctx:
      self._ensure_requirement()
    if ctx.error:
      # Likely transient failure due of some RPC.
      logging.warn('%s: will retry computing requirement later', self._attempt)
      return

    # Early abort before dealing with tryjobs until this attempt reaches trusted
    # state.
    if not self._attempt.has_reached_privileged_processing():
      logging.debug(
          '%s postponing tryjob verification: %s, not yet trusted',
          self._attempt, self._attempt.get_state())
      return

    current_time = zulu.now()
    if self._search_future is None:
      self._search_future = self._buildbucket.search_async(
        self._attempt, self._requirement)
    if not self._search_future.has_result():
      # This method will be called anyway again later and will eventually fetch
      # result of this future.
      return
    build_summaries_by_builder, error = self._search_future.get_result()
    self._search_future = None
    if error:
      logging.warning(
          'Failed to fetch try jobs for %s: %s', self._attempt, error)
      return

    job_states = tryjob_utils.summarize_all_builds(
        build_summaries_by_builder, self._requirement,
        self._attempt.attempt_start, current_time,
        self._config.retry_config)
    if job_states is None:
      return

    self._log_job_update(job_states)

    jobs_to_trigger = set()
    retries_to_trigger = set()

    # Jobs that caused the attempt to fail; (bucket, builder) to Job.
    jobs_fatal = {}
    # Jobs that are currently failing; (bucket, builder) to Job.
    jobs_failing = {}
    # Jobs CQ is waiting for; (bucket, builder) to Job.
    jobs_waiting = {}

    # Global retry quota (across all builders).
    used_global_retry_quota = 0

    for rb in self._requirement.get_directly_triggerable():
        key = (rb.bucket_name, rb.builder_name)
        job_state = job_states.get(key, Job())
        # TODO(akuegel): Maybe we should only add the quota if job state is not
        # succeeded.
        used_global_retry_quota += job_state.quota
        if job_state.state == Job.NOT_TRIGGERED:
          jobs_to_trigger.add(rb)
          jobs_waiting[key] = job_state

        elif job_state.state in (Job.TIMED_OUT, Job.FAILED):
          jobs_failing[key] = job_state
          # single_quota of <=0 implies disabling retries.
          if (self._config.retry_config.single_quota <= 0
              or job_state.quota > self._config.retry_config.single_quota
              or job_state.do_not_retry):
            jobs_fatal[key] = job_state
          else:  # Retry a failed job.
            self._status_app.send_verifier_retry(
                self._attempt, self.name, rb.bucket_name, rb.builder_name)
            retries_to_trigger.add(rb)
            jobs_waiting[key] = job_state

        elif job_state.state in [Job.PENDING, Job.RUNNING]:
          jobs_waiting[key] = job_state

        elif job_state.state != Job.SUCCEEDED:
          jobs_fatal[key] = job_state
          jobs_failing[key] = job_state
          alerts.SendAlert(
              'Inconsistent TryjobVerifier state.',
              '%s, job %s has state %s' % (self._attempt, rb, job_state))

    if jobs_fatal:
      logging.info(
          '%s: fatal job failures on builders: %s',
          self._attempt, sorted(jobs_fatal.keys()))
      error_message, fail_type, failed_try_jobs = \
          self._fail_details_from_failed_jobs(jobs_fatal)
      self._fail(
          error_message, fail_type, failed_try_jobs, used_global_retry_quota)
      return

    if used_global_retry_quota > self._config.retry_config.global_quota:
      if jobs_failing:
        logging.info(
            '%s: exhausted global quota %d>%d, jobs failing %s',
            self._attempt,
            used_global_retry_quota,
            self._config.retry_config.global_quota,
            sorted(jobs_failing.keys()))
        error_message, fail_type, failed_try_jobs = \
            self._fail_details_from_failed_jobs(jobs_failing)
      else:
        # TODO(tandrii): figure out if jobs_failing can be empty yet global
        # quota exhausted, and if so, add test coverage.
        error_message = (
            'Exhausted attempt retry quota across all builders '
            '(set as global_quota=%d in commit-queue.cfg of this project)' %
            self._config.retry_config.global_quota)
        fail_type = 'retry-quota-exceeded'
        failed_try_jobs = []
        logging.info('%s: %s', self._attempt, error_message)
      self._fail(
          error_message, fail_type, failed_try_jobs, used_global_retry_quota)
      return

    trigger_error = None
    if jobs_to_trigger:
      trigger_error = self._trigger_jobs(
          tryjob_utils.RequiredBuildSet(jobs_to_trigger),
          trigger_type='trigger')
    if retries_to_trigger and not trigger_error:
      trigger_error = self._trigger_jobs(
          tryjob_utils.RequiredBuildSet(retries_to_trigger),
          trigger_type='retry')

    if (trigger_error and
        isinstance(trigger_error, buildbucket_util.BuildbucketConfigError)):
      if trigger_error.bucket_name:
        reason = ('CQ has no permission to schedule in bucket %s' %
                  trigger_error.bucket_name)
      else:
        # Less clear problem with the bucket.
        reason = ('CQ cannot schedule tryjobs in one or more buckets, '
                  'likely due to a misconfiguration. As a user, try either:\n'
                  ' * If your CL description has CQ_INCLUDE_TRYBOT, verify '
                  'it references intended bucket & builder\n'
                  ' * contact your project infrastructure folks or contact a '
                  'trooper https://g.co/bugatrooper, referencing this CL and '
                  'message below\n'
                  '\n'
                  '%s') % trigger_error.message
      self._fail(reason, 'INFRA_FAILURE', [], used_global_retry_quota)
      return

    if not jobs_waiting:
      self._succeed(used_global_retry_quota)
      return

    logging.debug('TryjobVerifier: %s waiting for jobs: %s', self._attempt,
                  ', '.join(':'.join(b) for b in jobs_waiting))


# TODO(tandrii): combine experimental into normal verifier.
class ExperimentalTryjobVerifier(
    base.Verifier, tryjob_utils.TryjobMetricsMixin):
  def __init__(self, buildbucket, config, status_app, attempt):
    super(ExperimentalTryjobVerifier, self).__init__(
        'experimental_tryjob',
        attempt,
        # Never block submission on experimental verifier.
        state=base.VerifierState.SUCCEEDED)

    assert isinstance(config, cq_pb2.Verifiers.Tryjob)
    self._config = config
    self._status_app = status_app
    self._buildbucket = buildbucket
    self._status_app = status_app
    self._requirement = None
    self._search_future = None

  @classmethod
  def from_config(cls, config, rpc_clients, attempt):
    return cls(rpc_clients.buildbucket, config, rpc_clients.status_app, attempt)

  def _should_trigger(self, builder_config):
    return _is_attempt_in_experiment(
        builder_config.experiment_percentage,
        self._attempt,
        builder_config.name)

  def _ensure_requirement(self):
    if self._requirement is not None:
      return self._requirement
    # Note that self.config contains only experimental builders from actual
    # try_job configuration of cq.cfg. This filtering is done prior to
    # initialization of this experimental verifier.
    with _error_manager.capture_exceptions() as ctx:
      self._requirement = tryjob_utils.compute_requirement(
          self._config,
          self._attempt,
          should_experiment=self._should_trigger)
    if ctx.error:
      # ExperimentalTryjobVerifier never blocks anything.
      # Although in this case, TryJob verifier will likely fail and block CL
      # anyway.
      logging.error('%s: bad config: %s, ignoring experimental builders',
                    self._attempt, ctx.error)
      self._requirement = tryjob_utils.Requirement()
    return self._requirement

  def update(self):
    # Early abort before dealing with tryjobs until this attempt reaches trusted
    # state.
    if not self._attempt.has_reached_privileged_processing():
      logging.debug(
          '%s postponing experimental tryjob verification: %s, not yet trusted',
          self._attempt, self._attempt.get_state())
      return

    # This verifier has already succeeded, but it is still executing every
    # iteration.
    if not self._ensure_requirement().get_bucket_names():
      # Nothing to do.
      return

    current_time = zulu.now()
    if not self._search_future:
      self._search_future = self._buildbucket.search_async(
          self._attempt, self._requirement)

    if not self._search_future.has_result():
      # This method will be called anyway again later and will eventually fetch
      # result of this future.
      return

    build_summaries_by_builder, error = self._search_future.get_result()
    self._search_future = None
    if error:
      logging.warning(
          'Failed to fetch experimental try jobs for %s: %s',
          self._attempt, error)
      return

    job_states = tryjob_utils.summarize_all_builds(
        build_summaries_by_builder,
        self._requirement,
        self._attempt.attempt_start,
        current_time,
        self._config.retry_config)

    to_trigger = set()
    for rb in self._requirement.get_directly_triggerable():
      job = job_states.get((rb.bucket_name, rb.builder_name))
      # TODO(tAndrii): consider checking for successful builds only, so that
      # non-experimental set up is properly emulated for better capacity
      # estimation. The best way would be to teach TryjobVerifier to ignore
      # experimental tryjob results and getting rid of this class entirely.
      if job is None or job.state == tryjob_utils.Job.NOT_TRIGGERED:
        to_trigger.add(rb)

    if to_trigger:
      to_trigger_set = tryjob_utils.RequiredBuildSet(to_trigger)
      logging.debug(
          'Experimental verifier for %s uses buildbucket to trigger %s',
          self._attempt, to_trigger_set)
      error = self._buildbucket.trigger_try_jobs(
          self._attempt, to_trigger_set, experimental=True)
      if error:
        return
      self._report_triggered(to_trigger_set, trigger_type='trigger',
                             experimental=True)
      self._status_app.send_verifier_trigger(
          self._attempt, self.name, to_trigger_set)


def _is_attempt_in_experiment(percentage, attempt, experiment_name):
  patchset_agnostic = []
  for cl in attempt.cls:
    # Take only CL hostnames and numbers s.t. experiments persist even if new
    # patchsets are uploaded.
    patchset_agnostic.append('%s/%d' % (cl.hostname, cl.number))
  patchset_agnostic.sort()
  percentage = max(0, min(100, percentage))
  return base.is_in_experiment(percentage, experiment_name, *patchset_agnostic)
