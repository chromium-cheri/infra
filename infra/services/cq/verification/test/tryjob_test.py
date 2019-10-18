#!/usr/bin/env python
# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
#
"""Tests for verification/tryjob.py."""

import datetime
import json
import logging
import os
import textwrap
import unittest

import mock

from infra_internal.services.cq import buildbucket_util
from infra_internal.services.cq import tryjob_cancelator
from infra_internal.services.cq import cria_cache
from infra_internal.services.cq import gerrit_util
from infra_internal.services.cq import zulu
from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.pending_manager import gerrit
from infra_internal.services.cq.test import gerrit_fakes
from infra_internal.services.cq.test import mocks
from infra_internal.services.cq.test import test_utils
from infra_internal.services.cq.verification import base
from infra_internal.services.cq.verification import fake
from infra_internal.services.cq.verification import tryjob
from infra_internal.services.cq.verification import tryjob_utils
from infra_internal.services.cq.verification.tryjob_utils import Job


class _CommonTryJobVerifierTestCase(mocks.TestCase):
  def setUp(self):
    super(_CommonTryJobVerifierTestCase, self).setUp()
    mock.patch(
        'infra_internal.services.cq.verification.tryjob.TryjobVerifier' +
        '.builders_metric',
        autospec=True).start()
    self.buildbucket = mock.create_autospec(
        buildbucket_util.Buildbucket, spec_set=True)
    self.config = test_utils.make_try_job_config('''
        retry_config {
          single_quota: 1
          global_quota: 2
          failure_weight: 1
          transient_failure_weight: 1
          timeout_weight: 2
        }
        builders {
          name: "p/try/bot11"
        }
        builders {
          name: "p/try/bot12"
        }
        builders {
          name: "p2/b2/bot21"
        }
        builders {
          name: "p2/b2/child1"
          triggered_by: "p2/b2/bot21"
        }
        builders {
          name: "p2/b2/child2"
          triggered_by: "p2/b2/bot21"
        }
        builders {
          name: "p2/b2/grandchild1"
          triggered_by: "p2/b2/child2"
        }
    ''')
    self.verifier = tryjob.TryjobVerifier(
        self.attempt, self.config, self.buildbucket, self.status_app)
    self.status_app_events = []

  def tearDown(self):
    super(_CommonTryJobVerifierTestCase, self).tearDown()
    mock.patch.stopall()

  def assertActionsPosted(self, actions, message=None):
    packets = self.status_app.pop_packets()
    self.status_app_events.extend(packets)
    self.assertEqual([p.fields['action'] for p in packets], actions, message)

  def assertTriggeredJobs(self, jobs_to_trigger):
    if not jobs_to_trigger:
      self.assertFalse(self.buildbucket.trigger_try_jobs.called)
      return
    req_build_set = tryjob_utils.RequiredBuildSet.from_builds_map(
        jobs_to_trigger)
    self.buildbucket.trigger_try_jobs.assert_called_once_with(
        self.attempt, req_build_set, experimental=False)


