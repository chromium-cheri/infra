# Copyright (c) 2011 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Unit tests for buildbucket_util.py."""

import itertools
import json
import logging
import os
import threading
import unittest

import httplib2
import mock

import googleapiclient.errors
from testing_support import auto_stub

from infra_internal.services.cq import buildbucket_util
from infra_internal.services.cq import service_util
from infra_internal.services.cq import tryjob_cancelator
from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.test import gerrit_fakes
from infra_internal.services.cq.test import mocks
from infra_internal.services.cq.verification import tryjob_utils


class BuildbucketUtilTest(unittest.TestCase):
  def test_raise_if_response_error(self):
    attempt = gerrit_fakes.singular_attempt(number=1, patchset=1)
    response = {'result': 'blah'}
    self.assertIsNone(buildbucket_util._raise_if_response_error(
        response, 'put', attempt))

    with self.assertRaises(buildbucket_util.BuildbucketError):
      response_json = json.dumps({
          'result': 'blah',
          'error': {'reason': 'no reason', 'message': 'this is it'}
      })
      buildbucket_util._raise_if_response_error_json(response_json, 'cancel',
                                                     attempt)

    with self.assertRaises(buildbucket_util.BuildbucketConfigError) as cm:
      response = {'error': {
        'message': 'user cq@g.c.e cannot add builds to bucket just.reader'
      }}
      buildbucket_util._raise_if_response_error(response, 'put', attempt)
    self.assertEqual(cm.exception.bucket_name, 'just.reader')

    with self.assertRaises(buildbucket_util.BuildbucketConfigError) as cm:
      response = {'error': {
        'message': 'User cq@g.c.e cannot access bucket wrong.name'
      }}
      buildbucket_util._raise_if_response_error(response, 'put', attempt)
    self.assertEqual(cm.exception.bucket_name, 'wrong.name')

    with self.assertRaises(buildbucket_util.BuildbucketConfigError) as cm:
      response = {'error': {
        'reason': 'BUILDER_NOT_FOUND',
        'message': ("Builder u'fuchsia_arm64_cast_audio' is not found "
                    "in bucket u'chromium/try'"),
      }}
      buildbucket_util._raise_if_response_error(response, 'put', attempt)
    self.assertEqual(cm.exception.bucket_name, 'chromium/try')

    with self.assertRaises(buildbucket_util.BuildbucketConfigError) as cm:
      response = {'error': {
        'message': (
          'Auth error while calling swarming on behalf of user:cq@g.c.e: '
          'Failed to call https://swarming.host/some.api: HTTP 403')
      }}
      buildbucket_util._raise_if_response_error(response, 'put', attempt)
    self.assertIsNone(cm.exception.bucket_name)
    self.assertIn(response['error']['message'], cm.exception.message)

  def test_set_job_result(self):
    # TODO(tandrii): replace with smaller tests druing bb v2 migration.
    bucket_result = {}
    job_result = {}

    bucket_result['status'] = 'SCHEDULED'
    buildbucket_util._set_job_result(job_result, bucket_result)
    self.assertEqual(job_result['state'], tryjob_utils.Job.PENDING)

    bucket_result['status'] = 'STARTED'
    buildbucket_util._set_job_result(job_result, bucket_result)
    self.assertEqual(job_result['state'], tryjob_utils.Job.RUNNING)

    bucket_result['status'] = 'COMPLETED'
    bucket_result['result'] = 'SUCCESS'
    buildbucket_util._set_job_result(job_result, bucket_result)
    self.assertEqual(job_result['state'], tryjob_utils.Job.SUCCEEDED)

    bucket_result['result'] = 'CANCELED'
    bucket_result['cancelation_reason'] = 'TIMEOUT'
    buildbucket_util._set_job_result(job_result, bucket_result)
    self.assertEqual(job_result['state'], tryjob_utils.Job.TIMED_OUT)

    bucket_result['cancelation_reason'] = 'CANCELED_EXPLICITLY'
    buildbucket_util._set_job_result(job_result, bucket_result)
    self.assertEqual(job_result['state'], tryjob_utils.Job.FAILED)

    bucket_result['cancelation_reason'] = 'NEW_CANCEL_REASON'
    with self.assertRaises(ValueError):
      buildbucket_util._set_job_result(job_result, bucket_result)

    bucket_result['result'] = 'FAILURE'
    bucket_result['failure_reason'] = 'ANYTHING'
    buildbucket_util._set_job_result(job_result, bucket_result)
    self.assertEqual(job_result['state'], tryjob_utils.Job.FAILED)

    bucket_result['failure_reason'] = 'BUILDBUCKET_FAILURE'
    buildbucket_util._set_job_result(job_result, bucket_result)
    self.assertEqual(job_result['build_properties']['failure_type'],
                     tryjob_utils.TRANSIENT_FAILURE)

    bucket_result['result'] = 'NEW_RESULT'
    with self.assertRaises(ValueError):
      buildbucket_util._set_job_result(job_result, bucket_result)

    bucket_result['status'] = 'NEW_STATUS'
    with self.assertRaises(ValueError):
      buildbucket_util._set_job_result(job_result, bucket_result)

  def test_set_job_result_custom_failure_message(self):
    job_result = {}
    bucket_result = {
      'status': 'COMPLETED',
      'result': 'FAILURE',
      'failure_reason': 'ANYTHING',
    }

    result_details = {}
    bucket_result['result_details_json'] = json.dumps(result_details)
    buildbucket_util._set_job_result(job_result, bucket_result)
    self.assertEqual(job_result['state'], tryjob_utils.Job.FAILED)
    self.assertNotIn('summary_markdown', job_result)

    result_details = {'error': {}}
    bucket_result['result_details_json'] = json.dumps(result_details)
    buildbucket_util._set_job_result(job_result, bucket_result)
    self.assertNotIn('summary_markdown', job_result)

    result_details = {'error': {'message': 'blah'}}
    bucket_result['result_details_json'] = json.dumps(result_details)
    buildbucket_util._set_job_result(job_result, bucket_result)
    self.assertEqual(job_result['summary_markdown'], 'blah')

    job_result = {}
    buildbucket_util._set_job_result(job_result, bucket_result, result_details)
    self.assertEqual(job_result['summary_markdown'], 'blah')

  def test_get_result_parameters(self):
    # _get_result_parameters returns (parameters, error) .
    result = {}
    self.assertIsNotNone(buildbucket_util._get_result_parameters(result)[1])

    result['parameters_json'] = ''
    self.assertIsNotNone(buildbucket_util._get_result_parameters(result)[1])

    bad_inputs = [
        {'builder_name': 'bot'},
        {'builder_name': 'bot', 'properties': 'props_str'},
    ]
    for bad_input in bad_inputs:
      _, error = buildbucket_util._get_result_parameters(
          {'parameters_json': json.dumps(bad_input)})
      self.assertIsNotNone(error)

    ok_input = {'builder_name': 'bot', 'properties': {'master': 'master1'}}
    params, error = buildbucket_util._get_result_parameters(
          {'parameters_json': json.dumps(ok_input)})
    self.assertIsNone(error)
    self.assertDictEqual(params, ok_input)

  def test_make_build_summary(self):
    bucket = 'master1'
    builder = 'bot1'
    url = 'http://www.mybuildbot.org/1'
    bucket_result = {
        'id': 123456,
        'bucket': bucket,
        'updated_ts': 1422493156595190,
        'status_changed_ts': 1422493156595100,
        'created_ts': 1422493156595100,
        'result_details_json': json.dumps(
            {'properties': {'revision': 123456, 'buildnumber': 1}}),
        'parameters_json': json.dumps(
            {'builder_name': builder, 'properties': {'master': bucket}}),
        'url': url,
        'status': 'SCHEDULED',
    }
    job_result = buildbucket_util._make_build_summary(bucket_result)
    self.assertEqual(job_result['build_properties']['revision'], 123456)
    self.assertEqual(job_result['url'], url)
    self.assertEqual(job_result['builder'], builder)
    self.assertEqual(job_result['bucket'], bucket)

    bucket_result = {
        'id': 123456,
        'bucket': bucket,
        'updated_ts': 1422493156595190,
        'status_changed_ts': 1422493156595100,
        'created_ts': 1422493156595100,
        'result_details_json': json.dumps(
            {'error': {'message': 'Builder not found'},
             'properties': {'do_not_retry': True}}),
        'parameters_json': json.dumps(
            {'builder_name': builder, 'properties': {'master': bucket}}),
        'url': url,
        'status': 'COMPLETED',
        'result': 'FAILURE',
        'failure_reason': 'INVALID_BUILD_DEFINITION',
    }
    job_result = buildbucket_util._make_build_summary(bucket_result)
    self.assertEqual(job_result['state'], tryjob_utils.Job.FAILED)
    self.assertIsNone(job_result['buildnumber'])
    self.assertTrue(job_result['do_not_retry'])

  @mock.patch('infra_internal.services.cq.service_util.lease', autospec=True)
  def test_lease_service(self, lease_mock):
    bb = buildbucket_util.Buildbucket(
        'host', mocks.CREDENTIAL_FILE,
        tryjob_cancelator.Cancelator.fake(mocks.PROJECT_CONFIG))
    with bb._lease_service(operation='test') as obj:
      self.assertIsNotNone(obj)
    lease_mock.assert_called_with('host', 'buildbucket', 'v1',
                                  mocks.CREDENTIAL_FILE,
                                  metric_name='buildbucket-test')


