# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from google.appengine.ext import ndb

from waterfall.test.wf_testcase import WaterfallTestCase

from common.swarmbucket import swarmbucket
from model.flake.flake import Flake
from model.luci_test import LuciTest
from services import bigquery_helper
from services.disabled_tests import detect_disabled_tests


class DisabledTestDetectionTest(WaterfallTestCase):

  def _GetEmptyDisabledTestQueryResponse(self):
    """Returns an empty query response for testing.

    The returned response is empty, please call
    _AddRowToDisabledTestQueryResponse to add rows for testing. Note that the
    fields in the schema and the parameters of the
    _AddRowToDisabledTestQueryResponse method must match exactly (including
    orders), so if a new field is added to the schema, please update
    _AddRowToDisabledTestQueryResponse accordingly.
    """
    return {
        'rows': [],
        'jobComplete': True,
        'totalRows': '0',
        'schema': {
            'fields': [{
                'type': 'STRING',
                'name': 'test_name',
                'mode': 'NULLABLE'
            }, {
                'type': 'STRING',
                'name': 'step_name',
                'mode': 'NULLABLE'
            }, {
                'type': 'STRING',
                'name': 'master_name',
                'mode': 'NULLABLE'
            }, {
                'type': 'STRING',
                'name': 'builder_name',
                'mode': 'NULLABLE'
            }, {
                'type': 'INTEGER',
                'name': 'build_number',
                'mode': 'NULLABLE'
            }, {
                'type': 'STRING',
                'name': 'bugs',
                'mode': 'NULLABLE'
            }]
        }
    }

  def _AddRowToDisabledTestQueryResponse(self,
                                         query_response,
                                         test_name='test_name',
                                         step_name='step_name',
                                         master_name='master_name',
                                         builder_name='builder',
                                         build_number=999,
                                         bugs='crbug.com/123'):
    """Adds a row to the provided query response for testing.

    To obtain a query response for testing for the initial time, please call
    _GetEmptyDisabledTestQueryResponse. Note that the fields in the schema and
    the parameters of this method must match exactly (including orders), so if a
    new field is added to the schema, please update this method accordingly.
    """
    row = {
        'f': [
            {
                'v': test_name
            },
            {
                'v': step_name
            },
            {
                'v': master_name
            },
            {
                'v': builder_name
            },
            {
                'v': build_number
            },
            {
                'v': bugs
            },
        ]
    }
    query_response['rows'].append(row)
    query_response['totalRows'] = str(int(query_response['totalRows']) + 1)

  def setUp(self):
    super(DisabledTestDetectionTest, self).setUp()

    # NormalizeStepName performs network requests, needs to be mocked.
    patcher = mock.patch.object(
        Flake, 'NormalizeStepName', return_value='normal_step_name')
    self.addCleanup(patcher.stop)
    patcher.start()

  @mock.patch.object(swarmbucket, 'GetBuilders')
  def testIdentifyTestConfiguration(self, mocked_get_builders):
    builders = {
        'builder1': {
            'swarming_dimensions': [
                'builder:builder1', 'os:Fake', 'pool:luci.chromium.ci'
            ],
            'name':
                'builder1'
        }
    }
    mocked_get_builders.return_value = builders

    builder_name = 'builder1'
    actual_configuration = detect_disabled_tests._IdentifyTestConfiguration(
        builder_name)

    self.assertEqual('os:Fake', actual_configuration)

  @mock.patch.object(
      detect_disabled_tests,
      '_IdentifyTestConfiguration',
      return_value='os:Fake')
  def testAddDisabledVariant(self, _):
    actual_test = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name',
        disabled_variants=set())
    builder_name = 'fake_builder'
    detect_disabled_tests._AddDisabledVariant(actual_test, builder_name)

    expected_test = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name',
        disabled_variants={('os:Fake',)})
    self.assertEqual(expected_test, actual_test)

  @mock.patch.object(
      detect_disabled_tests, '_IdentifyTestConfiguration', return_value=None)
  def testAddDisabledVariantNoConfiguration(self, _):
    actual_test = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name',
        disabled_variants=set())
    builder_name = 'fake_builder'
    detect_disabled_tests._AddDisabledVariant(actual_test, builder_name)

    expected_test = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name',
        disabled_variants=set())
    self.assertEqual(expected_test, actual_test)

  @mock.patch.object(
      detect_disabled_tests,
      '_IdentifyTestConfiguration',
      side_effect=['os:Fake1', 'os:Fake2', 'os:Fake3'])
  @mock.patch.object(bigquery_helper, '_GetBigqueryClient')
  def testCreateLocalTests(self, mocked_get_client, *_):
    query_response = self._GetEmptyDisabledTestQueryResponse()
    self._AddRowToDisabledTestQueryResponse(
        query_response=query_response,
        step_name='step_name',
        test_name='test_name1',
        master_name='master_name',
        builder_name='builder1',
        build_number=123,
        bugs=None)

    self._AddRowToDisabledTestQueryResponse(
        query_response=query_response,
        step_name='step_name',
        test_name='test_name2',
        master_name='master_name',
        builder_name='builder2',
        build_number=124,
        bugs=None)

    self._AddRowToDisabledTestQueryResponse(
        query_response=query_response,
        step_name='step_name',
        test_name='test_name2',
        master_name='master_name',
        builder_name='builder3',
        build_number=125,
        bugs=None)

    mocked_client = mock.Mock()
    mocked_get_client.return_value = mocked_client
    mocked_client.jobs().query().execute.return_value = query_response

    rows = detect_disabled_tests._ExecuteQuery()
    actual_local_tests = {}
    for row in rows:
      detect_disabled_tests._CreateLocalTests(row, actual_local_tests)

    expected_local_test1 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name1',
        disabled_variants={('os:Fake1',)})

    expected_local_test2 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name2',
        disabled_variants={('os:Fake2',), ('os:Fake3',)})

    expected_local_tests = {}
    expected_local_tests[expected_local_test1.key] = expected_local_test1
    expected_local_tests[expected_local_test2.key] = expected_local_test2

    self.assertEqual(expected_local_tests, actual_local_tests)

  def testStoreMultipleLocalTestsExistentTests(self):
    test1 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name1',
        disabled_variants={('os:Fake1',), ('os:Fake2',)})
    test2 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name2',
        disabled_variants={('os:Fake1',)})
    test1.put()
    test2.put()

    local_tests = {}
    local_tests[test1.key] = test1
    local_tests[test2.key] = test2

    new_disabled_test_variants = detect_disabled_tests._StoreMultipleLocalTests(
        local_tests)
    stored_tests = LuciTest.query().fetch()

    self.assertEqual(0, new_disabled_test_variants)
    self.assertEqual(2, len(stored_tests))
    self.assertIn(test1, stored_tests)
    self.assertIn(test2, stored_tests)

  def testStoreMultipleLocalTestsNewlyDetectedTests(self):
    local_test1 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name1',
        disabled_variants={('os:Fake1',), ('os:Fake2',)})
    local_test2 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name2',
        disabled_variants={('os:Fake1',)})

    local_tests = {}
    local_tests[local_test1.key] = local_test1
    local_tests[local_test2.key] = local_test2

    new_disabled_test_variants = detect_disabled_tests._StoreMultipleLocalTests(
        local_tests)
    stored_tests = LuciTest.query().fetch()

    self.assertEqual(3, new_disabled_test_variants)
    self.assertEqual(2, len(stored_tests))
    self.assertIn(local_test1, stored_tests)
    self.assertIn(local_test2, stored_tests)

  def testStoreMultipleLocalTestsNewlyDetectedVariants(self):
    local_test1 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name1',
        disabled_variants={('os:Fake1',), ('os:Fake2',)})
    local_test2 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name2',
        disabled_variants={('os:Fake1',)})

    local_tests = {}
    local_tests[local_test1.key] = local_test1
    local_tests[local_test2.key] = local_test2

    remote_test1 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name1',
        disabled_variants={('os:Fake1',)})
    remote_test1.put()

    new_disabled_test_variants = detect_disabled_tests._StoreMultipleLocalTests(
        local_tests)
    stored_tests = LuciTest.query().fetch()

    self.assertEqual(2, new_disabled_test_variants)
    self.assertEqual(2, len(stored_tests))
    self.assertIn(local_test1, stored_tests)
    self.assertIn(local_test2, stored_tests)

  def testRemoveNoLongerDisabledTestsNothingRemoved(self):
    test1 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name1',
        disabled_variants={('os:Fake1',), ('os:Fake2',)})
    test2 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name2',
        disabled_variants={('os:Fake1',)})
    test1.put()
    test2.put()

    local_tests = {}
    local_tests[test1.key] = test1
    local_tests[test2.key] = test2

    removed_test_variants = detect_disabled_tests._RemoveNoLongerDisabledTests(
        local_tests)
    stored_tests = LuciTest.query().fetch()

    self.assertEqual(0, removed_test_variants)
    self.assertEqual(2, len(stored_tests))
    self.assertIn(test1, stored_tests)
    self.assertIn(test2, stored_tests)

  def testRemoveNoLongerDisabledTestsVariantsRemoved(self):
    remote_test1 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name1',
        disabled_variants={('os:Fake1',), ('os:Fake2',)})
    remote_test2 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name2',
        disabled_variants={('os:Fake1',)})
    remote_test1.put()
    remote_test2.put()

    local_test1 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name1',
        disabled_variants={('os:Fake1',)})
    local_tests = {}
    local_tests[local_test1.key] = local_test1

    removed_test_variants = detect_disabled_tests._RemoveNoLongerDisabledTests(
        local_tests)
    stored_tests = LuciTest.query().fetch()

    expected_test1 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name1',
        disabled_variants={('os:Fake1',)})
    expected_test2 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name2',
        disabled_variants=set())

    self.assertEqual(2, removed_test_variants)
    self.assertEqual(2, len(stored_tests))
    self.assertIn(expected_test1, stored_tests)
    self.assertIn(expected_test2, stored_tests)

  @mock.patch.object(
      detect_disabled_tests,
      '_IdentifyTestConfiguration',
      side_effect=['os:Fake1', 'os:Fake2', 'os:Fake3'])
  @mock.patch.object(bigquery_helper, '_GetBigqueryClient')
  def testProcessQueryForDisabledTests(self, mocked_get_client, *_):
    remote_test1 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name1',
        disabled_variants={('os:Fake1',), ('os:Fake3',)})
    remote_test2 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name2',
        disabled_variants={('os:Fake1',), ('os:Fake2',)})
    remote_test1.put()
    remote_test2.put()

    query_response = self._GetEmptyDisabledTestQueryResponse()
    # test_name1 rows
    self._AddRowToDisabledTestQueryResponse(
        query_response=query_response,
        step_name='step_name',
        test_name='test_name1',
        master_name='master_name',
        builder_name='builder1',
        build_number=123,
        bugs=None)
    self._AddRowToDisabledTestQueryResponse(
        query_response=query_response,
        step_name='step_name',
        test_name='test_name1',
        master_name='master_name',
        builder_name='builder2',
        build_number=124,
        bugs=None)
    #test_name3 rows
    self._AddRowToDisabledTestQueryResponse(
        query_response=query_response,
        step_name='step_name',
        test_name='test_name3',
        master_name='master_name',
        builder_name='builder3',
        build_number=125,
        bugs=None)

    mocked_client = mock.Mock()
    mocked_get_client.return_value = mocked_client
    mocked_client.jobs().query().execute.return_value = query_response

    detect_disabled_tests.ProcessQueryForDisabledTests()
    actual_tests = LuciTest.query().fetch()

    # One variant added, one variant removed, one variant unchanged.
    expected_test1 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name1',
        disabled_variants={('os:Fake1',), ('os:Fake2',)})
    # All variants removed.
    expected_test2 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name2',
        disabled_variants=set())
    # Newly detected test.
    expected_test3 = LuciTest.Create(
        normalized_step_name='normal_step_name',
        normalized_test_name='test_name3',
        disabled_variants={('os:Fake3',)})
    expected_tests = [expected_test1, expected_test2, expected_test3]

    self.assertEqual(3, len(actual_tests))
    for expected_test in expected_tests:
      self.assertIn(expected_test, actual_tests)