class TestTryJobVerifier(_CommonTryJobVerifierTestCase):
  def test_init_metrics_sent(self):
    tryjob.TryjobVerifier.builders_metric.reset_mock()
    config = test_utils.make_try_job_config('''
        builders { name: "this-project/try/b2" }
        builders {
          name: "other/try.something/b3"
          location_regexp_exclude: ".+/[+]/.+\\.cpp"
        }
    ''')
    tryjob.TryjobVerifier(
        self.attempt, config, self.buildbucket, self.status_app)
    tryjob.TryjobVerifier.builders_metric.set.assert_has_calls([
      mock.call(True, fields={'builder': 'b2',
                              'ref': 'refs/heads/master',
                              'project': 'this-project',
                              'bucket': 'try',
                              'path_cond': False}),
      mock.call(True, fields={'builder': 'b3',
                              'ref': 'refs/heads/master',
                              'project': 'other',
                              'bucket': 'try.something',
                              'path_cond': True}),
    ])

  def test_verify_default(self):
    self.verifier._ensure_requirement()
    self.assertActionsPosted(['verifier_start'])
    required_build_set = tryjob_utils.RequiredBuildSet.from_verifier_config(
        self.verifier._config)
    # Compare required_build_set only:
    self.assertEqual(required_build_set, self.verifier._requirement)

  def test_verify_custom_bots(self, pre_bots='CL\n\nCQ_INCLUDE_TRYBOTS='):
    self.attempt = gerrit_fakes.singular_attempt(
        description=pre_bots + 'luci.p2.b2:bot4;luci.p1.try:bot7')
    self.verifier = tryjob.TryjobVerifier(
        self.attempt, self.config, self.buildbucket, self.status_app)
    self.verifier._ensure_requirement()
    self.assertActionsPosted(['verifier_custom_trybots', 'verifier_start'])
    req = self.verifier._requirement
    self.assertTrue(req.is_custom)
    self.assertEqual(req.get_additional_builds(), frozenset(
         tryjob_utils.get_cq_include_trybots(self.attempt.description)))

  def test_verify_custom_bots_gerrit_style(self):
    self.test_verify_custom_bots('CL\n\nCQ-Include-Trybots: ')

  def test_verify_custom_bots_gerrit_style_with_mixed_footers(self):
    self.test_verify_custom_bots('CL\n\nBad\\ f: ooter\nCQ-Include-Trybots: ')

  def _run_init_and_get_requirement(
      self, actions=None, number=898, cria_fake=None, **attempt_kwargs):
    actions = ['verifier_start'] if actions is None else actions
    self.attempt = gerrit_fakes.singular_attempt(
        number=number, **attempt_kwargs)
    self.verifier = tryjob.TryjobVerifier(
        self.attempt, self.config, self.buildbucket, self.status_app, cria_fake)
    self.verifier._ensure_requirement()
    self.assertActionsPosted(actions)
    return self.verifier._requirement

  def test_verify_location_regexp(self):
    self.config = test_utils.make_try_job_config('''
        builders { name: "p/try/0" }
        builders { name: "p/try/S" location_regexp: "/will/never/match" }
        builders { name: "p/try/1" location_regexp: ".*\\.txt" }
        builders { name: "p/try/E" location_regexp: ".*\\.txt"
                   location_regexp_exclude: ".+/[+]/matching\\.txt" }
        builders { name: "p/try/2" location_regexp: ".*\\.txt"
                   location_regexp_exclude: ".+/[+]/not-match\\.txt" }
        builders { name: "p/try/3"
                   location_regexp_exclude: ".+/[+]/some\\.txt" }
    ''')
    req = self._run_init_and_get_requirement(filenames=('matching.txt',))
    self.assertEqual(sorted(req), [
        tryjob_utils.RequiredBuild('luci.p.try', b)
        for b in ('0', '1', '2', '3')])

  def test_verify_location_regexp_complex(self):
    self.config = test_utils.make_try_job_config('''
        builders {
          name:                    "p/try/use"
          location_regexp:         ".+/[+]/.+\.txt"
          location_regexp_exclude: ".+/[+]/.+\.cpp"
          location_regexp:         ".+/[+]/dir/.+"
          location_regexp_exclude: ".+/[+]/dir/some/.+"
        }
    ''')
    req = self._run_init_and_get_requirement(
        filenames=('good-enough.txt', 'excluded.cpp'))
    self.assertEqual(sorted(req),
                     [tryjob_utils.RequiredBuild('luci.p.try', 'use')])

    req = self._run_init_and_get_requirement(
        filenames=('dir/some/excluded.takes.precedence.txt',
                   'dir/still.excluded.cpp'),
        actions=['verifier_skip'])
    self.assertEqual(sorted(req), [])

    req = self._run_init_and_get_requirement(
        filenames=('dir/excluded.cpp', 'dir/some/ditto.txt', 'dir/bingo'))
    self.assertEqual(sorted(req),
                     [tryjob_utils.RequiredBuild('luci.p.try', 'use')])

  def test_verify_location_regexp_exclude(self):
    self.config = test_utils.make_try_job_config('''
        builders {
          name: "p/try/ex"
          location_regexp_exclude: ".+/[+]/excluded\\.txt"
        }
    ''')
    req = self._run_init_and_get_requirement(
        filenames=('excluded.txt',), actions=['verifier_skip'])
    self.assertEqual(sorted(req), [])

    req = self._run_init_and_get_requirement(filenames=('not.excluded',))
    self.assertEqual(sorted(req),
                     [tryjob_utils.RequiredBuild('luci.p.try', 'ex')])

  def test_verify_equivalent_bots_user_override(self):
    self.config = test_utils.make_try_job_config('''
        builders {
          name: "p/try/main"
          equivalent_to {
            name: "q/try/equi"
            percentage: 100
          }
        }
    ''')
    main = tryjob_utils.RequiredBuild('luci.p.try', 'main')
    equi = tryjob_utils.RequiredBuild('luci.q.try', 'equi')

    req = self._run_init_and_get_requirement()
    self.assertEqual([equi.with_eq(main)], list(req))

    req = self._run_init_and_get_requirement(
        description='A\n\nNo-Equivalent-Builders: True')
    self.assertEqual([main.with_eq(equi)], list(req))

  def test_verify_equivalent_bots_percentage_only(self):
    self.config = test_utils.make_try_job_config('''
        builders {
          name: "p/try/main"
          equivalent_to {
            name: "q/try/equi"
            percentage: 99  # Slim chance of not being scheduled.
          }
        }
    ''')
    # Yes, is_in_experiment is not mocked, but it is deterministic and given
    # current values of attempt and builder names the test should
    # deterministically pass on any machine.
    req = self._run_init_and_get_requirement()
    main = tryjob_utils.RequiredBuild('luci.p.try', 'main')
    self.assertEqual(
        [tryjob_utils.RequiredBuild('luci.q.try', 'equi', equivalent_to=main)],
        list(req))

  def test_verify_equivalent_bots_whitelist_check(self):
    self.config = test_utils.make_try_job_config('''
        builders {
          name: "p/try/main"
          equivalent_to {
            name: "q/try/equi"
            percentage: 100  # Guaranteed to be scheduled.
            owner_whitelist_group: "dogfooders"
          }
        }
    ''')
    main = tryjob_utils.RequiredBuild('luci.p.try', 'main')
    equi = tryjob_utils.RequiredBuild('luci.q.try', 'equi')
    cria_fake = cria_cache.Fake({'dogfooders': ['owner@example.com']})
    req = self._run_init_and_get_requirement(cria_fake=cria_fake)
    self.assertEqual([equi.with_eq(main)], list(req))

    cria_fake.clear_cache()
    cria_fake.set_memberships({})
    req = self._run_init_and_get_requirement(cria_fake=cria_fake)
    self.assertEqual([main.with_eq(equi)], list(req))

    # Finally, even whitelisted owner still has only a percentage of dogfood.
    cria_fake.clear_cache()
    cria_fake.set_memberships({'dogfooders': ['owner@example.com']})
    with mock.patch(
        'infra_internal.services.cq.verification.base.is_in_experiment',
        autospec=True, return_value=False) as is_in_experiment_mock:
      req = self._run_init_and_get_requirement(cria_fake=cria_fake, number=898)
    self.assertEqual([main.with_eq(equi)], list(req))
    is_in_experiment_mock.assert_called_with(
        100, 'q/try/equi', 'x-review.example.com/898')

  def test_verify_whitelist_check_error_propagated(self):
    self.config = test_utils.make_try_job_config('''
        builders {
          name: "p/try/main"
          equivalent_to {
            name: "q/try/equi"
            percentage: 100  # Guaranteed to be scheduled.
            owner_whitelist_group: "dogfooders"
          }
        }
    ''')
    cria_fake = cria_cache.Fake()
    class Ex(Exception):
      pass
    cria_fake.inject_rpc_failures(Ex('rpc error'))
    with self.assertRaises(Ex):
      self._run_init_and_get_requirement(cria_fake=cria_fake)
    self.assertIsNone(self.verifier._requirement)

  def _verify_no_smth(self, description,
                      is_no_try=False, is_no_presubmit=False,
                      actions=tuple(['verifier_start']),
                      builds=tuple()):
    self.attempt = gerrit_fakes.singular_attempt(
        description=description)
    self.config = test_utils.make_try_job_config('''
        builders { name: "p/try/presubmit" disable_reuse: true }
        builders { name: "p/try/trytester" }
    ''')
    self.verifier = tryjob.TryjobVerifier(
        self.attempt, self.config, self.buildbucket, self.status_app)
    self.verifier._ensure_requirement()
    self.assertActionsPosted(list(actions))

    req = self.verifier._requirement
    self.assertFalse(req.is_custom)
    self.assertEqual(req.get_additional_builds(), frozenset())
    self.assertEqual(req.is_no_try, is_no_try)
    self.assertEqual(req.is_no_presubmit, is_no_presubmit)
    self.assertEqual(list(req), [
      tryjob_utils.RequiredBuild(
          'luci.p.try', b, disable_reuse=(b=='presubmit'))
      for b in builds])

  def test_verify_no_try(self):
    self._verify_no_smth('NoTrY=TrUe',
                         is_no_try=True,
                         actions=['verifier_notry', 'verifier_start'],
                         builds=['presubmit'])

  def test_verify_no_try_gerrit(self):
    self._verify_no_smth('T\n\nNo-Try: TruE',
                         is_no_try=True,
                         actions=['verifier_notry', 'verifier_start'],
                         builds=['presubmit'])

  def test_verify_no_try_gerrit_mixed_footers(self):
    self._verify_no_smth('T\n\n(Bad/:Footer)\nNo-Try: True',
                         is_no_try=True,
                         actions=['verifier_notry', 'verifier_start'],
                         builds=['presubmit'])

  def test_verify_no_try_gerrit_even_more_mixed_footers(self):
    self._verify_no_smth('T\n\n(Bad/:Footer)\nNo-Try: True\nWorse-footer',
                         is_no_try=True,
                         actions=['verifier_notry', 'verifier_start'],
                         builds=['presubmit'])

  def test_verify_no_try_dont_do_this_but_old_style_wins(self):
    # TODO(tandrii): add detection of conflicting directives and abort CQ
    # attempts.
    self._verify_no_smth('T\n\nNOTRY=TRUE\nNo-Try: False',
                         is_no_try=True,
                         actions=['verifier_notry', 'verifier_start'],
                         builds=['presubmit'])

  def test_verify_no_presubmit(self):
    self._verify_no_smth('NOPRESUBMIT=True',
                         is_no_presubmit=True,
                         builds=['trytester'])

  def test_verify_no_presubmit_gerrit(self):
    self._verify_no_smth('T\n\nNo-Presubmit: True',
                         is_no_presubmit=True,
                         builds=['trytester'])

  def test_verify_no_both(self):
    self._verify_no_smth('NOTRY=True\nNOPRESUBMIT=True',
                         is_no_try=True, is_no_presubmit=True,
                         actions=['verifier_notry', 'verifier_skip'])

  def test_verify_no_both_gerrit(self):
    self._verify_no_smth(
        'CL\n\nNo-Try: True\n(What/Ever)\nNo-Presubmit: True\nNo(\\Footer)',
         is_no_try=True, is_no_presubmit=True,
         actions=['verifier_notry', 'verifier_skip'])

  def test_verify_custom_bots_error(self):
    self.attempt = gerrit_fakes.singular_attempt(
        description='CQ_INCLUDE_TRYBOTS=make;it break')
    self.verifier = tryjob.TryjobVerifier(
        self.attempt, self.config, self.buildbucket, self.status_app)
    self.verifier._ensure_requirement()
    self.assertActionsPosted(['verifier_error'])
    self.assertEqual(tryjob_utils.Requirement(), self.verifier._requirement)

  def test_log_job_update(self):
    job_states = {
        ('luci.p.try', 'bot11'): Job(Job.SUCCEEDED),
    }
    self.verifier._ensure_requirement()
    self.assertActionsPosted(['verifier_start'])

    self.verifier._log_job_update(job_states)
    self.assertActionsPosted(['verifier_jobs_update'])
    # Non-CQ jobs should not cause a verifier update.
    job_states = {
        ('luci.p.try', 'bot11'): Job(Job.SUCCEEDED),
        ('luci.p.try', 'non-cq-bot'): Job(Job.SUCCEEDED),
    }
    self.verifier._log_job_update(job_states)
    self.assertActionsPosted([])

  def test_fail(self):
    build_parent = {
        'builder': 'parent',
        'bucket': 'luci.p.try',
        'build_id': 123,
        'url': 'http://parent',
        'state': Job.FAILED,
        'build_properties': {'failure_type': 'TEST_FAILURE'},
        'summary_markdown': 'Parent didn\'t trigger a child.',
    }
    # Missing URL (job may fail without starting).
    build_triggered = {
        'builder': 'child',
        'bucket': 'luci.p.try',
        'build_id': 456,
        'state': Job.FAILED,
        'build_properties': {'failure_type': 'TEST_FAILURE'},
    }
    self.config = test_utils.make_try_job_config('''
        builders { name: "p/try/parent" }
        builders { name: "p/try/child" triggered_by: "p/try/parent" }
    ''')
    jobs_fatal = {
      ('luci.p.try', 'normal'):
          Job(Job.FAILED, builds=[build_parent, build_triggered]),
    }
    v = tryjob.TryjobVerifier(
        self.attempt, self.config, status_app=self.status_app)
    error_message, fail_type, failed_try_jobs = (
        v._fail_details_from_failed_jobs(jobs_fatal))
    v._fail(error_message, fail_type, failed_try_jobs, 0)
    self.assertActionsPosted(['verifier_fail'])
    self.assertEqual(v.error_message, textwrap.dedent('''
      Try jobs failed on following builders:
        luci.p.try/parent JOB_FAILED http://parent
          Parent didn\'t trigger a child.
        luci.p.try/child JOB_FAILED <Buildbucket build #456 has no URL (maybe misspelled builder name?)>
    ''').strip())
    self.assertEqual(self.attempt.failed_reason, {
        'verifier': 'try job',
        'fail_type': 'failed-jobs',
        'failed_try_jobs': [{
          'builder': 'parent',
          'bucket': 'luci.p.try',
          'build_id': 123,
          'url': 'http://parent',
          'failure_type': 'TEST_FAILURE',
        }, {
          'builder': 'child',
          'bucket': 'luci.p.try',
          'build_id': 456,
          'url': 'No build URL',
          'failure_type': 'TEST_FAILURE',
        }]})

  def test_job_failure_types(self):
    build = {
      'builder': 'b1',
      'bucket': 'master.m1',
      'build_id': 456,
      'url': 'http://b1',
      'state': Job.FAILED,
      'build_properties': {},
    }
    v = tryjob.TryjobVerifier(
        self.attempt, self.config, status_app=self.status_app)

    # CQ timeout.
    _, _, failed_try_jobs = v._fail_details_from_failed_jobs({
        ('master.m1', 'b1'): Job(Job.TIMED_OUT, builds=[build])})
    self.assertEqual(failed_try_jobs[0]['failure_type'], 'INFRA_FAILURE')

    # TODO(tandrii): figure out what this case is about.
    # It's definitely not about Buildbucket timeout on LUCI stack,
    # since this doesn't exist.
    build['state'] = Job.TIMED_OUT
    _, _, failed_try_jobs = v._fail_details_from_failed_jobs({
        ('master.m1', 'b1'): Job(Job.FAILED, builds=[build])})
    self.assertEqual(failed_try_jobs[0]['failure_type'], 'INFRA_FAILURE')
    build['state'] = Job.FAILED

    # Missing failure type reported by the recipe.
    _, _, failed_try_jobs = v._fail_details_from_failed_jobs({
        ('master.m1', 'b1'): Job(Job.FAILED, builds=[build])})
    self.assertEqual(failed_try_jobs[0]['failure_type'], 'INFRA_FAILURE')

    # Unknown failure type reported by recipe.
    build['build_properties']['failure_type'] = 'FOOBAR_FAILURE_TYPE'
    _, _, failed_try_jobs = v._fail_details_from_failed_jobs({
        ('master.m1', 'b1'): Job(Job.FAILED, builds=[build])})
    self.assertEqual(failed_try_jobs[0]['failure_type'], 'INFRA_FAILURE')

    # Valid failure type.
    build['build_properties']['failure_type'] = 'PATCH_FAILURE'
    _, _, failed_try_jobs = v._fail_details_from_failed_jobs({
        ('master.m1', 'b1'): Job(Job.FAILED, builds=[build])})
    self.assertEqual(failed_try_jobs[0]['failure_type'], 'PATCH_FAILURE')

  def test_succeed(self):
    v = tryjob.TryjobVerifier(
        self.attempt, self.config, status_app=self.status_app)
    v._succeed(0)
    self.assertActionsPosted(['verifier_pass'])

  def test_trigger_jobs(self):
    self.buildbucket.trigger_try_jobs.return_value = None
    v = tryjob.TryjobVerifier(
        self.attempt, self.config, self.buildbucket, status_app=self.status_app)
    with mock.patch.object(
        v.counter_metric, 'increment', autospec=True) as metric_increment_mock:
      v._trigger_jobs(tryjob_utils.RequiredBuildSet.from_builds_map(
          {'luci.proj.try': ['builder']}))
    self.assertActionsPosted(['verifier_trigger'])
    self.assertTriggeredJobs({'luci.proj.try': ['builder']})
    metric_increment_mock.assert_called_once_with({
      'builder': 'builder',
      'project': 'proj',
      'bucket': 'try',
      'experimental': False,
      'type': 'trigger',
    })

  def test_update_catch_ensure_requirement_error(self):
    self.config = test_utils.make_try_job_config('''
        builders { name: "x/y/z" owner_whitelist_group: "group" }
    ''')
    cria_fake = cria_cache.Fake()
    cria_fake.inject_rpc_failures(Exception('rpc error'))
    self.verifier = tryjob.TryjobVerifier(
        self.attempt, self.config, self.buildbucket, self.status_app, cria_fake)
    self.attempt.initialize_verifiers([self.verifier])
    self.verifier.update()
    # No crashing. But also no progress.
    self.assertIsNone(self.verifier._requirement)
    self.assertEqual(
        self.verifier.state, base.VerifierState.PRIVILEGED_PROCESSING)
    self.assertActionsPosted([])

  def test_update_trigger_bucket_permission_error(self):
    error = buildbucket_util.BuildbucketConfigError('msg', 'some.bucket', 'put')
    future = self.buildbucket.search_async.return_value
    future.has_result.return_value = True
    future.get_result.return_value = ({}, None)
    self.buildbucket.trigger_try_jobs.return_value = error
    self.attempt.initialize_verifiers([self.verifier])
    self.verifier.update()
    self.assertActionsPosted(['verifier_start', 'verifier_fail'])
    self.assertEqual(
        self.verifier.error_message,
        'CQ has no permission to schedule in bucket some.bucket')

  def test_update_trigger_generic_permission_error(self):
    error = buildbucket_util.BuildbucketConfigError(
        'verbatim error, e.g., swarming 403', None, 'put')
    future = self.buildbucket.search_async.return_value
    future.has_result.return_value = True
    future.get_result.return_value = ({}, None)
    self.buildbucket.trigger_try_jobs.return_value = error
    self.attempt.initialize_verifiers([self.verifier])
    self.verifier.update()
    self.assertActionsPosted(['verifier_start', 'verifier_fail'])
    self.assertIn(
        'CQ cannot schedule tryjobs in one or more buckets',
        self.verifier.error_message)
    self.assertIn('verbatim error, e.g., swarming 403',
                  self.verifier.error_message)