class BuildbucketServiceMock(auto_stub.SimpleMock):
  class Request(object):
    def __init__(self, result=None):
      self.result = result

    def execute(self, *_, **__):
      return self.result

  def __init__(self, unit_test, block=False):
    # Block allows to simulate delayed response.
    # If block is specified, a call to unblock is required.
    super(BuildbucketServiceMock, self).__init__(unit_test)
    self.event = threading.Event()
    if not block:
      self.event.set()

  def __enter__(self):
    return self

  def __exit__(self, *_):
    pass

  def unblock(self):
    self.event.set()

  def search(self, *args, **kwargs):
    self.event.wait()
    self._register_call(*args, **kwargs)
    resource = self._search_result(*args, **kwargs)
    logging.debug('using test/data/%s as buildbucket search results', resource)
    with open(os.path.join(os.path.dirname(__file__), 'data', resource)) as f:
      return self.Request(json.load(f))

  def put_batch(self, *args, **kwargs):
    self._register_call(*args, **kwargs)
    return self.Request({})

  def cancel(self, *args, **kwargs):
    self._register_call(*args, **kwargs)
    return self.Request({})

  def _search_result(self, *_, **__):
    return 'buildbucket_search.none.json'


class BuildbucketTest(unittest.TestCase):
  def setUp(self):
    super(BuildbucketTest, self).setUp()
    self.cancelator = tryjob_cancelator.Cancelator.fake(mocks.PROJECT_CONFIG)
    # TODO(tandrii): cleanup these tests, possibly when switching CQ to
    # buildbucket v2.
    self.service = BuildbucketServiceMock(self)
    self.bb = buildbucket_util.Buildbucket('_', mocks.CREDENTIAL_FILE,
                                           self.cancelator)
    self.bb._lease_service = lambda operation: self.service
    self.attempt = gerrit_fakes.singular_attempt(
        number=139424, patchset=1,
        config_group=mocks.CANCEL_TRYJOB_CONFIG_GROUP)
    self.put_body = None

  @staticmethod
  def mk_required_build_set(bucket_to_builders_map):
    return tryjob_utils.RequiredBuildSet.from_builds_map(
        bucket_to_builders_map)

  def test_fetch_no_builders(self):
    self.attempt = gerrit_fakes.singular_attempt(
        number=139424, patchset=1,
        project='cq_test',
        hostname='chromium-review.googlesource.com')
    self.bb.search(self.attempt, self.mk_required_build_set(
          {'master.tryserver.chromium.linux': ['some-builder']}))
    self.service.check_calls([auto_stub.format_call(
      'search',
      max_builds=40,
      include_experimental=True,
      tag=[
        'buildset:patch/gerrit/chromium-review.googlesource.com/139424/1'],
      start_cursor='')])

  def test_fetch_and_filter_git_cl_try_just_b(self):
    def search(*_, **__):
      return 'buildbucket_fetch_git_cl_try_just_b.json'
    self.service._search_result = search
    self.attempt = gerrit_fakes.singular_attempt(
        number=1252938, patchset=1,
        project='infra/infra',
        hostname='chromium-review.googlesource.com')
    job_results, error = self.bb.search(
        self.attempt, self.mk_required_build_set({'luci.infra.try':
            ['Infra Win Tester', 'Infra Linux Tester']}))
    self.assertIsNone(error)
    self.assertIn(('luci.infra.try', 'Infra Win Tester'), job_results)
    self.assertEqual(1, len(job_results))
    # git_cl_try builds aren't recorded for cancelation.
    self.assertEqual(self.cancelator.get_active_build_ids(), [])

  def test_fetch_and_filter_gerrit_singular(self):
    def search(*_, **__):
      return 'buildbucket_fetch_try_jobs.gerrit.json'
    self.service._search_result = search
    self.attempt = gerrit_fakes.singular_attempt(
        number=321946, patchset=1,
        project='cq_test',
        hostname='chromium-review.googlesource.com',
        config_group=mocks.CANCEL_TRYJOB_CONFIG_GROUP)
    job_results, error = self.bb.search(
        self.attempt, self.mk_required_build_set({'master.tryserver.infra':
            ['Infra Win Tester', 'gerrit-test-cq-normal']}))
    self.assertIsNone(error)
    self.assertIn(('master.tryserver.infra', 'gerrit-test-cq-normal'),
                  job_results)
    self.assertEqual(1, len(job_results))
    self.assertEqual(self.cancelator.get_active_build_ids(),
                     [job_results.values()[0][0]['build_id']])

  def test_fetch_and_filter_gerrit_multi_cl(self):
    # Same as test_fetch_and_filter_gerrit_singular, but
    # with 2 CLs desired.
    def search(*_, **__):
      return 'buildbucket_fetch_try_jobs.gerrit.json'
    self.service._search_result = search
    self.attempt = gerrit_fakes.attempt([
        gerrit_fakes.cqed(
            number=321946, patchset=1, project='cq_test',
            hostname='chromium-review.googlesource.com'),
        gerrit_fakes.cqed(
            number=123123, patchset=2, project='cq_test',
            hostname='chromium-review.googlesource.com')
    ])
    job_results, error = self.bb.search(
        self.attempt, self.mk_required_build_set({'master.tryserver.infra':
            ['Infra Win Tester', 'gerrit-test-cq-normal']}))
    self.assertIsNone(error)
    self.assertEqual(job_results, {})

  def test_fetch_and_filter_gerrit_multi_patchset(self):
    def search(*_, **kwargs):
      buildset = kwargs.get('tag')[0][len('buildset:'):]
      patchset = int(buildset[-1])
      assert patchset in (4, 5, 6)
      # These 3 files contain 2 build results each triggered by CQ.
      return 'buildbucket_fetch_gerrit_ps%d.json' % patchset
    self.service._search_result = search
    self.attempt = gerrit_fakes.singular_attempt(
        number=414466, patchset=6, earliest_equivalent_patchset=4,
        project='chromium/tools/depot_tools',
        hostname='chromium-review.googlesource.com')
    job_results, error = self.bb.search(
        self.attempt, self.mk_required_build_set({'luci.infra.try':
            ['Depot Tools Presubmit', 'Recipe Roll Downstream Tester']}))

    self.assertIsNone(error)
    builders = [('luci.infra.try', 'Depot Tools Presubmit'),
                ('luci.infra.try', 'Recipe Roll Downstream Tester')]
    self.assertItemsEqual(job_results.keys(), builders)
    for b in builders:
      logging.debug('checking builder %s results', b)
      self.assertEqual(len(job_results[b]), 3)

  def test_fetch_and_filter(self):
    def search(*_, **kwargs):
      start_cursor = kwargs.get('start_cursor')
      if start_cursor:
        return 'buildbucket_fetch_try_jobs.last.json'
      else:
        return 'buildbucket_fetch_try_jobs.first.json'
    self.service._search_result = search

    # The test files above contain 4 CLs for this bucket, covering lots of
    # builders.
    self.attempt = gerrit_fakes.singular_attempt(
        number=1252938, patchset=1,
        project='infra/infra',
        hostname='chromium-review.googlesource.com')
    job_results, error = self.bb.search(
        self.attempt, self.mk_required_build_set({'luci.infra.try': [
          'Infra Linux Trusty 64 Tester',
          'Infra Mac Tester',
          'Infra Presubmit',
          'Infra WCT Tester',
          'Infra Win Tester',
          'Infra Secret Tester',
        ]}))
    self.assertIsNone(error)
    self.service.check_calls([
      auto_stub.format_call(
        'search',
        max_builds=40,
        include_experimental=True,
        tag=[
          'buildset:patch/gerrit/chromium-review.googlesource.com/1252938/1',
        ],
        start_cursor=''),
      auto_stub.format_call(
        'search',
        max_builds=40,
        include_experimental=True,
        tag=[
          'buildset:patch/gerrit/chromium-review.googlesource.com/1252938/1',
        ],
        start_cursor=u'id>8932370406716236960'),
    ])
    self.assertEqual([
      ('luci.infra.try', 'Infra Linux Trusty 64 Tester'),
      ('luci.infra.try', 'Infra Mac Tester'),
      ('luci.infra.try', 'Infra Presubmit'),
      ('luci.infra.try', 'Infra WCT Tester'),
      ('luci.infra.try', 'Infra Win Tester'),
    ], sorted(job_results.keys()))
    builds = job_results[('luci.infra.try', 'Infra Presubmit')]
    # There are 4 presubmit builds, from several CQ attempts.
    self.assertEqual(4, len(builds))

  def test_fetch_and_filter_skia(self):
    def search(*_, **__):
      return 'buildbucket_skia_9147.json'
    self.service._search_result = search

    # The test files above contain 4 CLs for this bucket, covering lots of
    # builders.
    self.attempt = gerrit_fakes.singular_attempt(
        number=218656, patchset=1,
        project='buildbot',
        hostname='skia-review.googlesource.com')
    job_results, error = self.bb.search(
        self.attempt, self.mk_required_build_set(
            {'luci.skia.skia.primary': ['Housekeeper-OnDemand-Presubmit']}))
    self.assertIsNone(error)
    self.assertEqual(
        [('luci.skia.skia.primary', 'Housekeeper-OnDemand-Presubmit')],
        job_results.keys())

    # Legacy.
    job_results, error = self.bb.search(
        self.attempt, self.mk_required_build_set(
            {'skia.primary': ['Housekeeper-OnDemand-Presubmit']}))
    self.assertIsNone(error)
    self.assertEqual(
        [('skia.primary', 'Housekeeper-OnDemand-Presubmit')],
        job_results.keys())

  def test_fetch_and_filter_skia_internal(self):
    def search(*_, **__):
      return 'buildbucket_skia_internal_9147.json'
    self.service._search_result = search

    # The test files above contain 4 CLs for this bucket, covering lots of
    # builders.
    self.attempt = gerrit_fakes.singular_attempt(
        number=219538, patchset=1,
        project='internal_test',
        hostname='skia-review.googlesource.com')
    job_results, error = self.bb.search(
        self.attempt, self.mk_required_build_set(
            {'luci.skia-internal.skia.internal':
             ['Housekeeper-PerCommit-InfraTests']}))
    self.assertIsNone(error)
    self.assertEqual(
        [('luci.skia-internal.skia.internal',
          'Housekeeper-PerCommit-InfraTests')],
        job_results.keys())

    # Legacy.
    job_results, error = self.bb.search(
        self.attempt, self.mk_required_build_set(
            {'skia.internal': ['Housekeeper-PerCommit-InfraTests']}))
    self.assertIsNone(error)
    self.assertEqual(
        [('skia.internal', 'Housekeeper-PerCommit-InfraTests')],
        job_results.keys())

  def test_fetch_and_filter_trust_own_builds(self):
    # This test depends on mocks.CREDENTIAL_FILE having matching email to
    # 'created_by' field in in the file below.
    def search(*_, **__):
      return 'buildbucket_trust_itself.json'
    self.service._search_result = search

    # The test files above contain 4 CLs for this bucket, covering lots of
    # builders.
    self.attempt = gerrit_fakes.singular_attempt(
        number=1650292, patchset=8,
        project='infra',
        hostname='chromium-review.googlesource.com')
    with mock.patch.object(self.bb, '_suitability_check') as suitability_check:
      job_results, error = self.bb.search(
          self.attempt, self.mk_required_build_set(
              {'luci.infra.try': ['luci-go-try-trusty-64']}))
    self.assertIsNone(error)
    self.assertIn(('luci.infra.try', 'luci-go-try-trusty-64'), job_results)
    suitability_check.assert_not_called()

  def test_fetch_async(self):
    e_start = threading.Event()

    def search(*_, **__):
      e_start.wait()
      return 'called'

    with mock.patch.object(self.bb, 'search', search):
      f = self.bb.search_async(self.attempt, self.mk_required_build_set(
          {'luci.infra.try': ['builder']}))
      self.assertFalse(f.has_result())
      e_start.set()
      f.join()
    self.assertEqual(f.get_result(), 'called')

  def test_fetch_async_raises(self):
    class Err(Exception):
      pass

    e_start = threading.Event()

    def search(*_, **__):
      e_start.wait()
      raise Err('called')

    with mock.patch.object(self.bb, 'search', search):
      f = self.bb.search_async(self.attempt, ['bucket'])
      self.assertFalse(f.has_result())
      e_start.set()
      f.join()
    with self.assertRaises(Err):
      f.get_result()

  def test_trigger_permission_error(self):
    def put_batch(*_, **__):
      content = """{
       "error": {
        "errors": [
         {
          "domain": "global",
          "reason": "forbidden",
          "message": "User user:cq-account@whatever.com cannot add builds to bucket tryserver.not-exists"
         }
        ],
        "code": 403,
        "message": "User user:cq-account@whatever.com cannot add builds to bucket tryserver.not-exists"
       }
      }"""
      raise googleapiclient.errors.HttpError(
          httplib2.Response({'status': 403}), content, uri='')

    self.service.put_batch = put_batch
    self.attempt = gerrit_fakes.singular_attempt(number=321946, patchset=1)
    req_build_set = self.mk_required_build_set(
        {'tryserver.not-exists': ['some-builder']})
    error = self.bb.trigger_try_jobs(
        self.attempt, req_build_set, experimental=False)
    self.assertIsInstance(error, buildbucket_util.BuildbucketConfigError)
    self.assertEqual(error.bucket_name, 'tryserver.not-exists')

  def test_trigger_single_cl(self):
    self.put_body = None
    def put_batch(body):
      self.put_body = body
      return self.service.Request(result={'results': [
        {'build': {'id': 999888777, 'status': 'SCHEDULED',
                   'created_ts': 1563432202287090}},
      ]})
    self.service.put_batch = put_batch
    self.attempt = gerrit_fakes.singular_attempt(
        number=123, patchset=4, config_group=mocks.CANCEL_TRYJOB_CONFIG_GROUP)
    req_build_set = self.mk_required_build_set({'luci.project.try': ['linux']})
    error = self.bb.trigger_try_jobs(
        self.attempt, req_build_set, experimental=False)

    self.assertIsNone(error)
    self.assertEqual(self.cancelator.get_active_build_ids(), [999888777])

    self.assertEqual(len(self.put_body['builds']), 1)
    build = self.put_body['builds'][0]
    self.assertEqual(
        ['buildset:patch/gerrit/x-review.example.com/123/4'],
        [tag for tag in build['tags'] if tag.startswith('buildset:')])
    self.assertEqual(
        ['cq_attempt_key:' +
         '0488dee3a0a8213d736f5946c39e25a54e3c1d6a3bc76aa95598458c'],
        [tag for tag in build['tags'] if tag.startswith('cq_attempt_key:')])
    params = json.loads(build['parameters_json'])
    self.assertEqual(
        params['properties']['$recipe_engine/cq'],
        {
          'active': True,
          'top_level': True,
        })

    # Legacy properties still set.
    self.assertIn('patch_ref', params['properties'])

  def test_trigger_multi_cl(self):
    self.put_body = None
    def put_batch(body):
      self.put_body = body
      return self.service.Request(result={'results': [
        {'build': {'id': 999888777, 'status': 'SCHEDULED',
                   'created_ts': 1563432202287090}},
      ]})
    self.service.put_batch = put_batch

    cg = mocks.CANCEL_TRYJOB_CONFIG_GROUP
    self.attempt = gerrit_fakes.attempt([
      gerrit_fakes.cqed(
          number=8, patchset=1, config_group=cg, owner_email='a@example.com',
          dependencies=(gerrit_fakes.dep(7, 2, hard_requirement=True),),
      ),
      gerrit_fakes.cqed(
          number=9, patchset=3, config_group=cg, owner_email='b@example.com',
          dependencies=(gerrit_fakes.dep(7, 2),),
      ),
      gerrit_fakes.cqed(
          number=7, patchset=2, config_group=cg, owner_email='a@example.com',
      ),
    ])
    req_build_set = self.mk_required_build_set({'luci.project.try': ['linux']})
    error = self.bb.trigger_try_jobs(
        self.attempt, req_build_set, experimental=False)

    self.assertIsNone(error)
    self.assertEqual(self.cancelator.get_active_build_ids(), [999888777])

    self.assertEqual(len(self.put_body['builds']), 1)
    build = self.put_body['builds'][0]
    self.assertEqual(
        ['buildset:patch/gerrit/x-review.example.com/7/2',
         'buildset:patch/gerrit/x-review.example.com/8/1',
         'buildset:patch/gerrit/x-review.example.com/9/3'],
        [tag for tag in build['tags'] if tag.startswith('buildset:')])
    self.assertEqual(
        ['user:a@example.com',
         'user:b@example.com'],
        [tag for tag in build['tags'] if tag.startswith('user:')])
    self.assertEqual(
        ['cq_attempt_key:' +
         '70bb752815d87c2398c8144e487bfc4b27da8a43155f28dce88b985c'],
        [tag for tag in build['tags'] if tag.startswith('cq_attempt_key:')])
    params = json.loads(build['parameters_json'])
    self.assertEqual(params['properties'], {
      '$recipe_engine/cq': {
        'active': True,
        'top_level': True,
      },
      'reason': 'CQ',
    })

  def test_fetch_and_set_summary_markdown(self):
    def search(*_, **__):
      return 'buildbucket.summary_markdown.json'
    self.service._search_result = search
    self.attempt = gerrit_fakes.singular_attempt(
        number=1700648, patchset=2,
        project='chromium/src',
        hostname='chromium-review.googlesource.com')
    job_results, error = self.bb.search(
        self.attempt, self.mk_required_build_set(
            {'luci.chromium.try': ['chromium_presubmit']}))
    self.assertIsNone(error)
    # There must be just 1 build.
    builds = job_results[('luci.chromium.try', 'chromium_presubmit')]
    self.assertEqual(1, len(builds))
    self.assertIn(
        ('### There are 1 error(s), 0 warning(s), and 1 notifications(s). Here '
         'are the errors:\n\n**ERROR**\n```\nMissing LGTM from someone other '),
        builds[0]['summary_markdown'])


