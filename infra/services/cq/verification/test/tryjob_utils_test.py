#!/usr/bin/env python
# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
#
"""Tests for verification/tryjob_utils.py."""

import contextlib
import copy
import json
import logging
import os
import traceback
import unittest

import mock

from infra_internal.services.cq import buildbucket_util
from infra_internal.services.cq import tryjob_cancelator
from infra_internal.services.cq import errors  # Must be after mocks.
from infra_internal.services.cq import zulu
from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.test import gerrit_fakes
from infra_internal.services.cq.test import mocks
from infra_internal.services.cq.test import test_utils
from infra_internal.services.cq.verification import tryjob_utils
from infra_internal.services.cq.verification.tryjob_utils import Job


def result(delta_sec=0, **kwargs):
  r = {
    'status_changed_ts': mocks.gen_dt_after(delta_sec),
    'created_ts': mocks.gen_dt_after(delta_sec)
  }
  r.update(kwargs)
  return r


def build_gen(config, project, short_bucket):
  def build(builder, build_id, state=Job.SUCCEEDED, delta_sec=0,
            job_state=None, transient=False, failure_hash=None,
            triggered_build_ids=None):
    kwargs = {
      'build_properties': {'buildername': builder},
      'state': state,
    }
    if build_id is not None:
      kwargs['build_properties']['build_id'] = build_id
    for builder_config in config.builders:
      if builder_config.name == ('%s/%s/%s' % (project, short_bucket, builder)):
        break
    else:
      builder_config = None
    if builder_config and builder_config.triggered_by:
      parent_buildername = builder_config.triggered_by
      kwargs['build_properties']['parent_buildername'] = parent_buildername
    if transient:
      kwargs['build_properties']['failure_type'] = \
          tryjob_utils.TRANSIENT_FAILURE
    if failure_hash is not None:
      kwargs['build_properties']['failure_hash'] = failure_hash
    if triggered_build_ids is not None:
      kwargs['build_properties']['triggered_build_ids'] = triggered_build_ids
    if job_state:
      kwargs['job_state'] = job_state
    return result(
        delta_sec, bucket='luci.%s.%s' % (project, short_bucket),
        builder=builder, build_id=build_id or 123, **kwargs)
  return build