class TryJobPendingStatusUpdateTest(_CommonTryJobVerifierTestCase):
  def setUp(self):
    super(TryJobPendingStatusUpdateTest, self).setUp()
    self.status_app._now = lambda: 1234567890.123456
    self._custom_retry_config = (
        cq_pb2.Verifiers.Tryjob.RetryConfig(
            single_quota=1,
            global_quota=2,
            failure_weight=2,
            transient_failure_weight=1,
            timeout_weight=2))

  def build(self, bucket, builder, delta_sec, state=Job.SUCCEEDED,
            transient=False, build_id=123, triggered_build_ids=None,
            do_not_retry=None):
    b = buildbucket_util.BuildSummary({
      'created_ts': mocks.gen_dt_after(delta_sec),
      'status_changed_ts': mocks.gen_dt_after(delta_sec),
      'bucket': bucket,
      'builder': builder,
      'build_id': build_id,
      'build_properties': {
        'buildername': builder,
      },
      'state': state,
    })
    assert bucket.startswith('luci.'), bucket
    project, short_bucket = bucket[len('luci.'):].split('.')
    expected_name = '%s/%s/%s' % (project, short_bucket, builder)
    for builder_config in self.config.builders:
      if builder_config.name == expected_name:
        if builder_config.triggered_by:
          parent_buildername = builder_config.triggered_by.split('/')[-1]
          b['build_properties']['parent_buildername'] = parent_buildername
        break
    if transient:
      b['build_properties']['failure_type'] = tryjob_utils.TRANSIENT_FAILURE
    if triggered_build_ids is not None:
      b['build_properties']['triggered_build_ids'] = triggered_build_ids
    if do_not_retry is not None:
      b['do_not_retry'] = do_not_retry
    return b

  def build1(self, *args, **kwargs):
    return self.build('luci.p.try', *args, **kwargs)

  def build2(self, *args, **kwargs):
    return self.build('luci.p2.b2', *args, **kwargs)

  def test_no_triggering_if_not_yet_trusted(self):
    return self._run(
      current_datetime=mocks.gen_dt_after(0),
      try_job_results=[],
      actions=['verifier_start'],
      triggered_jobs=None,
      extra_verifiers=[fake.FakeVerifier(
          'trust-verifier', base.VerifierState.UNTRUSTED_PROCESSING)]
    )

  def test_trigger_all_jobs_from_scratch(self):
    return self._run(
      current_datetime=mocks.gen_dt_after(0),
      try_job_results=[],
      actions=['verifier_start', 'verifier_trigger'],
      triggered_jobs={
          'luci.p.try': ['bot11', 'bot12'],
          'luci.p2.b2': ['bot21'],
      },
    )

  def test_trigger_some_missing_jobs(self):
    return self._run(
      current_datetime=mocks.gen_dt_after(100),
      try_job_results=[
          self.build1('bot11', 5, Job.PENDING),
      ],
      actions=['verifier_start', 'verifier_jobs_update', 'verifier_trigger'],
      triggered_jobs={
          'luci.p.try': ['bot12'],
          'luci.p2.b2': ['bot21'],
      },
    )

  def test_retry_failed_job(self):
    return self._run(
      current_datetime=mocks.gen_dt_after(100),
      try_job_results=[
          self.build1('bot11', 5, Job.FAILED),
          self.build1('bot12', 5),
          self.build2('bot21', 5),
      ],
      actions=['verifier_start', 'verifier_jobs_update',
               'verifier_retry', 'verifier_trigger'],
      triggered_jobs={'luci.p.try': ['bot11']},
    )

  def test_no_retry_failed_job(self):
    return self._run(
      current_datetime=mocks.gen_dt_after(100),
      try_job_results=[
          self.build1('bot11', 5, Job.FAILED, do_not_retry=True),
      ],
      actions=['verifier_start', 'verifier_jobs_update', 'verifier_fail'],
      triggered_jobs=None,
    )

  def test_default_retry_config_means_no_retries(self):
    return self._run(
      current_datetime=mocks.gen_dt_after(100),
      try_job_results=[self.build1('bot11', 5, Job.FAILED)],
      actions=['verifier_start', 'verifier_jobs_update', 'verifier_fail'],
      triggered_jobs=None,
      retry_config=cq_pb2.Verifiers.Tryjob.RetryConfig(),
    )

  def test_fail_the_patch_after_two_failed_retries(self):
    return self._run(
      current_datetime=mocks.gen_dt_after(100),
      try_job_results=[
          self.build1('bot11', 5, Job.FAILED),
          self.build1('bot11', 10, Job.FAILED),
          self.build1('bot12', 5),
          self.build2('bot21', 5),
      ],
      actions=['verifier_start', 'verifier_jobs_update', 'verifier_fail'],
      triggered_jobs={},
    )

  def test_wait_for_child_builds(self):
    return self._run(
      current_datetime=mocks.gen_dt_after(100),
      try_job_results=[
          self.build1('bot11', 5),
          self.build1('bot12', 5),
          self.build2('bot21', 5),
      ],
      actions=['verifier_start', 'verifier_jobs_update'],
      triggered_jobs={},
    )

  def test_retry_parent_build_when_child_fails(self):
    return self._run(
      current_datetime=mocks.gen_dt_after(100),
      try_job_results=[
          self.build1('bot11', 5),
          self.build1('bot12', 5),
          self.build2('bot21', 5, triggered_build_ids=[211]),
          self.build2('child1', 10, Job.FAILED, build_id=211),
      ],
      actions=['verifier_start', 'verifier_jobs_update',
                  'verifier_retry', 'verifier_trigger'],
      triggered_jobs={'luci.p2.b2': ['bot21']},
    )

  def test_wait_for_the_correct_child_after_parent_retry(self):
    return self._run(
      current_datetime=mocks.gen_dt_after(100),
      try_job_results=[
          self.build1('bot11', 5),
          self.build1('bot12', 5),
          self.build2('bot21', 5, triggered_build_ids=[211]),
          self.build2('child1', 10, Job.FAILED, build_id=211),
          self.build2('bot21', 15, triggered_build_ids=[411, 412]),
      ],
      actions=['verifier_start', 'verifier_jobs_update'],
      triggered_jobs={},
    )

  def test_retry_parent_build_when_grandchild_fails(self):
    return self._run(
      current_datetime=mocks.gen_dt_after(100),
      try_job_results=[
          self.build1('bot11', 5),
          self.build1('bot12', 5),
          self.build2('bot21', 5, triggered_build_ids=[211, 212]),
          self.build2('child1', 10, Job.SUCCEEDED, build_id=211),
          self.build2('child2', 13, Job.SUCCEEDED, build_id=212,
                      triggered_build_ids=[2121]),
          self.build2('grandchild1', 20, Job.FAILED, build_id=2121),
      ],
      actions=['verifier_start', 'verifier_jobs_update',
                  'verifier_retry', 'verifier_trigger'],
      triggered_jobs={'luci.p2.b2': ['bot21']},
    )

  def test_wait_for_grandparent_child_to_trigger_on_retry(self):
    return self._run(
      current_datetime=mocks.gen_dt_after(100),
      try_job_results=[
          self.build1('bot11', 5),
          self.build1('bot12', 5),
          self.build2('bot21', 5, triggered_build_ids=[211, 212]),
          self.build2('child1', 10, Job.SUCCEEDED, build_id=211),
          self.build2('child2', 13, Job.SUCCEEDED, build_id=212,
                      triggered_build_ids=[2121]),
          self.build2('grandchild1', 20, Job.FAILED, 212, build_id=2121),
          self.build2('bot21', 25, triggered_build_ids=[411, 412]),
          self.build2('child1', 30, Job.SUCCEEDED, build_id=411),
          self.build2('child2', 43, Job.SUCCEEDED, build_id=412),
      ],
      actions=['verifier_start', 'verifier_jobs_update'],
      triggered_jobs={},
    )

  def test_succeed_when_everything_succeeds(self):
    return self._run(
      current_datetime=mocks.gen_dt_after(100),
      try_job_results=[
          self.build1('bot11', 5),
          self.build1('bot12', 5),
          self.build2('bot21', 5, triggered_build_ids=[211, 212]),
          self.build2('child1', 10, Job.SUCCEEDED, build_id=211),
          self.build2('child2', 13, Job.SUCCEEDED, build_id=212,
                      triggered_build_ids=[2121]),
          self.build2('grandchild1', 20, Job.SUCCEEDED, build_id=2121),
      ],
      actions=['verifier_start', 'verifier_jobs_update', 'verifier_pass'],
      triggered_jobs={},
    )

  def test_trigger_missing_jobs_ignoring_previously_failed_ones(self):
    return self._run(
      current_datetime=mocks.gen_dt_after(100),
      try_job_results=[
          self.build1('bot11', 5, Job.PENDING),
          self.build1('bot12', -5, Job.FAILED),
          self.build1('bot12', -15, Job.FAILED),
          self.build1('bot12', -35, Job.FAILED),
      ],
      actions=['verifier_start', 'verifier_jobs_update', 'verifier_trigger'],
      triggered_jobs={
          'luci.p.try': ['bot12'],
          'luci.p2.b2': ['bot21'],
      },
    )

  def test_custom_retry_fail_after_only_one_failure(self):
    # ... because try_job_retry_quota=1 and failure_retry_weight=2.
    return self._run(
      current_datetime=mocks.gen_dt_after(100),
      retry_config=self._custom_retry_config,
      try_job_results=[
          self.build1('bot11', 5, Job.FAILED),
          self.build1('bot12', 5),
          self.build2('bot21', 5),
      ],
      actions=['verifier_start', 'verifier_jobs_update', 'verifier_fail'],
      triggered_jobs={},
    )

  def test_custom_retry_fail_parent_when_child_fails(self):
    # ... because try_job_retry_quota=1 and failure_retry_weight=2.
    return self._run(
      current_datetime=mocks.gen_dt_after(100),
      retry_config=self._custom_retry_config,
      try_job_results=[
          self.build1('bot11', 5),
          self.build1('bot12', 5),
          self.build2('bot21', 5, triggered_build_ids=[211]),
          self.build2('child1', 10, Job.FAILED, build_id=211),
      ],
      actions=['verifier_start', 'verifier_jobs_update', 'verifier_fail'],
      triggered_jobs={},
    )

  def test_custom_retry_fail_parent_when_grandchild_fails(self):
    # ... because try_job_retry_quota=1 and failure_retry_weight=2.
    return self._run(
      current_datetime=mocks.gen_dt_after(100),
      retry_config=self._custom_retry_config,
      try_job_results=[
          self.build1('bot11', 5),
          self.build1('bot12', 5),
          self.build2('bot21', 5, triggered_build_ids=[211, 212]),
          self.build2('child1', 10, Job.SUCCEEDED, build_id=211),
          self.build2('child2', 13, Job.SUCCEEDED, build_id=212,
                      triggered_build_ids=[2121]),
          self.build2('grandchild1', 20, Job.FAILED, build_id=2121),
      ],
      actions=['verifier_start', 'verifier_jobs_update', 'verifier_fail'],
      triggered_jobs={},
    )

  def test_custom_retry_succeed_when_everything_succeeds(self):
    return self._run(
      current_datetime=mocks.gen_dt_after(100),
      retry_config=self._custom_retry_config,
      try_job_results=[
          self.build1('bot11', 5),
          self.build1('bot12', 5),
          self.build2('bot21', 5, triggered_build_ids=[211, 212]),
          self.build2('child1', 10, Job.SUCCEEDED, build_id=211),
          self.build2('child2', 13, Job.SUCCEEDED, build_id=212,
                      triggered_build_ids=[2121]),
          self.build2('grandchild1', 20, Job.SUCCEEDED, build_id=2121),
      ],
      actions=['verifier_start', 'verifier_jobs_update', 'verifier_pass'],
      triggered_jobs={},
    )

  def _run(self, current_datetime, try_job_results,
           actions=None, triggered_jobs=None, retry_config=None,
           extra_verifiers=None):
    self.buildbucket.reset_mock()
    self.buildbucket.trigger_try_jobs.return_value = None

    future = self.buildbucket.search_async.return_value
    future.has_result.return_value = True
    future.get_result.return_value = (
        tryjob_utils._aggregate_try_job_results(try_job_results), None)

    self.attempt = gerrit_fakes.singular_attempt(
        number=123, patchset=4, triggered_at=mocks.gen_dt_after(0))
    self.verifier = tryjob.TryjobVerifier(
        self.attempt, self.config, self.buildbucket, self.status_app)
    if retry_config is not None:
      self.verifier._config.retry_config.CopyFrom(retry_config)
    self.attempt.initialize_verifiers([self.verifier] + (extra_verifiers or []))
    with mock.patch('infra_internal.services.cq.zulu.now', autospec=True,
                    return_value=current_datetime):
      self.attempt.incremental_verify()
    self.longMessage = True
    self.assertActionsPosted(actions or [])
    self.assertTriggeredJobs(triggered_jobs)
    self.assertActionsPosted([])
    return {
      'status_app': [p.to_dict() for p in self.status_app_events],
    }