class ModernBuildbucketTest(unittest.TestCase):
  def setUp(self):
    super(ModernBuildbucketTest, self).setUp()
    self.cancelator = tryjob_cancelator.Cancelator.fake(mocks.PROJECT_CONFIG)
    self.bb = buildbucket_util.Buildbucket('bb-host', mocks.CREDENTIAL_FILE,
                                           self.cancelator)

  def test_cancel_batch_ok(self):
    fake = mock.Mock()
    fake.cancel_batch.return_value.execute.return_value = {u'results': [
        {u'build_id': u'8909063825462341936',
         u'build': {u'status': u'COMPLETED'}},
        {u'build_id': u'8909063825462341920',
         u'build': {u'status': u'COMPLETED'}},
      ]
    }
    with service_util.with_client(fake, 'bb-host'):
      err = self.bb.cancel_batch([8909063825462341936, 8909063825462341920])
    self.assertIsNone(err)

  def test_cancel_batch_already_completed(self):
    fake = mock.Mock()
    fake.cancel_batch.return_value.execute.return_value = {u'results': [
        {u'build_id': u'8909063825462341936',
         'error': {'message': 'Cannot cancel a completed build',
                   'reason': 'BUILD_IS_COMPLETED'}}
      ]
    }
    with service_util.with_client(fake, 'bb-host'):
      err = self.bb.cancel_batch([8909063825462341936,8909063825462341921])
    self.assertIsNone(err)

  def test_cancel_batch_one_error(self):
    fake = mock.Mock()
    fake.cancel_batch.return_value.execute.return_value = {u'results': [
        {u'build_id': u'8909063825462341936',
         u'build': {u'status': u'COMPLETED'}},
        {u'build_id': u'8909063825462341921',
         u'error': {u'message': u'Requested build was not found.',
                    u'reason': u'BUILD_NOT_FOUND'}}
      ]
    }
    with service_util.with_client(fake, 'bb-host'):
      err = self.bb.cancel_batch([8909063825462341936,8909063825462341921])
    self.assertIsNotNone(err)
    self.assertIn(
        'one of the batch encountered error when executing cancel_batch',
        str(err))

  def test_get_ok(self):
    fake = mock.Mock()
    fake.get.return_value.execute.return_value = {u'build': {
      u'status': u'COMPLETED',
      u'created_ts': u'1562051668640975',
      u'id': u'8909063825462341936',
      u'created_by': u'user:5071639625@example.com',
      u'tags': [
        u'builder:infra-internal-tester-xenial-64',
        u'buildset:patch/gerrit/chrome-internal-review.googlesource.com/1367/1',
        u'cq_experimental:false',
        u'swarming_hostname:chrome-swarming.appspot.com',
        u'swarming_task_id:45ca5a7830254410',
        u'user_agent:cq'
      ],
    }}
    with service_util.with_client(fake, 'bb-host'):
      build, err = self.bb.get(8909063825462341936)
    self.assertIsNone(err)
    self.assertEqual(build['created_ts'], u'1562051668640975')

  def test_get_error(self):
    fake = mock.Mock()
    fake.get.return_value.execute.return_value = {u'error': {
      u'message': u'Requested build was not found.',
      u'reason': u'BUILD_NOT_FOUND',
    }}
    with service_util.with_client(fake, 'bb-host'):
      _, err = self.bb.get(8909063825462341937)
    self.assertIsNotNone(err)
    self.assertIn('Requested build was not found.', str(err))