class TestTryJobUtils(unittest.TestCase):
  def setUp(self):
    super(TestTryJobUtils, self).setUp()
    self.default_retry_config = (
        cq_pb2.Verifiers.Tryjob.RetryConfig(
            single_quota=1,
            global_quota=2,
            failure_weight=1,
            transient_failure_weight=1,
            timeout_weight=2))
    self.default_retry_config.single_quota = 1
    self.maxDiff = None

  def tearDown(self):
    mock.patch.stopall()
    super(TestTryJobUtils, self).tearDown()

  def test_project_bucket_for_report(self):
    f = tryjob_utils.TryjobMetricsMixin._project_bucket_for_report
    exp = lambda p, b: {'project': p, 'bucket': b}

    self.assertEqual(
        f('luci.this-project.try'),
        exp('this-project', 'try'))
    self.assertEqual(
        f('luci.other.try.something'),
        exp('other', 'try.something'))

  def test_get_cq_include_trybots(self):
    f = lambda msg: sorted(tryjob_utils.get_cq_include_trybots(msg))
    rb = lambda bucket, builder: tryjob_utils.RequiredBuild(
        bucket, builder, None)
    self.assertEqual(f(''), [])
    self.assertEqual(f('Test'), [])
    self.assertEqual(f('CQ_INCLUDE_TRYBOTS=luci.p.try:mac,win'),
                     [rb('luci.p.try', 'mac'), rb('luci.p.try', 'win')])
    self.assertEqual(f('Footers need first paragraph\n\n'
                       'Empty-Value-Is-Ok:    \n'
                       'CQ-Include-Trybots: luci.p.try:mac,win'),
                     [rb('luci.p.try', 'mac'), rb('luci.p.try', 'win')])
    self.assertEqual(f('Test\n\n'
                       'CQ_INCLUDE_TRYBOTS=luci.p.try:p1\n\n'
                       'CQ-Include-Trybots: luci.q.try:q1;luci.p.try:p2'),
                     [rb('luci.p.try', 'p1'), rb('luci.p.try', 'p2'),
                      rb('luci.q.try', 'q1')])

    with self.assertRaises(tryjob_utils.InvalidCQIncludeTrybotsDirective):
      f('CQ_INCLUDE_TRYBOTS=')
    with self.assertRaises(tryjob_utils.InvalidCQIncludeTrybotsDirective):
      f('CQ_INCLUDE_TRYBOTS=;')
    with self.assertRaises(tryjob_utils.InvalidCQIncludeTrybotsDirective):
      f('CQ_INCLUDE_TRYBOTS=luci.q.try:builder;')
    with self.assertRaises(tryjob_utils.InvalidCQIncludeTrybotsDirective):
      f('CQ_INCLUDE_TRYBOTS=luci.q.try:;luci.p.try:builder')
    with self.assertRaises(
        tryjob_utils.InvalidCQIncludeTrybotsDirective) as ctx:
      f('CQ_INCLUDE_TRYBOTS=:win,mac')
    self.assertEqual(
        ctx.exception.get_human_message(),
        'bucket must be non-empty in `:win,mac`. '
        'Correct syntax is "bucket1:bot1,bot2;bucket2:bot3,bot4".')

  class FakePending(object):
    def __init__(self, description, target_ref='refs/heads/master', files=None):
      self.description = description
      self.target_ref = target_ref
      self.files = files or ['also/modifies.here', 'added.there', 'r/e/m/ov.ed']

    @property
    def locations(self):
      return ['https://gerrit.url/project/+/' + f for f in self.files]

  def test_get_specified_try_bots_bad_syntax(self):
    """Assert that get_specified_try_bots fails if CQ_INCLUDE_TRYBOTS is bad."""
    existing_config = test_utils.make_try_job_config(
        'builders { name: "p/try/bot0" }')
    p = self.FakePending('T\n\nCq-Include-Trybots: bad syntax')
    with self.assertRaises(tryjob_utils.InvalidCQIncludeTrybotsDirective):
      tryjob_utils.compute_requirement(existing_config, p)

  def test_get_specified_try_bots_ok(self):
    """Assert that get_specified_try_bots succeeds in the normal case."""
    expected = tryjob_utils.RequiredBuildSet.from_verifier_config(
        test_utils.make_try_job_config('''
          builders {
            name: "p/try/bot0"
            triggered_by: "p/try/FEAT OF STRENGTH"
          }
          builders {
            name: "p/try/FEAT OF STRENGTH"
          }
          builders {
            name: "p/try/bot1"
          }
          builders {
            name: "p/try/bot2"
          }
          builders {
            name: "q/try/bot3"
          }
          builders {
            name: "q/try/bot4"
          }
    '''))

    existing_config = test_utils.make_try_job_config('''
          builders {
            name: "p/try/bot0"
            triggered_by: "p/try/FEAT OF STRENGTH"
          }
          builders {
            name: "p/try/FEAT OF STRENGTH"
          }
    ''')
    p = self.FakePending(
        'T\n\nCq-Include-Trybots: luci.p.try:bot1,bot2;luci.q.try:bot3,bot4')
    r = tryjob_utils.compute_requirement(existing_config, p)
    self.assertTrue(r.is_custom)
    self.assertFalse(r.is_no_try)
    self.assertFalse(r.is_no_presubmit)
    self.assertEqual(expected, r)
    self.assertEqual(r.get_skipped_builds(), frozenset())
    self.assertEqual(r.get_additional_builds(),
                     set(tryjob_utils.get_cq_include_trybots(p.description)))

  def test_get_specified_try_bots_no_presubmit(self):
    """Assert get_specified_try_bots skips presubmit when NOPRESUBMIT=true."""
    p = self.FakePending(
        'NOPRESUBMIT=true\n'
        'CQ_INCLUDE_TRYBOTS=luci.p.try:bot1presubmit,bot2;luci.q.try:bot3,bot4')
    # Note that although "presubmit" bot is manually included,
    # in v2.cfg bot name isn't used for deciding if it is presubmit or not,
    # instead disable_reuse field is used. Thus, no presubmit builders will be
    # skipped here.
    expected = tryjob_utils.RequiredBuildSet.from_verifier_config(
        test_utils.make_try_job_config('''
            builders { name: "p/try/bot1presubmit" }
            builders { name: "p/try/bot2" }
            builders { name: "q/try/bot3" }
            builders { name: "q/try/bot4" }
        '''))
    r = tryjob_utils.compute_requirement(test_utils.make_try_job_config(''), p)
    self.assertTrue(r.is_custom)
    self.assertFalse(r.is_no_try)
    self.assertTrue(r.is_no_presubmit)
    self.assertEqual(expected, r)
    self.assertEqual(r.get_skipped_builds(), frozenset())
    # All builds come from description, and all of them are additional.
    self.assertEqual(r.get_additional_builds(), frozenset(expected))

  def test_get_specified_try_bots_no_try(self):
    """Assert get_specified_try_bots skips trybot when NOTRY=true."""
    # presubmit bot added via CQ_INCLUDE_TRYBOTS doesn't get disable_reuse,
    # and hence is skipped alongside other builders.
    p = self.FakePending(
        'NOTRY=true\n'
        'CQ_INCLUDE_TRYBOTS=luci.q.try:builder,presubmit')
    expected = tryjob_utils.RequiredBuildSet.from_verifier_config(
        test_utils.make_try_job_config(''))
    r = tryjob_utils.compute_requirement(test_utils.make_try_job_config(''), p)
    self.assertFalse(r.is_custom)
    self.assertTrue(r.is_no_try)
    self.assertFalse(r.is_no_presubmit)
    self.assertEqual(expected, r)
    self.assertEqual(2, len(r.get_skipped_builds()))
    self.assertEqual(r.get_additional_builds(), frozenset())

  def test_experimental_requirement(self):
    """Tests compute_requirement works with experimental bots."""
    p = self.FakePending('')
    config = test_utils.make_try_job_config('''
        builders { name: "p/try/E" experiment_percentage: 100 }
        builders { name: "p/try/D" experiment_percentage: 5 }
    ''')
    r = tryjob_utils.compute_requirement(
        config, p,
        # Select just 1 of two experimental builders.
        should_experiment=mock.Mock(side_effect=[True, False]))
    self.assertFalse(r.is_custom)
    self.assertFalse(r.is_no_try)
    self.assertFalse(r.is_no_presubmit)
    self.assertEqual(len(r), 1)

  def test_experimental_requirement_ignores_included_trybots(self):
    # compute_requirement with should_experiment ignores CQ_INCLUDE_TRYBOTS,
    # however it still processes all non-experimental trybots.
    # TODO(Tandrii): treat experimental bots as separate entity in Requirement
    # and merge two try job verifiers into 1.
    p = self.FakePending('T\n\nCQ_INCLUDE_TRYBOTS=luci.q.try:X,Y')
    config = test_utils.make_try_job_config('''
        builders { name: "p/try/E" experiment_percentage: 100 }
        builders { name: "p/try/D" experiment_percentage: 5 }
        builders { name: "p/try/N" }
        builders { name: "p/try/P"
                   equivalent_to { name: "q/not/chosen" }}
    ''')
    r = tryjob_utils.compute_requirement(
        config, p,
        # Select just 1 of two experimental builders.
        should_experiment=mock.Mock(side_effect=[True, False]))
    self.assertFalse(r.is_custom)
    self.assertFalse(r.is_no_try)
    self.assertFalse(r.is_no_presubmit)
    self.assertEqual(sorted(rb.builder_name for rb in r), ['E', 'N', 'P'])

  def test_equivalent_to_requirement(self):
    """Tests compute_requirement works with equivalent_to sections."""
    p = self.FakePending('')
    config = test_utils.make_try_job_config('''
        builders { name: "q/try/E" equivalent_to { name: "p/try/e" }}
        builders { name: "q/try/skipped" experiment_percentage: 5 }
    ''')
    r = tryjob_utils.compute_requirement(
        config, p, choose_equivalent_builder=lambda _, __, e: e)
    self.assertFalse(r.is_custom)
    self.assertFalse(r.is_no_try)
    self.assertFalse(r.is_no_presubmit)

    luci = tryjob_utils.RequiredBuild('luci.p.try', 'e')
    bbot = tryjob_utils.RequiredBuild('luci.q.try', 'E')
    self.assertEqual(list(r), [luci.with_eq(bbot)])

    r = tryjob_utils.compute_requirement(
        config, p, choose_equivalent_builder=lambda _, E, __: E)
    self.assertEqual(list(r), [bbot.with_eq(luci)])

  def test_job_state_equality(self):
    """Ensure that Jobs compare appropriately for tests."""
    job1 = Job(builds=0)
    job2 = Job(builds=1)
    job3 = Job(state=3)
    job4 = Job(quota=100)
    class JobFake(object):
      pass
    job5 = JobFake()
    self.assertEqual(job1, job2)
    self.assertNotEqual(job1, job3)
    self.assertNotEqual(job1, job4)
    self.assertNotEqual(job1, job5)
    self.assertNotEqual(job1, None)

  def test_filter_by_state(self):
    results = [
        result(-3600, job_state=Job(Job.SUCCEEDED)),
        result(1000, job_state=Job(Job.SUCCEEDED)),
        result(2000, job_state=Job(Job.FAILED)),
    ]
    self.assertEqual(tryjob_utils.filter_by_state(
        results, Job.SUCCEEDED), results[:2])
    self.assertEqual(tryjob_utils.filter_by_state(
        results, Job.FAILED), results[2:3])
    # Inverse the previous two tests.
    self.assertEqual(tryjob_utils.filter_by_state(
        results, Job.SUCCEEDED, match=False), results[2:3])
    self.assertEqual(tryjob_utils.filter_by_state(
        results, Job.FAILED, match=False), results[:2])

  def test_filter_by_time(self):
    results = [
        result(-3600, job_state=Job(Job.SUCCEEDED)),
        result(1000, job_state=Job(Job.SUCCEEDED)),
        result(2000, job_state=Job(Job.FAILED)),
    ]
    self.assertEqual(tryjob_utils.filter_by_time(
        results, mocks.gen_dt_after(0)), results[1:])
    self.assertEqual(tryjob_utils.filter_by_time(
        results, mocks.gen_dt_after(1500)), results[2:])

  def test_builder_summary(self):
    transient_quota = self.default_retry_config.transient_failure_weight
    regular_quota = self.default_retry_config.failure_weight
    timeout_quota = self.default_retry_config.timeout_weight

    all_job_states = (
        Job.NOT_TRIGGERED, Job.PENDING,
        Job.RUNNING, Job.SUCCEEDED,
        Job.FAILED, Job.TIMED_OUT)

    def job(state, quota=None, builds=None, prev_builds=None):
      if quota is None and state == Job.TIMED_OUT:
        quota = timeout_quota
      if quota is None and state == Job.FAILED:
        quota = regular_quota
      return Job(state, quota, builds=builds, prev_builds=prev_builds)

    def build(delta_sec, job_state):
      """Create a build and add itself to its Job."""
      b = result(delta_sec=delta_sec, job_state=job_state)
      b['job_state'].builds = [b]
      return b

    tests = [
        # 0. Success from prior CQ attempt supersedes anything.
        {'builds': [build(-100, job(Job.SUCCEEDED))] + [
            build(200, job(r)) for r in all_job_states
            if r != Job.SUCCEEDED],
         'expect': job(Job.SUCCEEDED, quota=3, builds=1),
        },
        # 1. Success from the current attempt supersedes anything.
        {'builds': [build(200, job(r)) for r in all_job_states],
         'expect': job(Job.SUCCEEDED, quota=3, builds=1),
        },
        # 2. Running build from a prior attempt supersedes anything but success.
        {'builds': [build(-200, job(Job.RUNNING))] + [
            build(100, job(r)) for r in all_job_states
            if r not in [Job.RUNNING, Job.SUCCEEDED]],
         'expect': job(Job.RUNNING, quota=3, builds=1),
        },
        # 3. Running build from the current attempt.
        {'builds': [build(200, job(Job.RUNNING))] + [
            build(100, job(r)) for r in all_job_states
            if r not in [Job.RUNNING, Job.SUCCEEDED]],
         'expect': job(Job.RUNNING, quota=3, builds=1),
        },
        # 4. Timed out build from a prior attempt is ignored.
        {'builds': [build(-1, job(Job.TIMED_OUT))],
         'expect': job(Job.NOT_TRIGGERED, builds=0),
        },
        # 5. Build timed out within the current attempt.
        {'builds': [build(1, job(Job.TIMED_OUT))],
         'expect': job(Job.TIMED_OUT, builds=1),
        },
        # 6. Pending build from a prior attempt.
        {'builds': [build(-200, job(Job.PENDING))] + [
            build(100, job(r)) for r in all_job_states
            if r not in [Job.RUNNING, Job.SUCCEEDED,
                         Job.PENDING]],
         'expect': job(Job.PENDING, quota=3, builds=1),
        },
        # 7. Pending build from the current attempt.
        {'builds': [build(200, job(Job.PENDING))] + [
            build(100, job(r)) for r in all_job_states
            if r not in [Job.RUNNING, Job.SUCCEEDED,
                        Job.PENDING]],
         'expect': job(Job.PENDING, quota=3, builds=1),
        },
        # 8. Failed builds only counted within the current attempt.
        {'builds': [build(-1, job(Job.FAILED, transient_quota)),
                    build(-100, job(Job.FAILED)),
                    build(100, job(Job.FAILED, transient_quota)),
                    build(200, job(Job.FAILED))],
         'expect': job(Job.FAILED, transient_quota + regular_quota,
                       builds=2),
        },
        # 9. Failed builds before current attempt are ignored.
        {'builds': [build(-1, job(Job.FAILED)),
                    build(-100, job(Job.FAILED))],
         'expect': job(Job.NOT_TRIGGERED, builds=0),
        },
        # 10. Failed builds from current attempt count towards quota
        #     even if the build is ultimately successful.
        {'builds': [build(200, job(Job.FAILED,)),
                    build(300, job(Job.SUCCEEDED))],
         'expect': job(Job.SUCCEEDED, regular_quota, builds=1),
        },
        ##### Test prev_builds tracking. #####
        # 11. Three failures than a success in the same attempt keeps
        #     the failing three recorded.
        {'builds': [build(100, job(Job.FAILED)),
                    build(200, job(Job.FAILED)),
                    build(300, job(Job.TIMED_OUT)),
                    build(400, job(Job.SUCCEEDED))],
         'expect': job(Job.SUCCEEDED, quota=4, builds=1, prev_builds=3)
        },
        # 12. Four straight failures are all recorded in builds (and nothing
        #     recorded in prev_builds.)
        {'builds': [build(100, job(Job.FAILED)),
                    build(200, job(Job.FAILED)),
                    build(300, job(Job.FAILED)),
                    build(400, job(Job.FAILED))],
         'expect': job(Job.FAILED, quota=4, builds=4, prev_builds=0)
        },
        # 13. Only failures from current attempt are recorded in prev_builds.
        {'builds': [build(-200, job(Job.FAILED)),
                    build(-100, job(Job.FAILED)),
                    build(100, job(Job.FAILED)),
                    build(200, job(Job.SUCCEEDED))],
         'expect': job(Job.SUCCEEDED, quota=1, builds=1, prev_builds=1)
        },
    ]
    # Append custom error message to the standard one.
    self.longMessage = True
    for i, test in enumerate(tests):
      expect = test['expect']
      try:
        tested = tryjob_utils.job_from_builder_summary(
            test['builds'], mocks.gen_dt_after(0))
      except Exception as e:  # pragma: no cover
        self.fail('test %d raised an exception %s\n%s' %
                  (i, e, traceback.format_exc()))
      self.assertEqual(expect, tested, 'in test %d' % i)
      self.assertEqual(expect.builds, len(tested.builds), 'in test %d' % i)
      for build in tested.builds:
        self.assertTrue(
            'job_state' in build,
            'build is missing job_state in test %d: build=%r' % (i, build))
        self.assertEqual(expect.state, build['job_state'].state,
                         'in test %d' % i)
      if isinstance(expect.prev_builds, int):
        self.assertEqual(
            expect.prev_builds, len(tested.prev_builds), 'in test %d' % i)

  def test_get_child_builds(self):
    config = test_utils.make_try_job_config('''
        builders { name: "q/try/parent1" }
        builders { name: "q/try/parent2" }
        builders {
          name: "q/try/child1"
          triggered_by: "q/try/parent1"
        }
        builders {
          name: "q/try/child2"
          triggered_by: "q/try/parent1"
        }
        builders {
          name: "q/try/grandchild1"
          triggered_by: "q/try/child2"
        }
        builders {
          name: "q/try/grandchild2"
          triggered_by: "q/try/child2"
        }
        builders {
          name: "q/try/child3"
          triggered_by: "q/try/parent2"
        }
    ''')
    build = build_gen(config, 'q', 'try')
    parent1_build = build('parent1', 1, triggered_build_ids=[11, 21])

    tests = [
        # 0. No child builds.
        {'build': parent1_build,
         'results': {},
         'expect': {'child1': [], 'child2': []},
        },
        # 1. A matching child build is present.
        {'build': parent1_build,
         'results': {('luci.q.try', 'child1'): [build('child1', 11)]},
         'expect': {'child1': [build('child1', 11)], 'child2': []},
        },
        # 2. A non-matching child build is present.
        {'build': parent1_build,
         'results': {('luci.q.try', 'child1'): [build('child1', 22)]},
         'expect': {'child1': [], 'child2': []},
        },
        # 3. Go deeper.
        {'build': build('child2', 21, triggered_build_ids=[111]),
         'results': {
             ('luci.q.try', 'child2'): [build('child2', 21)],
             ('luci.q.try', 'grandchild1'): [build('grandchild1', 111)],
          },
         'expect': {
             'grandchild1': [build('grandchild1', 111)],
             'grandchild2': [],
         },
        },
        # 4. Multiple matching child builds.
        {'build': parent1_build,
         'results': {('luci.q.try', 'child1'): [
             build('child1', 11),
             build('child1', 21),
         ]},
         'expect': {
             'child1': [
                 build('child1', 11),
                 build('child1', 21),
             ],
             'child2': []
         },
        },
    ]
    req_build_set = tryjob_utils.RequiredBuildSet.from_verifier_config(
        config)
    for i, test in enumerate(tests):
      self.longMessage = True
      self.assertEqual(
          test['expect'],
          tryjob_utils.get_child_builds(
              test['build'], req_build_set, test['results']),
          '\nin test %d.' % i)

  def test_get_child_builds_on_real_buildbucket_results(self):
    # Load real v8 tryjob config from file.
    v8_try_job_config_file = os.path.join(
        os.path.dirname(os.path.abspath(__file__)),
        'test_data_v8_try_job_config.cfg')
    with open(v8_try_job_config_file) as f:
      req_build_set = tryjob_utils.RequiredBuildSet.from_verifier_config(
          test_utils.make_try_job_config(f.read()))

    # Load actual buildbucket response for
    # https://chromium-review.googlesource.com/c/461879/ from file.
    server_response_file = os.path.join(
        os.path.dirname(os.path.abspath(__file__)),
        'test_data_buildbucket_v8_968482_1.json')
    with open(server_response_file) as f:
      server_response = json.load(f)

    # Define mock attempt based on a real V8 CL
    # https://chromium-review.googlesource.com/c/461879/.
    mock_pending = gerrit_fakes.singular_attempt(
        number=968482, patchset=1,
        hostname='chromium-review.googlesource.com', project='v8/v8')

    # Mock leasing buildbucket service returning the loaded config.
    @contextlib.contextmanager
    def mock_lease(*_, **__):
      mock_service = mock.Mock()
      mock_service.search.return_value.execute.return_value = server_response
      yield mock_service

    # Retrieve buildbucket results.
    with mock.patch('infra_internal.services.cq.service_util.lease',
                    mock_lease):
      buildbucket = buildbucket_util.Buildbucket(
          'host', mocks.CREDENTIAL_FILE,
          tryjob_cancelator.Cancelator.fake(mocks.PROJECT_CONFIG))
      job_results, error = buildbucket.search(mock_pending, req_build_set)
      self.assertIsNone(error)

    self.assertEqual(
        tryjob_utils.get_child_builds(
            job_results[('luci.v8.try', 'v8_win_rel_ng')][0],
            req_build_set,
            job_results
        ),
        {
          'v8_win_rel_ng_triggered': job_results[(
              'luci.v8.try', 'v8_win_rel_ng_triggered')],
        }
    )

  def test_job_from_build_summary(self):
    def key(builder_name):
      return ('luci.q.try', builder_name)

    regular_quota = self.default_retry_config.failure_weight
    transient_quota = self.default_retry_config.transient_failure_weight

    succeeded = lambda n: Job(Job.SUCCEEDED, builds=n)
    failed_r = lambda n: Job(Job.FAILED, regular_quota, builds=n)
    failed_t = lambda n: Job(
        Job.FAILED, transient_quota, builds=n)
    attempt = lambda n: Job(Job.PENDING, builds=n)
    running = lambda n: Job(Job.RUNNING, builds=n)

    custom_retry_config = cq_pb2.Verifiers.Tryjob.RetryConfig()
    custom_retry_config.failure_weight = 2

    indent = {0: 0}
    orig_job_from_build_summary = tryjob_utils.job_from_build_summary
    def trace(build, *args, **kwargs):
      logging.info('%sjob_from_build_summary(%s)', ' '*indent[0],
                    build['builder'] if build else 'None')
      indent[0] += 2
      res = orig_job_from_build_summary(build, *args, **kwargs)
      indent[0] -= 2
      logging.info('%sjob_from_build_summary => %r, builds=[%s]', ' '*indent[0],
                   res, ', '.join(b['builder'] for b in res.builds))
      return res
    mock.patch(
      'infra_internal.services.cq.verification.tryjob_utils.'
      'job_from_build_summary',
      trace).start()

    triggered_bots = test_utils.make_try_job_config('''
        builders { name: "q/try/parent1" }
        builders { name: "q/try/parent2" }
        builders {
          name: "q/try/child1"
          triggered_by: "q/try/parent1"
        }
        builders {
          name: "q/try/child2"
          triggered_by: "q/try/parent1"
        }
        builders {
          name: "q/try/grandchild1"
          triggered_by: "q/try/child2"
        }
        builders {
          name: "q/try/grandchild2"
          triggered_by: "q/try/child2"
        }
        builders {
          name: "q/try/child3"
          triggered_by: "q/try/parent2"
        }
    ''')
    build = build_gen(triggered_bots, 'q', 'try')

    tests = [
        # 0. Single successful builder with no kids.
        {'build': build('root', 1, Job.SUCCEEDED),
         'expect': succeeded(1),
        },
        # 1. A matching child build succeeds.
        {'build': build('parent2', 1, Job.SUCCEEDED, triggered_build_ids=[11]),
         'results': {
           key('child3'): [build('child3', 11, Job.SUCCEEDED)]
         },
         'expect': succeeded(2),
        },
        # 2. A child build succeeds.
        {'parent_build_summary':
           build('parent2', 1, Job.SUCCEEDED, triggered_build_ids=[11]),
         'build': build('child3', 11, Job.SUCCEEDED),
         'expect': succeeded(1),
        },
        # 3. A succeeded child build from another parent.
        {'build': build('parent1', 1, Job.SUCCEEDED, triggered_build_ids=[11]),
         'results': {
           key('child0'): [build('child1', 11, Job.SUCCEEDED)]
         },
         'expect': running(1),
        },
        # 4. A failed child build from another parent.
        {'build': build('parent1', 1, Job.SUCCEEDED),
         'results': {
           key('child1'): [build('child1', 11, Job.FAILED)]
         },
         'expect': running(1),
        },
        # 5. One child build fails transiently, another succeeds.
        {'build': build('parent1', 1, Job.SUCCEEDED, 100,
                        triggered_build_ids=[11, 21]),
         'results': {
           key('child1'): [build('child1', 11, Job.SUCCEEDED, 200)],
           key('child2'): [build('child2', 21, Job.FAILED, 200,
                                 transient=True)],
         },
         'expect': failed_t(3),
        },
        # 6. Both child builds fail, normal + transient.
        {'build': build('parent1', 1, Job.SUCCEEDED, 100,
                        triggered_build_ids=[11, 21]),
         'results': {
           key('child1'): [build('child1', 11, Job.FAILED, 200)],
           key('child2'): [build('child2', 21, Job.FAILED, 300,
                                 transient=True)],
         },
         'expect': failed_r(3),
        },
        # 7. Both child builds fail transiently.
        {'build': build('parent1', 1, Job.SUCCEEDED, 100,
                        triggered_build_ids=[11, 21]),
         'results': {
           key('child1'): [build('child1', 11, Job.FAILED, 200,
                                 transient=True)],
           key('child2'): [build('child1', 21, Job.FAILED, 300,
                                 transient=True)],
         },
         'expect': failed_t(3),
        },
        # 8. One of the two child builds fails.
        {'build': build('parent1', 1, Job.SUCCEEDED, 100,
                        triggered_build_ids=[11]),
         'results': {
           key('child1'): [build('child1', 11, Job.FAILED, 200)]
         },
         'expect': failed_r(2),
        },
        # 9. Test has been deleted.
        {},
        # 10. Test has been deleted.
        # 11. Test has been deleted.
        {},
        # 12. We must go deeper.
        {'build': build('parent1', 1, Job.SUCCEEDED, triggered_build_ids=[11]),
         'results': {
           key('child2'): [build('child2', 11, Job.SUCCEEDED,
                                 triggered_build_ids=[111])],
           key('grandchild1'): [build('grandchild1', 111, Job.RUNNING)],
          },
         'expect': running(3),
        },
        # 13. A grandchild (of child2) has not started yet.
        {'build': build('parent1', 1, Job.SUCCEEDED, 100,
                        triggered_build_ids=[11, 21]),
         'results': {
           key('child1'): [build('child1', 11, Job.SUCCEEDED, 150)],
           key('child2'): [build('child2', 21, Job.SUCCEEDED, 200)],
         },
         'current_time': tryjob_utils._TRYJOB_STALE_TIMEOUT.seconds / 2,
         'expect': running(3),
        },
        # 14. Test has been deleted.
        {},
        # 15. Second grandchild build is missing.
        {'build': build('parent1', 1, Job.SUCCEEDED,
                        triggered_build_ids=[11, 21]),
         'results': {
           key('child1'): [build('child1', 11, Job.SUCCEEDED)],
           key('child2'): [build('child2', 21, Job.SUCCEEDED,
                                 triggered_build_ids=[121])],
           key('grandchild1'): [build('grandchild1', 121, Job.SUCCEEDED)],
          },
         'expect': running(4),
        },
        # 16. Second grandchild build failed.
        {'build': build('parent1', 1, Job.SUCCEEDED,
                        triggered_build_ids=[11, 21]),
         'results': {
           key('child1'): [build('child1', 11, Job.SUCCEEDED)],
           key('child2'): [build('child2', 21, Job.SUCCEEDED,
                                 triggered_build_ids=[121, 221])],
           key('grandchild1'): [build('grandchild1', 121, Job.SUCCEEDED)],
           key('grandchild2'): [build('grandchild2', 221, Job.FAILED)],
         },
         'expect': failed_r(5),
        },
        # 17. Mixed failures in child and grandchild.
        {'build': build('parent1', 1, Job.SUCCEEDED,
                        triggered_build_ids=[11, 21]),
         'results': {
           key('child1'): [build('child1', 11, Job.FAILED)],
           key('child2'): [build('child2', 21, Job.SUCCEEDED,
                                 triggered_build_ids=[121, 221])],
           key('grandchild1'): [build('grandchild1', 121, Job.SUCCEEDED)],
           key('grandchild2'): [build('grandchild2', 221, Job.FAILED,
                                      transient=True)],
          },
         'expect': failed_r(5),
        },
        # 18. Multiple transient failures in child and grandchild.
        {'build': build('parent1', 1, Job.SUCCEEDED,
                        triggered_build_ids=[11, 21]),
         'results': {
           key('child1'): [build('child1', 11, Job.FAILED, transient=True)],
           key('child2'): [build('child2', 21, Job.SUCCEEDED,
                                 triggered_build_ids=[121, 221])],
           key('grandchild1'): [build('grandchild1', 121, Job.SUCCEEDED)],
           key('grandchild2'): [build('grandchild2', 221, Job.FAILED,
                                      transient=True)],
          },
         'expect': failed_t(5),
        },
        # 19. A attempt parent, and a child from another parent.
        {'build': build('parent1', 1, Job.PENDING),
         'results': {
           key('child1'): [build('child1', 11, Job.FAILED)]
         },
         'expect': attempt(1),
        },
        # 20. Single builder, non-trivial job state.
        {'build': build('root', 1, Job.SUCCEEDED,
                        job_state=Job(state=Job.SUCCEEDED)),
         'expect': succeeded(0),
        },
        # 21. Exception (infra failure) is a transient failure.
        {'build': build('root', 1, Job.FAILED),
         'expect': failed_t(1),
        },
        ##### Test custom retry config #####
        # 22. A failed child build from another parent.
        {'build': build('parent1', 1, Job.SUCCEEDED),
         'results': {
           key('child1'): [build('child1', 1, Job.FAILED)]
         },
         'retry_config': custom_retry_config,
         'expect': running(1),
        },
        # 23. One child build fails transiently, another succeeds.
        {'build': build('parent1', 1, Job.SUCCEEDED, 100,
                        triggered_build_ids=[11, 21]),
         'results': {
           key('child1'): [build('child1', 11, Job.SUCCEEDED, 200)],
           key('child2'): [build('child2', 21, Job.FAILED, 200,
                                 transient=True)],
         },
         'retry_config': custom_retry_config,
         'expect': Job(
             Job.FAILED,
             custom_retry_config.transient_failure_weight,
             builds=3)
        },
        # 24. Both child builds fail, normal + transient.
        {'build': build('parent1', 1, Job.SUCCEEDED, 100,
                        triggered_build_ids=[11, 21]),
         'results': {
           key('child1'): [build('child1', 11, Job.FAILED, 200)],
           key('child2'): [build('child2', 21, Job.FAILED, 300,
                                 transient=True)],
         },
         'retry_config': custom_retry_config,
         'expect': Job(
             Job.FAILED,
             custom_retry_config.failure_weight,
             builds=3)
        },
        # 25. Both child builds fail transiently.
        {'build': build('parent1', 1, Job.SUCCEEDED, 100,
                        triggered_build_ids=[11, 21]),
         'results': {
           key('child1'): [build('child1', 11, Job.FAILED, 200,
                                 transient=True)],
           key('child2'): [build('child1', 21, Job.FAILED, 300,
                                 transient=True)],
         },
         'retry_config': custom_retry_config,
         'expect': Job(
             Job.FAILED,
             custom_retry_config.transient_failure_weight,
             builds=3)
        },
        # 26. One of the two child builds fails.
        {'build': build('parent1', 1, Job.SUCCEEDED, 100,
                        triggered_build_ids=[11]),
         'results': {
           key('child1'): [build('child1', 11, Job.FAILED, 200)]
         },
         'retry_config': custom_retry_config,
         'expect': Job(
             Job.FAILED,
             custom_retry_config.failure_weight,
             builds=2)
        },
        # 27. One of the two child builds times out in attempt.
        {'build': build('parent1', 1, Job.SUCCEEDED, 100,
                        triggered_build_ids=[11]),
         'results': {
           key('child1'): [build('child1', 11, Job.TIMED_OUT, 1)]
         },
         'retry_config': custom_retry_config,
         'expect': Job(
             Job.TIMED_OUT,
             custom_retry_config.timeout_weight,
             builds=2)
        },
        # 28. Second grandchild build failed.
        {'build': build('parent1', 1, Job.SUCCEEDED,
                        triggered_build_ids=[11, 21]),
         'results': {
           key('child1'): [build('child1', 11, Job.SUCCEEDED)],
           key('child2'): [build('child2', 21, Job.SUCCEEDED,
                           triggered_build_ids=[121, 221])],
           key('grandchild1'): [build('grandchild1', 121, Job.SUCCEEDED)],
           key('grandchild2'): [build('grandchild2', 221, Job.FAILED)],
         },
         'retry_config': custom_retry_config,
         'expect': Job(
             Job.FAILED,
             custom_retry_config.failure_weight,
             builds=5)
        },
        # 29. Infra failure is a failure that is transient.
        {'build': build('root', 1, Job.FAILED, transient=True),
         'retry_config': custom_retry_config,
         'expect': Job(
             Job.FAILED,
             custom_retry_config.transient_failure_weight,
             builds=1)
        },
    ]
    req_build_set = tryjob_utils.RequiredBuildSet.from_verifier_config(
        triggered_bots)
    # Append custom error message to the standard one.
    self.longMessage = True
    for i, test in enumerate(tests):
      if not test:
        logging.debug('skipping test #%d', i)
        continue
      logging.info('test #%d starts', i)
      try:
        test_result = tryjob_utils.job_from_build_summary(
            test['build'], test.get('results', {}), req_build_set,
            mocks.gen_dt_after(test.get('current_time', 0)),
            test.get('retry_config', self.default_retry_config),
            failure_hashes_per_builder={},
            parent_build_summary=test.get('parent_build_summary'))
      except Exception as e:  # pragma: no cover
        self.fail('Caught exception for test %d: %s\n%s' %
                  (i, e, traceback.format_exc()))
      self.maxDiff = None
      self.assertEqual(test['expect'], test_result, '\nin test %d.' % i)
      self.assertEqual(
          test['expect'].builds, len(test_result.builds),
          '\nin test %d.\nbuilds=%r' % (i, test_result.builds))

  def test_summarize_all_builds(self):
    def key(builder_name):
      return ('luci.q.try', builder_name)

    regular_quota = self.default_retry_config.failure_weight
    transient_quota = self.default_retry_config.transient_failure_weight
    timeout_quota = self.default_retry_config.timeout_weight

    succeeded = lambda n: Job(Job.SUCCEEDED, builds=n)
    failed_r = lambda n: Job(
        Job.FAILED, regular_quota * n, builds=n)
    failed_t = lambda n: Job(
        Job.FAILED, transient_quota * n, builds=n)
    running = lambda n: Job(Job.RUNNING, builds=n)
    not_triggered = lambda n: Job(Job.NOT_TRIGGERED, builds=n)

    triggered_bots = test_utils.make_try_job_config('''
        builders { name: "q/try/root" }
        builders {
          name:          "q/try/legacy"
          equivalent_to {
            name:        "p/try/future"
            percentage:  100
          }
        }
        builders { name: "q/try/parent1" }
        builders { name: "q/try/parent2" }
        builders {
          name:          "q/try/child1"
          triggered_by:  "q/try/parent1"
        }
        builders {
          name:          "q/try/child2"
          triggered_by:  "q/try/parent1"
        }
        builders {
          name:          "q/try/grandchild1"
          triggered_by:  "q/try/child2"
        }
        builders {
          name:          "q/try/grandchild2"
          triggered_by:  "q/try/child2"
        }
        builders {
          name:          "q/try/child3"
          triggered_by:  "q/try/parent2"
        }
    ''')
    build = build_gen(triggered_bots, 'q', 'try')

    # Most of these tests are the same as for job_from_build_summary.  Don't
    # repeat, just test that job_from_build_summary and builder_summary play
    # together nicely.
    tests = [
        # 0. No jobs.
        {'results': {},
         'expect': {},
        },
        # 1. Single successful builder with no kids.
        {'results': {
          key('root'): [build('root', 1, Job.SUCCEEDED)]},
         'expect': {key('root'): succeeded(1)},
        },
        # 2. A matching child build succeeds.
        {'results': {
          key('parent2'): [build('parent2', 1, Job.SUCCEEDED,
                                 triggered_build_ids=[11])],
          key('child3'): [build('child3', 11, Job.SUCCEEDED)]},
         'expect': {key('parent2'): succeeded(2),
                    key('child3'): succeeded(1)},
        },
        # 3. A succeeded child build from another parent.
        {'results': {
          key('parent1'): [build('parent1', 1, Job.SUCCEEDED)],
          key('child1'): [build('child1', 11, Job.SUCCEEDED)]
         },
         'expect': {key('parent1'): running(1),
                    key('child1'): succeeded(1)},
        },
        # 4. We must go deeper.
        {'results': {
           key('parent1'): [build('parent1', 1, Job.SUCCEEDED,
                                 triggered_build_ids=[11])],
           key('child2'): [build('child2', 11, Job.SUCCEEDED,
                                 triggered_build_ids=[111])],
           key('grandchild1'): [build('grandchild1', 111, Job.RUNNING)],
         },
         'expect': {
           key('parent1'): running(3),
           key('child2'): running(2),
           key('grandchild1'): running(1),
         },
        },
        # 5. Stale successful builds are ignored and re-run. One old job.
        {'results': {
             key('root'): [
                 build('root', 1, Job.SUCCEEDED,
                       -(5+tryjob_utils._TRYJOB_STALE_TIMEOUT.total_seconds())),
             ]
         },
         'expect': {key('root'): not_triggered(0)},
        },
        # 6. Stale successful builds are ignored and re-run. One old
        # and one new job.
        {'results': {
             key('root'): [
                 build('root', 1, Job.SUCCEEDED,
                       -tryjob_utils._TRYJOB_STALE_TIMEOUT.total_seconds()),
                 build('root', 1, Job.SUCCEEDED)
             ]
         },
         'expect': {key('root'): succeeded(1)},
        },
        # 7. Different failure hashes are a transient failure.
        {'results': {
             key('root'): [
                 build('root', 1, Job.FAILED, 200, failure_hash=str(index))
                 for index in xrange(
                     tryjob_utils.TRANSIENT_FAILURE_HASH_THRESHOLD + 1)
             ],
         },
         'expect': {key('root'): failed_t(
             tryjob_utils.TRANSIENT_FAILURE_HASH_THRESHOLD + 1)},
        },
        # 8. Same failure hashes are a real failure.
        {'results': {
             key('root'): [
                 build('root', 1, Job.FAILED, 200, failure_hash='foo')
                 for index in xrange(
                     tryjob_utils.TRANSIENT_FAILURE_HASH_THRESHOLD + 1)
             ],
         },
         'expect': {key('root'): failed_r(
             tryjob_utils.TRANSIENT_FAILURE_HASH_THRESHOLD + 1)},
        },
        # 9. Different failure hashes are a transient failure (child builds).
        {'results': {
           key('parent1'): [
             build('parent1', 1, Job.SUCCEEDED, 200,
                   triggered_build_ids=[100 * index + 1])
             for index in xrange(
                 tryjob_utils.TRANSIENT_FAILURE_HASH_THRESHOLD + 1)
           ],
           key('child1'): [
             build('child1', 100 * index + 1, Job.FAILED, 200,
                   failure_hash=str(index))
             for index in xrange(
                 tryjob_utils.TRANSIENT_FAILURE_HASH_THRESHOLD + 1)
           ],
         },
         'expect': {
             key('parent1'): Job(
                 Job.FAILED,
                 (transient_quota *
                  (tryjob_utils.TRANSIENT_FAILURE_HASH_THRESHOLD + 1)),
                 builds=(
                  2 * (tryjob_utils.TRANSIENT_FAILURE_HASH_THRESHOLD + 1))),
             key('child1'): Job(
                 Job.FAILED,
                 (transient_quota *
                  (tryjob_utils.TRANSIENT_FAILURE_HASH_THRESHOLD + 1)),
                 builds=(
                  (tryjob_utils.TRANSIENT_FAILURE_HASH_THRESHOLD + 1))),
         },
        },
        # 10. Same failure hashes are a real failure (child builds).
        {'results': {
           key('parent1'): [
             build('parent1', 1, Job.SUCCEEDED, 200,
                   triggered_build_ids=[100 * index + 1])
             for index in xrange(
                 tryjob_utils.TRANSIENT_FAILURE_HASH_THRESHOLD + 1)
           ],
           key('child1'): [
             build('child1', 100 * index + 1, Job.FAILED, 200,
                   failure_hash='foo')
             for index in xrange(
                 tryjob_utils.TRANSIENT_FAILURE_HASH_THRESHOLD + 1)
           ],
         },
         'expect': {
             key('parent1'): Job(
                 Job.FAILED,
                 (regular_quota *
                  (tryjob_utils.TRANSIENT_FAILURE_HASH_THRESHOLD + 1)),
                 builds=(
                  2 * (tryjob_utils.TRANSIENT_FAILURE_HASH_THRESHOLD + 1))),
             key('child1'): Job(
                 Job.FAILED,
                 (regular_quota *
                  (tryjob_utils.TRANSIENT_FAILURE_HASH_THRESHOLD + 1)),
                 builds=(
                  (tryjob_utils.TRANSIENT_FAILURE_HASH_THRESHOLD + 1))),
         },
        },
        # 11. When a build times out failures still contribute to quota.
        {'results': {
             key('root'): [
                 build('root', 1, Job.TIMED_OUT, 1),
                 build('root', 2, Job.FAILED, 200),
                 build('root', 3, Job.FAILED, 200),
                 build('root', 4, Job.FAILED, 200),
             ],
         },
         'expect': {
             key('root'): Job(
                 Job.TIMED_OUT,
                 quota=(3*regular_quota + timeout_quota),
                 builds=4)
         },
        },
        # 12. Also, quota is counted once per two equivalent builders.
        #     See also test 11 above.
        {'results': {
             ('luci.q.try', 'legacy'): [
                 build('legacy', 1, Job.FAILED, 200),
                 build('future', 2, Job.FAILED, 200),
             ],
             ('luci.p.try', 'future'): [
                 build('future', 3, Job.TIMED_OUT, 1),
                 build('future', 4, Job.FAILED, 200),
             ],
         },
         'expect': {
             ('luci.p.try', 'future'): Job(
                 Job.TIMED_OUT,
                 quota=(3*regular_quota + timeout_quota),
                 builds=4)
          }
        },
        # 13. For selected builder, consider also builds of its equivalent.
        {'results': {
             ('luci.q.try', 'legacy'): [
                 build('legacy', 1, Job.SUCCEEDED, 200),
             ],
         },
         'expect': {
             ('luci.p.try', 'future'): succeeded(1),
          }
        },
    ]
    # Append custom error message to the standard one.
    self.longMessage = True
    req_build_set = tryjob_utils.RequiredBuildSet.from_verifier_config(
        triggered_bots,
        choose_equivalent_builder=lambda _, bbot, luci: luci)
    for i, test in enumerate(tests):
      try:
        test_result = tryjob_utils.summarize_all_builds(
            test['results'], req_build_set, mocks.gen_dt_after(0),
            mocks.gen_dt_after(test.get('current_time', 0)),
            self.default_retry_config)
      except Exception as e:  # pragma: no cover
        self.fail('Caught exception for test %d: %s\n%s' %
                  (i, e, traceback.format_exc()))
      self.maxDiff = None
      self.assertEqual(test['expect'], test_result, '\nin test %d.' % i)
      for k in test['expect']:
        self.assertEqual(
            test['expect'][k].builds, len(test_result[k].builds),
            '\nin test %d. builds=%r' % (i, test_result[k].builds))