class TestTriggerExperimentalTryJob(mocks.TestCase):
  def test_always_succeeds(self):
    v = tryjob.ExperimentalTryjobVerifier(
        None, cq_pb2.Verifiers.Tryjob(),
        self.status_app, self.attempt)
    self.assertEqual(base.VerifierState.SUCCEEDED, v.state)
    self.assertIsNone(v.why_postpone())

  def test_read_trybots_config(self):
    """Tests that experimental tryjobs config is read as expected."""
    config = '''
        builders {
          name: "chromium/try/linux_abc_rel"
          experiment_percentage: 100.0
        }
        builders {
          name: "chromium/try/linux_def_rel"
          experiment_percentage: 200.0
        }
    '''
    expected = {'luci.chromium.try': ['linux_abc_rel', 'linux_def_rel']}
    self._test_trybots_config(config, expected)

  def test_read_trybots_config_notry(self):
    config = '''
        builders {
          name: "chromium/try/linux_abc_rel"
          experiment_percentage: 100.0
        }
        builders {
          name: "chromium/try/experimental_presubmit"
          experiment_percentage: 100.0
          disable_reuse: true
        }
    '''
    expected = tryjob_utils.RequiredBuildSet([tryjob_utils.RequiredBuild(
        'luci.chromium.try', 'experimental_presubmit', disable_reuse=True)])
    self._test_trybots_config(config, expected, description='a\nNOTRY=True')

  def test_read_trybots_config_nopresubmit(self):
    config = '''
        builders {
          name: "chromium/try/linux_abc_rel"
          experiment_percentage: 100.0
        }
        builders {
          name: "chromium/try/experimental_presubmit"
          experiment_percentage: 100.0
          disable_reuse: true
        }
    '''
    expected = {'luci.chromium.try': ['linux_abc_rel']}
    self._test_trybots_config(config, expected,
                              description='a\nNOPRESUBMIT=True')

  def _test_trybots_config(
      self, config_raw_str, expected, description=''):
    if not isinstance(expected, tryjob_utils.RequiredBuildSet):
      expected = tryjob_utils.RequiredBuildSet.from_builds_map(expected)
    config = test_utils.make_try_job_config(config_raw_str)
    attempt = mocks.AttemptMock(101, 1, description=description or 'foo')
    verifier = tryjob.ExperimentalTryjobVerifier(
        self.buildbucket, config, self.status_app, attempt)
    verifier._ensure_requirement()
    logging.debug('input config:\n%s', config)
    logging.debug('expected:\n%s', expected)
    logging.debug('actual requirement:\n%s', verifier._requirement)
    self.assertEqual(expected, verifier._requirement)

  def test_update_pending_status(self):
    def build(bucket, builder, build_num, delta_sec=0,
              state=Job.SUCCEEDED):
      b = {
          'created_ts': mocks.gen_dt_after(delta_sec),
          'status_changed_ts': mocks.gen_dt_after(delta_sec),
          'bucket': bucket,
          'builder': builder,
          'buildnumber': build_num,
          'build_properties': {},
          'state': state,
      }
      return b

    build1 = lambda *args, **kwargs: build('luci.p.try', *args, **kwargs)
    tests = [
        # 0. Trigger all jobs from scratch.
        {'current_datetime': mocks.gen_dt_after(0),
         'try_job_results': [],
         'actions': ['verifier_start'],
         'triggered_jobs': {'luci.p.try': ['builder1', 'builder2']},
        },
        # 1. Trigger one missing job.
        {'current_datetime': mocks.gen_dt_after(100),
         'try_job_results': [
             build1('builder1', 11, 5, Job.PENDING),
         ],
         'actions': [],
         'triggered_jobs': {'luci.p.try': ['builder2']},
        },
        # 2. No jobs to trigger.
        {'current_datetime': mocks.gen_dt_after(100),
         'try_job_results': [
             build1('builder1', 11, 5, Job.FAILED),
             build1('builder2', 11, 5, Job.SUCCEEDED),
         ],
         'actions': [],
         'triggered_jobs': {},
        },
        # 3. One job failed in previous attempt so triggered in a new attempt.
        {'current_datetime': mocks.gen_dt_after(100),
         'try_job_results': [
             build1('builder1', 11, -5, Job.FAILED),
             build1('builder2', 11, 5, Job.SUCCEEDED),
         ],
         'actions': [],
         'triggered_jobs': {'luci.p.try': ['builder1']},
        },
    ]

    config = test_utils.make_try_job_config('''
        builders {
          name: "p/try/builder1"
          experiment_percentage: 100.0
        }
        builders {
          name: "p/try/builder2"
          experiment_percentage: 100.0
        }
    ''')
    for i, test in enumerate(tests):
      self.buildbucket.reset_mock()
      self.buildbucket.trigger_try_jobs.return_value = 0

      logging.info('test_update_pending_status #%d', i)
      # TODO(tandrii): get rid of the aggregation func and fake actual bbucket
      # json values to test buildbucket_util logic as well.
      future = self.buildbucket.search_async.return_value
      future.has_result.return_value = True
      future.get_result.return_value = (
          tryjob_utils._aggregate_try_job_results(test['try_job_results']),
          None)
      attempt = mocks.AttemptMock(i, 1 + i % 3)
      verifier = tryjob.ExperimentalTryjobVerifier(
        self.buildbucket, config, self.status_app, attempt)
      attempt.initialize_verifiers([verifier])

      with mock.patch('infra_internal.services.cq.zulu.now', autospec=True,
                      return_value=test['current_datetime']):
        verifier.update()

      jobs_to_trigger = test.get('triggered_jobs')
      if jobs_to_trigger:
        required_build_set = tryjob_utils.RequiredBuildSet.from_builds_map(
            jobs_to_trigger)
        self.buildbucket.trigger_try_jobs.assert_called_once_with(
            attempt, required_build_set, experimental=True)
        self.assertEqual(self.status_app.pop_actions(), ['verifier_trigger'])
      else:
        self.assertFalse(self.buildbucket.trigger_try_jobs.called)