class BuildbucketGerritPropertiesTest(unittest.TestCase):
  def setUp(self):
    self.attempt = gerrit_fakes.singular_attempt(
        number=345678, patchset=12, owner_email='owner@chromium.org')
    self.cancelator = tryjob_cancelator.Cancelator.fake(mocks.PROJECT_CONFIG)
    self.bb = buildbucket_util.Buildbucket('', mocks.CREDENTIAL_FILE,
                                           self.cancelator)
    self.maxDiff = 100000
    super(BuildbucketGerritPropertiesTest, self).setUp()

  def _suitability_check(self, props, builder='any-not-pre-submit'):
    return self.bb._suitability_check(props, self.attempt,
                                      self.attempt.cls[0].patchset, builder)

  def _get_props(self, attempt=None, **kwargs):
    if attempt is None:
      attempt = self.attempt
    props = self.bb._get_job_parameters(
        attempt, attempt.cls[0].patchset, False, '')['properties']
    props.update(kwargs)
    return props

  def test_suitability_check_ok(self):
    props = self._get_props()
    self.assertIsNone(self._suitability_check(props))

  def test_suitability_check_any_category(self):
    props = self._get_props(category='whatever')
    self.assertIsNone(self._suitability_check(props))

  def test_suitability_check_missing_revision(self):
    props = self._get_props()
    props.pop('revision')
    self.assertIsNone(self._suitability_check(props))

  def test_suitability_check_empty_revision(self):
    props = self._get_props(revision='')
    self.assertIsNone(self._suitability_check(props))

  def test_suitability_check_bad_extra_project(self):
    props = self._get_props()
    props['project'] = ''
    self.assertIsNotNone(self._suitability_check(props))
    props['project'] = 'anything'
    self.assertIsNotNone(self._suitability_check(props))

  def test_suitability_testfilter_weirdness(self):
    props = self._get_props()
    props['testfilter'] = []
    self.assertIsNone(self._suitability_check(props))

  def test_suitability_check_ignored_parent_properties(self):
    props = self._get_props(parent_whatever='ignored')
    self.assertIsNone(self._suitability_check(props))

  def test_suitability_check_bad_patchproject(self):
    props = self._get_props(patch_project='other')
    self.assertIsNotNone(self._suitability_check(props))

  def test_suitability_check_bad_revision(self):
    props = self._get_props(revision='not-HEAD')
    self.assertIsNotNone(self._suitability_check(props))

  def test_suitability_check_bad_extra_project(self):
    props = self._get_props(project='not patch_project')
    self.assertIsNotNone(self._suitability_check(props))

  def test_suitability_check_bad_testfilter(self):
    # Here because it's so very common: it should be a list of strings.
    props = self._get_props(testfilter=['weird'])
    self.assertIsNotNone(self._suitability_check(props))

  def test_suitability_check_extra_props(self):
    props = self._get_props(skiptests=True)
    self.assertIsNotNone(self._suitability_check(props))

  def test_suitability_check_missing_props(self):
    props = self._get_props()
    props.pop('patch_project')
    self.assertIsNotNone(self._suitability_check(props))

  def test_suitability_multi_cl(self):
    self.attempt = gerrit_fakes.attempt([
        gerrit_fakes.cqed(
          number=9, patchset=2, dry_run=False, owner_email='o9@example.com'),
        gerrit_fakes.cqed(
          number=8, patchset=1, dry_run=False, owner_email='o8@example.com',
          project='proj2'),
    ])
    props = self._get_props()
    self.assertIsNone(self._suitability_check(props))

  def test_get_job_parameters(self):
    expected = {
      'builder_name': 'any-builder',
      'changes': [{
        'author': {'email': 'owner@chromium.org'},
        # This is very important for gerrit. See http://crbug.com/581482.
        'repo_url': 'https://x.example.com/cq_test',
      }],
      'gerrit_changes': [
        {
          'host': 'x-review.example.com',
          'change': '345678',
          'patchset': '4',
          'project': 'cq_test',
        },
      ],
      'properties': {
        '$recipe_engine/cq': {
          'active': True,
          'top_level': True,
        },
        'patch_storage': 'gerrit',
        'patch_project': 'cq_test',
        'patch_issue': 345678,
        'patch_set': 4,
        'patch_gerrit_url': 'https://x-review.example.com',
        'patch_repository_url': 'https://x.example.com/cq_test',
        'patch_ref': 'refs/changes/78/345678/4',
        'revision': 'HEAD',
        'reason': 'CQ',
      },
    }
    self.attempt = gerrit_fakes.singular_attempt(
        number=345678, patchset=4, owner_email='owner@chromium.org',
        dry_run=False)
    self.assertDictEqual(expected, self.bb._get_job_parameters(
        self.attempt, self.attempt.cls[0].patchset,
        experimental=False, builder='any-builder'))

    self.attempt = gerrit_fakes.singular_attempt(
        number=345678, patchset=4, owner_email='owner@chromium.org',
        dry_run=True)
    expected['properties']['$recipe_engine/cq']['dry_run'] = True
    self.assertDictEqual(expected, self.bb._get_job_parameters(
        self.attempt, self.attempt.cls[0].patchset,
        experimental=False, builder='any-builder'))

    expected['properties']['$recipe_engine/cq']['experimental'] = True
    self.assertDictEqual(expected, self.bb._get_job_parameters(
        self.attempt, self.attempt.cls[0].patchset,
        experimental=True, builder='any-builder'))

  def test_get_job_parameters_multi_cl(self):
    expected = {
      'builder_name': 'any-builder',
      'changes': [
        {
          'author': {'email': 'o8@example.com'},
          'repo_url': 'https://x.example.com/proj2',
        },
        {
          'author': {'email': 'o9@example.com'},
          'repo_url': 'https://x.example.com/cq_test',
        },
      ],
      'gerrit_changes': [
        {
          'host': 'x-review.example.com',
          'change': '8',
          'patchset': '1',
          'project': 'proj2',
        },
        {
          'host': 'x-review.example.com',
          'change': '9',
          'patchset': '2',
          'project': 'cq_test',
        },
      ],
      'properties': {
        '$recipe_engine/cq': {
          'active': True,
          'top_level': True,
        },
        'reason': 'CQ',
      },
    }
    self.attempt = gerrit_fakes.attempt([
        gerrit_fakes.cqed(
          number=9, patchset=2, dry_run=False, owner_email='o9@example.com'),
        gerrit_fakes.cqed(
          number=8, patchset=1, dry_run=False, owner_email='o8@example.com',
          project='proj2'),
    ])
    self.assertDictEqual(expected, self.bb._get_job_parameters(
        self.attempt, self.attempt.cls[0].patchset, False, 'any-builder'))