class JobTest(unittest.TestCase):
  def test_comparison(self):
    """Tests __eq__ and __ne__ magic methods of Job class.

    Defining just __eq__  (i.e. ==) isn't sufficient in Python to have
    automatically "!=" operator. Hence, testing should for both equality and
    inequality explicitly.
    """
    not_triggered = tryjob_utils.Job()
    # These tests explicitly test assertEqual(x, y) and directly (x == y)
    # to be independent of assertEqual implementation.
    self.assertEqual(
        not_triggered,
        tryjob_utils.Job(state=tryjob_utils.Job.States.NOT_TRIGGERED))
    self.assertTrue(
        not_triggered ==
        tryjob_utils.Job(state=tryjob_utils.Job.States.NOT_TRIGGERED))
    # These tests explicitly test assertNotEqual(x, y) and directly (x != y)
    # to be independent of assertNotEqual implementation.
    running = tryjob_utils.Job(state=tryjob_utils.Job.States.RUNNING)
    self.assertNotEqual(not_triggered, running)
    self.assertTrue(not_triggered != running)
    self.assertFalse(not_triggered == running)
    self.assertFalse(running != running)

  def test_build_ids(self):
    j = tryjob_utils.Job(
        builds=[{'build_id': 123}],
        prev_builds=[{'build_id': 111}, {'build_id': 100}])
    self.assertEqual(j.get_build_ids_set(), frozenset([123]))
    self.assertEqual(j.get_prev_build_ids_set(), frozenset([100, 111]))