class TryProcessingEnd2EndTest(mocks.TestCase):
  """Tests all processing of tryjob data between Buildbucket and status_app.

  These tests feeds real tryjob results to Buildbucket interface, and then runs
  all the conversions, filtering, merging, and other processing of them.
  Finally, each test produce one kind of expectations:
    * tryjobs that have to be triggered
    * cq status app json results sent
    * attempt tryjob verifier status change_state

  The goal of these tests isn't to test logic of tryjob verifier and or its
  utils, but rather capture differences to be reviewed later so as to prevent
  unintentional differences.

  Therefore, DO NOT ADD tryjob logic tests here.
  """

  def setUp(self):
    super(TryProcessingEnd2EndTest, self).setUp()
    # Parent class sets up self.status_app with default project name,
    # but individual tests need to specify their own names. So, close
    # and delete original status app.
    self.status_app.close()
    self.status_app = None
    self.config = None
    self.verifier = None
    self.buildbucket = None

  def _run(self, search_results, update_times=1):
    self.buildbucket = buildbucket_util.Buildbucket(
        'host', mocks.CREDENTIAL_FILE,
        tryjob_cancelator.Cancelator.fake(self.config))
    def results_from_file(fname):
      logging.info('loading bb results from %s', fname)
      path = os.path.join(os.path.dirname(__file__), 'data', fname)
      with open(path) as f:
        return json.load(f)

    with mock.patch(
        'infra_internal.services.cq.service_util.lease') as bb_service_obj:
      search_mock = bb_service_obj.return_value.__enter__.return_value.search
      search_mock.return_value.execute.side_effect = (
        results_from_file(r) for r in search_results)

      self.verifier = tryjob.TryjobVerifier(
          self.attempt, self.config, self.buildbucket, self.status_app)
      self.attempt.initialize_verifiers([self.verifier])
      for i in xrange(update_times):
        logging.debug('### verifier update %d ###', i+1)
        self.verifier.update()
        self.assertTrue(
            buildbucket_util.SearchFuture.wait_for_all_futures_to_exit(1),
            'Some outstanding Buildbucket requests did not complete in time')
      expectations = {
        'status_app': [p.to_dict() for p in self.status_app.pop_packets()],
        'verifier_status_state': self.verifier.state.name,
      }
      expectations.update(self.get_events_for_expectations())
      return expectations

  @mock.patch('infra_internal.services.cq.zulu.now', autospec=True)
  def test_gerrit_chromium_505487_1(self, zulu_now_mock):
    now = lambda: 1494585811
    self.status_app = mocks.AsyncPushStub(
        now=now, bigquery_client=self.bigquery_client)
    zulu_now_mock.return_value = zulu.to_utc(
        datetime.datetime.utcfromtimestamp(1494585811))
    change_info_raw = json.loads(open(os.path.join(
        os.path.dirname(__file__), 'data',
        'pending.gerrit.505487.1.json')).read())
    self.attempt = gerrit.GerritAttempt(
        gerrit.GerritCandidate([
            gerrit_util.CQedChange.fake(
                gerrit_util.ChangeInfo.from_raw(
                    'chromium-review.googlesource.com', change_info_raw),
                config_group=cq_pb2.ConfigGroup(),
                dependencies=())]))
    self.config = test_utils.make_try_job_config('''
        builders {
          name: "chromium/try/chromium_presubmit"
          disable_reuse: true
        }
        builders {
          name: "chromium/try/linux_chromium_chromeos_ozone_rel_ng"
        }
        builders {
          name: "chromium/try/ios-device"
        }
        builders {
          name: "chromium/try/cast_shell_android"
        }
        builders {
          name: "chromium/try/parent_to_be_triggered"
        }
        builders {
          name: "chromium/try/grandchild1"
          triggered_by: "chromium/try/parent_to_be_triggered"
        }
    ''')
    return self._run(
        ['buildbucket.fetch.empty.json',
         'buildbucket.fetch.gerrit.505487.1.json'],
        update_times=4)