class TestBuildsetsCheckFactory(unittest.TestCase):
  def test_trivial(self):
    attempt = gerrit_fakes.singular_attempt(
        number=9, patchset=3, earliest_equivalent_patchset=2)
    check = buildbucket_util._check_buildsets_factory(attempt)
    self.assertTrue(check(['buildset:patch/gerrit/x-review.example.com/9/2']))
    self.assertTrue(check(['buildset:patch/gerrit/x-review.example.com/9/3']))
    self.assertFalse(check(['ignored:value']))
    self.assertFalse(check([
      'buildset:patch/gerrit/x-review.example.com/9/2',
      'buildset:patch/gerrit/x-review.example.com/9/3',
    ]))
    self.assertFalse(check(['buildset:patch/gerrit/x-review.example.com/9/1']))

  def test_bad_input(self):
    attempt = gerrit_fakes.singular_attempt(
        number=9, patchset=2, earliest_equivalent_patchset=1)
    check = buildbucket_util._check_buildsets_factory(attempt)
    self.assertFalse(check(['buildset:']))
    self.assertFalse(check(['buildset:patch/gerrit/x-review.example.com/9']))
    self.assertFalse(check(['buildset:patch/gerrit/x-review.example.com/9/a']))
    self.assertFalse(check([
      'buildset:patch/gerrit/x-review.example.com/9/2',
      'buildset:patch/gerrit/x-review.example.com/9/a',
    ]))

  def test_multi(self):
    attempt = gerrit_fakes.attempt([
      gerrit_fakes.cqed(number=8, patchset=6, earliest_equivalent_patchset=5),
      gerrit_fakes.cqed(number=9, patchset=4, earliest_equivalent_patchset=2),
    ])
    check = buildbucket_util._check_buildsets_factory(attempt)
    for p8, p9 in itertools.product(
        *[cl.get_try_job_valid_patchsets() for cl in attempt.cls]):
      self.assertTrue(check([
        'buildset:patch/gerrit/x-review.example.com/8/%d' % p8,
        'buildset:patch/gerrit/x-review.example.com/9/%d' % p9,
      ]))
    self.assertFalse(check([
      'buildset:patch/gerrit/x-review.example.com/9/4',
      'buildset:patch/gerrit/x-review.example.com/8/9',
    ]))
    self.assertFalse(check([
      'buildset:patch/gerrit/x-review.example.com/8/6',
    ]))