class RequiredBuildTest(unittest.TestCase):
  def test(self):
    builder = tryjob_utils.RequiredBuild('luci.q.try', 'builder')
    aliased = tryjob_utils.RequiredBuild('luci.q.try', 'builder')
    self.assertEqual(builder, aliased)

    tester = tryjob_utils.RequiredBuild('luci.q.try', 'test', builder)
    self.assertEqual(tester.triggered_by, builder)
    self.assertEqual(
        tester, tryjob_utils.RequiredBuild('luci.q.try', 'test', aliased))

    name_is_not_enough = tryjob_utils.RequiredBuild('luci.q.try', 'presubmit')
    self.assertFalse(name_is_not_enough.disable_reuse)

    presubmit = tryjob_utils.RequiredBuild(
        'luci.q.try', 'presubmit', disable_reuse=True)
    self.assertTrue(presubmit.disable_reuse)
    self.assertFalse(builder.disable_reuse)
    self.assertFalse(tester.disable_reuse)

    presubmit_with_equi = presubmit.with_eq(
        tryjob_utils.RequiredBuild('luci.p.try', 'presubmit'))
    self.assertTrue(presubmit_with_equi.disable_reuse)

    self.assertEqual(str(builder), 'RequiredBuild(luci.q.try, builder)')
    self.assertEqual(str(tester), 'RequiredBuild(luci.q.try, test, builder)')
    self.assertEqual(
        str(presubmit_with_equi),
        ('RequiredBuild(luci.q.try, presubmit, '
         'eq2=RequiredBuild(luci.p.try, presubmit))'))

    self.assertEqual(
        tryjob_utils.RequiredBuild.format_many([
          builder,
          tester,
          tryjob_utils.RequiredBuild('luci.p.try', 'presubmit'),
        ]),
        'luci.p.try: [presubmit], luci.q.try: [builder, test/builder]')
    self.assertEqual(
        tryjob_utils.RequiredBuild.format_many([builder, tester, presubmit],
                                                label='bots'),
        '3 bots {luci.q.try: [builder, presubmit, test/builder]}')


class RequiredBuildSetTest(unittest.TestCase):
  def setUp(self):
    self.rb_compiler = tryjob_utils.RequiredBuild('luci.q.try', 'compiler')
    self.rb_tester = tryjob_utils.RequiredBuild('luci.q.try', 'tester',
                                                 self.rb_compiler)
    self.rb_presubmit_other = tryjob_utils.RequiredBuild(
        'luci.z.try', 'presubmit')
    self.rb_presubmit_luci = tryjob_utils.RequiredBuild(
        'luci.p.try', 'presubmit')

  def test_empty(self):
    empty = tryjob_utils.RequiredBuildSet()
    self.assertFalse(empty)
    self.assertEqual([], empty.get_bucket_names())
    self.assertEqual(frozenset(), empty.get_directly_triggerable())
    self.assertEqual(frozenset(), empty.get_indirectly_triggered())
    self.assertEqual(empty, empty.reduce_to_unsatisfied([]))
    self.assertEqual(0, len(empty))
    self.assertNotIn(self.rb_tester, empty)
    self.assertEqual('RequiredBuildSet(0 builds {})', repr(empty))

  def test_basic(self):
    empty = tryjob_utils.RequiredBuildSet()
    rbs3 = tryjob_utils.RequiredBuildSet(
        [self.rb_compiler, self.rb_tester, self.rb_presubmit_luci])
    self.assertTrue(rbs3)
    self.assertEqual(3, len(rbs3))
    self.assertEqual(['luci.p.try', 'luci.q.try'], rbs3.get_bucket_names())
    self.assertEqual(frozenset([self.rb_compiler, self.rb_presubmit_luci]),
                     rbs3.get_directly_triggerable())
    self.assertEqual(frozenset([self.rb_tester]),
                     rbs3.get_indirectly_triggered())
    self.assertEqual(empty, rbs3.reduce_to_unsatisfied(rbs3))
    self.assertEqual(rbs3, rbs3.reduce_to_unsatisfied([]))
    for rb in rbs3:  # test iteration.
      self.assertIn(rb, rbs3)  # test __contains__ operator.
    self.assertEqual(
        'RequiredBuildSet(3 builds {luci.p.try: [presubmit], luci.q.try: '
        '[compiler, tester/compiler]})', repr(rbs3))

  def test_search(self):
    empty = tryjob_utils.RequiredBuildSet()
    rbs3 = tryjob_utils.RequiredBuildSet(
        [self.rb_compiler, self.rb_tester, self.rb_presubmit_luci])
    self.assertIsNone(empty.search('any', 'any'))
    self.assertEqual(
        self.rb_presubmit_luci, rbs3.search('luci.p.try', 'presubmit'))
    self.assertEqual(self.rb_tester, rbs3.search('luci.q.try', 'tester'))
    self.assertIn(('luci.p.try', 'presubmit'), rbs3)
    self.assertNotIn(('luci.q.try', 'presubmit'), rbs3)

  def test_equals(self):
    two = tryjob_utils.RequiredBuildSet([self.rb_compiler, self.rb_tester])
    self.assertFalse(two == tryjob_utils.RequiredBuildSet())
    self.assertFalse(two == object())
    self.assertFalse(tryjob_utils.RequiredBuildSet() == object())

  def test_from_builds_map(self):
    rbs1 = tryjob_utils.RequiredBuildSet.from_builds_map({
      'luci.q.try': ['compiler', 'can-be-triggered-by'],
      'luci.p.try': ['presubmit']
    })
    rbs2 = tryjob_utils.RequiredBuildSet.from_verifier_config(
        test_utils.make_try_job_config("""
              builders { name: "q/try/compiler" }
              builders { name: "q/try/can-be-triggered-by"}
              builders { name: "p/try/presubmit"}
        """))
    self.assertEqual(rbs1, rbs2)

  # Helpers to remove test verbosity.
  from_verifier_config = tryjob_utils.RequiredBuildSet.from_verifier_config

  @staticmethod
  def from_verifier_config_equi(cfg, choose_equivalent_builder):
    return tryjob_utils.RequiredBuildSet.from_verifier_config(
        cfg, choose_equivalent_builder=choose_equivalent_builder)

  def test_from_verifier_config_basic(self):
    rbs = self.from_verifier_config(test_utils.make_try_job_config("""
        builders { name: "q/try/compiler" }
        builders { name: "q/try/tester" triggered_by: "q/try/compiler"}
        builders { name: "p/try/presubmit"}
    """))
    self.assertEqual(rbs, tryjob_utils.RequiredBuildSet(
        [self.rb_compiler, self.rb_tester, self.rb_presubmit_luci]))

  def test_from_verifier_config_bad_triggered_by(self):
    # TODO(tandrii): s/AssertionError/<Proper>ExceptionClass
    with self.assertRaises(AssertionError) as ar:
      self.from_verifier_config(test_utils.make_try_job_config("""
          builders { name: "p/try/A" triggered_by: "p/try/B"}
          builders { name: "p/try/B" triggered_by: "p/try/C"}
          builders { name: "p/try/C" triggered_by: "p/try/A"}
          builders { name: "p/try/M"}
          builders { name: "p/try/Z" triggered_by: "p/try/Y"}
      """))
    self.assertEqual(
        ar.exception.message,
        ('Bad config: unsatisfiable triggered_by builders: '
         '[p/try/A, p/try/B, p/try/C, p/try/Z]'))

  def test_from_verifier_config_equivalent_basic(self):
    equi_config = test_utils.make_try_job_config("""
        builders {
          name: "p/try/presubmit"
          equivalent_to {
            name: "z/try/presubmit"
          }
        }
    """)
    chooser = mock.Mock(return_value=self.rb_tester)
    with self.assertRaises(AssertionError):
      self.from_verifier_config_equi(equi_config, chooser)
    chooser.assert_called_once_with(
        equi_config.builders[0].equivalent_to,
        self.rb_presubmit_luci, self.rb_presubmit_other)

    chooser = mock.Mock(return_value=self.rb_presubmit_other)
    self.assertEqual(
        list(self.from_verifier_config_equi(equi_config, chooser)),
        [self.rb_presubmit_other.with_eq(self.rb_presubmit_luci)])

    chooser = mock.Mock(return_value=self.rb_presubmit_luci)
    self.assertEqual(
        list(self.from_verifier_config_equi(equi_config, chooser)),
        [self.rb_presubmit_luci.with_eq(self.rb_presubmit_other)])

  def test_from_verifier_config_very_complex(self):
    config = test_utils.make_try_job_config("""
          builders { name: "p/try/compiler" disable_reuse: true }
          builders { name: "p/try/tester" triggered_by: "p/try/compiler" }
          builders {
            name: "p/try/presubmit"
            disable_reuse: true
            equivalent_to {
              name: "z/try/presubmit"
            }
          }
          builders { name: "p/try/under" location_regexp: "under/.*" }
          builders { name: "p/try/over" location_regexp: "over/.*" }
    """)
    rbs = self.from_verifier_config(
        config, ['under/readme.md'],
        choose_equivalent_builder=lambda _, __, equi: equi)

    compiler = tryjob_utils.RequiredBuild(
        'luci.p.try', 'compiler', disable_reuse=True)
    tester = tryjob_utils.RequiredBuild(
        'luci.p.try', 'tester', triggered_by=compiler)
    presubmit = tryjob_utils.RequiredBuild(
        'luci.p.try', 'presubmit', disable_reuse=True)
    z_presubmit = tryjob_utils.RequiredBuild(
        'luci.z.try', 'presubmit', disable_reuse=True, equivalent_to=presubmit)

    self.assertEquals(sorted(rbs), sorted([
        compiler,
        tester,
        tryjob_utils.RequiredBuild('luci.p.try', 'under'),
        z_presubmit]))

  def test_from_verifier_config_equivalent_triggered_by_chained(self):
    equi_config = test_utils.make_try_job_config("""
        builders {
          name: "p/try/compiler"
          equivalent_to {
            name: "q/try/old-compiler"
          }
        }
        builders { name: "p/try/tester" triggered_by: "p/try/compiler"}
    """)
    # TODO(tandrii): s/AssertionError/<Proper>ExceptionClass
    with self.assertRaises(AssertionError) as ar:
      self.from_verifier_config_equi(equi_config, lambda _, __, equi: equi)
    self.assertEqual(
        ar.exception.message,
        'Bad config: unsatisfiable triggered_by builders: [p/try/tester]')

  def test_from_verifier_config_equivalent_and_triggered(self):
    equi_config = test_utils.make_try_job_config("""
        builders {
          name: "p/try/compiler"
          triggered_by: "p/try/miracle"
          equivalent_to {
            name: "q/try/old-compiler"
          }
        }
    """)
    choose_equivalent_builder = lambda _, __, equi: equi
    with self.assertRaises(AssertionError):
      tryjob_utils.RequiredBuildSet.from_verifier_config(
          equi_config, choose_equivalent_builder)

  def test_from_verifier_config_equi_alias(self):
    equi_config = test_utils.make_try_job_config("""
        builders {name: "q/try/aliased"}
        builders {
          name: "q/try/main"
          equivalent_to {
            name: "q/try/aliased"
          }
        }
    """)
    with self.assertRaises(AssertionError) as ar:
      self.from_verifier_config_equi(equi_config,lambda _, __, aliased: aliased)
    self.assertRegexpMatches(
        ar.exception.message,
        'Aliased builders RequiredBuild\(luci.q.try, aliased')

  def test_from_verifier_config_path_regexp_basic(self):
    rbs = self.from_verifier_config(test_utils.make_try_job_config("""
        builders {
          name: "q/try/compiler"
          location_regexp: ".*\\.txt"
        }
        builders {
          name: "q/try/presubmit"
          location_regexp: "root/some\\.txt"
        }
    """), locations=['https://gerrit.url/project/+/some.txt'])
    self.assertEqual(rbs, tryjob_utils.RequiredBuildSet([self.rb_compiler]))

  def test_from_verifier_config_path_regexp_merge_commit(self):
    # When CL is a 1 Gerrit merge commit and has no other dependencies,
    # Gerrit says filediff is []. See also crbug/1006534.
    rbs = self.from_verifier_config(test_utils.make_try_job_config("""
        builders {
          name: "q/try/compiler"
          location_regexp: ".*\\.txt"
        }
    """), locations=[])
    self.assertEqual(rbs, tryjob_utils.RequiredBuildSet([self.rb_compiler]))

  def test_from_verifier_config_experiment(self):
    config = test_utils.make_try_job_config("""
          builders {name: "p/try/E" experiment_percentage: 100}
          builders {name: "p/try/F" experiment_percentage: 1}
    """)
    rbs = self.from_verifier_config(config, should_experiment=lambda _: True)
    self.assertEqual(sorted(rb.builder_name for rb in rbs), ['E', 'F'])

  def test_from_verifier_config_experiment_aliases(self):
    config = test_utils.make_try_job_config("""
        builders {name: "p/try/E" experiment_percentage: 100}
        builders {name: "p/try/F" experiment_percentage: 1}
        builders {name: "p/try/E"}
    """)
    with self.assertRaises(AssertionError) as ar:
      self.from_verifier_config(
          config,
          should_experiment=lambda _: True,
          choose_equivalent_builder=lambda _, __, aliased: aliased)
    self.assertEqual(
        ar.exception.message, 'Bad config: aliased [luci.p.try: [E]]')

  def test_from_verifier_config_experiment_aliases_equi(self):
    config = test_utils.make_try_job_config("""
          builders {name: "p/try/E" experiment_percentage: 100}
          builders {name: "p/try/F" experiment_percentage: 1}
          builders {
            name: "p/try/main"
            equivalent_to {name: "p/try/E" }
          }
    """)
    with self.assertRaises(AssertionError) as ar:
      self.from_verifier_config(
          config,
          should_experiment=lambda _: True,
          choose_equivalent_builder=lambda _, __, aliased: aliased)
    self.assertRegexpMatches(ar.exception.message,
                             'Aliased builders RequiredBuild\(luci\.p\.try, E')

  def test_from_verifier_config_owner_whitelist_group(self):
    def _is_owned_by(group):
      return group == "dogfooders"

    rbs = self.from_verifier_config(test_utils.make_try_job_config("""
        builders {
          name: "q/try/compiler"
          owner_whitelist_group: "dogfooders"
        }
        builders {
          name: "q/try/presubmit"
          owner_whitelist_group: "googlers"
        }
    """), is_owner_in_group=_is_owned_by)
    self.assertEqual(rbs, tryjob_utils.RequiredBuildSet([self.rb_compiler]))

  def test_from_verifier_config_experiment_aliases_path_regexp(self):
    config = test_utils.make_try_job_config("""
        builders {name: "p/try/E" experiment_percentage: 100}
        builders {name: "p/try/E" location_regexp: ".*"}
        builders {name: "p/try/D" location_regexp: ".*"}
    """)
    with self.assertRaises(AssertionError) as ar:
      self.from_verifier_config(
          config, locations=['any.txt'], should_experiment=lambda _: True)
    self.assertEqual(
        ar.exception.message, 'Bad config: aliased [luci.p.try: [E]]')


class RequirementTest(unittest.TestCase):
  def setUp(self):
    self.rb_compiler = tryjob_utils.RequiredBuild('luci.q.try', 'compiler')
    self.rb_tester = tryjob_utils.RequiredBuild('luci.q.try', 'tester',
                                                 self.rb_compiler)
    self.rb_presubmit = tryjob_utils.RequiredBuild(
        'luci.p.try', 'presubmit', disable_reuse=True)
    self.rb_custom = tryjob_utils.RequiredBuild('luci.p.try', 'custom')

  def test_empty(self):
    empty = tryjob_utils.Requirement()
    self.assertFalse(empty)
    self.assertFalse(empty.is_no_try)
    self.assertFalse(empty.is_no_presubmit)
    self.assertEqual('Requirement(custom=False, no_try=False, '
                     'no_presubmit=False, <no builds required>)',
                     repr(empty))

  def test_basic(self):
    req = tryjob_utils.Requirement(
        set([self.rb_compiler, self.rb_tester, self.rb_presubmit]),
        set([self.rb_compiler, self.rb_custom]))
    self.assertTrue(req)
    self.assertTrue(req.is_custom)
    self.assertEqual(frozenset([self.rb_custom]), req.get_additional_builds())
    self.assertEqual(
        'Requirement(custom=True, no_try=False, no_presubmit=False, 4 builds '
        '{luci.p.try: [custom, presubmit], '
        'luci.q.try: [compiler, tester/compiler]})',
        repr(req))

  def test_no_try(self):
    req = tryjob_utils.Requirement(
        set([self.rb_compiler, self.rb_tester, self.rb_presubmit]),
        set([self.rb_compiler, self.rb_custom]), is_no_try=True)
    # Because all custom bots are trybots and hence ignored.
    self.assertFalse(req.is_custom)
    self.assertTrue(req.is_no_try)
    self.assertFalse(req.is_no_presubmit)
    self.assertEqual([self.rb_presubmit], list(req))

  def test_no_presubmit(self):
    req = tryjob_utils.Requirement(
        set([self.rb_compiler, self.rb_tester, self.rb_presubmit]),
        set([self.rb_compiler, self.rb_custom]), is_no_presubmit=True)
    self.assertTrue(req.is_custom)
    self.assertFalse(req.is_no_try)
    self.assertTrue(req.is_no_presubmit)
    self.assertEqual(sorted(req),
                     sorted([self.rb_custom, self.rb_compiler, self.rb_tester]))

  def test_no_try_no_presubmit(self):
    req = tryjob_utils.Requirement(
        set([self.rb_compiler, self.rb_tester, self.rb_presubmit]),
        set([self.rb_compiler, self.rb_custom]),
        is_no_presubmit=True, is_no_try=True)
    self.assertFalse(req.is_custom)
    self.assertTrue(req.is_no_try)
    self.assertTrue(req.is_no_presubmit)
    self.assertFalse(req)

  def test_custom_with_aliasing(self):
    bbot = tryjob_utils.RequiredBuild('bbot', 'main')
    luci = tryjob_utils.RequiredBuild('luci', 'main')
    req1 = tryjob_utils.Requirement([luci.with_eq(bbot)], custom=[bbot])
    req2 = tryjob_utils.Requirement([luci.with_eq(bbot)], custom=[luci])

    self.assertEqual(list(req1), [luci.with_eq(bbot)])
    self.assertFalse(req1.is_custom)
    self.assertEqual(req1, req2)
