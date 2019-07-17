# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime
import mock

from google.appengine.ext import ndb

from waterfall.test.wf_testcase import WaterfallTestCase

from common.swarmbucket import swarmbucket
from libs import time_util
from model.flake.flake import Flake
from model.test_inventory import LuciTest
from services import bigquery_helper
from services.disabled_tests import detect_disabled_tests

_DEFAULT_LUCI_PROJECT = 'chromium'


class DetectDisabledTestsTest(WaterfallTestCase):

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
    the parameters of this method must match exactly (including orders), so if
    a new field is added to the schema, please update this method accordingly.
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
    super(DetectDisabledTestsTest, self).setUp()

    # NormalizeStepName performs network requests, needs to be mocked.
    patcher = mock.patch.object(
        Flake, 'NormalizeStepName', return_value='normal_step_name')
    self.addCleanup(patcher.stop)
    patcher.start()

  @mock.patch.object(swarmbucket, 'GetBuilders')
  def testIdentifyTestPlatform(self, mocked_get_builders):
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
    actual_os_configuration = detect_disabled_tests._IdentifyTestPlatform(
        builder_name)

    self.assertEqual('os:Fake', actual_os_configuration)

  @mock.patch.object(swarmbucket, 'GetBuilders')
  def testIdentifyTestPlatformIsNone(self, mocked_get_builders):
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

    builder_name = 'builder2'
    actual_os_configuration = detect_disabled_tests._IdentifyTestPlatform(
        builder_name)

    self.assertIsNone(actual_os_configuration)

  @mock.patch.object(
      detect_disabled_tests, '_IdentifyTestPlatform', return_value='os:Fake')
  def testAddDisabledVariant(self, _):
    actual_test = LuciTest(
        key=LuciTest.CreateKey(_DEFAULT_LUCI_PROJECT, 'normal_step',
                               'normal_test'),
        disabled_test_variants=set(),
        last_updated_time=datetime(2019, 6, 28, 0, 0, 0))
    builder_name = 'fake_builder'
    detect_disabled_tests._AddDisabledVariant(actual_test, builder_name)

    expected_test = LuciTest(
        key=LuciTest.CreateKey(_DEFAULT_LUCI_PROJECT, 'normal_step',
                               'normal_test'),
        disabled_test_variants={('os:Fake',)},
        last_updated_time=datetime(2019, 6, 28, 0, 0, 0))

    self.assertEqual(expected_test, actual_test)

  @mock.patch.object(
      detect_disabled_tests,
      '_IdentifyTestPlatform',
      side_effect=['os:Fake1', 'os:Fake2', 'os:Fake3'])
  @mock.patch.object(bigquery_helper, '_GetBigqueryClient')
  def testCreateLocalTests(self, mocked_get_client, *_):
    detect_disabled_tests._CacheLastDisabledTestQueryTime(
        datetime(2019, 6, 28, 0, 0, 0))

    query_response = self._GetEmptyDisabledTestQueryResponse()
    # Tests creating a local test
    self._AddRowToDisabledTestQueryResponse(
        query_response=query_response,
        step_name='step_name',
        test_name='test_name1',
        master_name='master_name',
        builder_name='builder1',
        build_number=123,
        bugs=None)

    # Tests detecting a new test
    self._AddRowToDisabledTestQueryResponse(
        query_response=query_response,
        step_name='step_name',
        test_name='test_name2',
        master_name='master_name',
        builder_name='builder2',
        build_number=124,
        bugs=None)

    # Tests adding disabled variants to test already in local tests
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

    # Creating local_tests
    rows = detect_disabled_tests._ExecuteQuery()
    actual_local_tests = {}
    for row in rows:
      detect_disabled_tests._CreateLocalTests(row, actual_local_tests)

    expected_local_tests = {}
    expected_local_test1 = LuciTest(
        key=LuciTest.CreateKey(_DEFAULT_LUCI_PROJECT, 'normal_step_name',
                               'test_name1'),
        disabled_test_variants={('os:Fake1',)},
        last_updated_time=datetime(2019, 6, 28, 0, 0, 0))
    expected_local_tests[expected_local_test1.key] = expected_local_test1
    expected_local_test2 = LuciTest(
        key=LuciTest.CreateKey(_DEFAULT_LUCI_PROJECT, 'normal_step_name',
                               'test_name2'),
        disabled_test_variants={('os:Fake2',), ('os:Fake3',)},
        last_updated_time=datetime(2019, 6, 28, 0, 0, 0))
    expected_local_tests[expected_local_test2.key] = expected_local_test2

    self.assertEqual(expected_local_tests, actual_local_tests)

  def testStoreMultipleLocalTests(self):
    # Existent tests are tests in datastore at the time of latest query
    existent_tests = []

    # Expected tests should appear in datastore after processing.
    expected_tests = []

    # No changes found in latest query. Timestamp should update.
    existent_test1 = LuciTest(
        key=LuciTest.CreateKey(_DEFAULT_LUCI_PROJECT, 'normal_step_name',
                               'test_name1'),
        disabled_test_variants={('config1',)},
        last_updated_time=datetime(2019, 6, 27, 0, 0))
    existent_tests.append(existent_test1)

    local_test1 = LuciTest(
        key=LuciTest.CreateKey(_DEFAULT_LUCI_PROJECT, 'normal_step_name',
                               'test_name1'),
        disabled_test_variants={('config1',)},
        last_updated_time=datetime(2019, 6, 28, 0, 0))
    expected_tests.append(local_test1)

    # Test found in latest query. Variants and timestamp should update.
    existent_test2 = LuciTest(
        key=LuciTest.CreateKey(_DEFAULT_LUCI_PROJECT, 'normal_step_name',
                               'test_name2'),
        disabled_test_variants={('config1',), ('config2',)},
        last_updated_time=datetime(2019, 6, 27, 0, 0))
    existent_tests.append(existent_test2)

    local_test2 = LuciTest(
        key=LuciTest.CreateKey(_DEFAULT_LUCI_PROJECT, 'normal_step_name',
                               'test_name2'),
        disabled_test_variants={('config1',), ('config3',)},
        last_updated_time=datetime(2019, 6, 28, 0, 0))
    expected_tests.append(local_test2)

    # Test no longer appears in query. Should not change.
    existent_test3 = LuciTest(
        key=LuciTest.CreateKey(_DEFAULT_LUCI_PROJECT, 'normal_step_name',
                               'test_name3'),
        disabled_test_variants={('config1',)},
        last_updated_time=datetime(2019, 6, 27, 0, 0))
    existent_tests.append(existent_test3)
    existent_tests.append(existent_test3)

    # Tests found in latest query.
    local_tests = {}
    local_tests[local_test1.key] = local_test1
    local_tests[local_test2.key] = local_test2

    # Storing local tests.
    ndb.put_multi(existent_tests)
    detect_disabled_tests._StoreMultipleLocalTests(local_tests)

    stored_tests = LuciTest.query().fetch()
    self.assertEqual(3, len(stored_tests))
    for expected_test in expected_tests:
      self.assertIn(expected_test, stored_tests)

  def testUpdateNoLongerDisabledTests(self):
    timestamp = datetime(2019, 6, 28, 0, 0)
    detect_disabled_tests._CacheLastDisabledTestQueryTime(timestamp)

    # Existent tests are tests in datastore at the time of latest query
    existent_tests = []
    # Expected tests should appear in datastore after processing.
    expected_tests = []

    # Test did not appear in latest query, needs to be removed.
    existent_test1 = LuciTest(
        key=LuciTest.CreateKey(_DEFAULT_LUCI_PROJECT, 'normal_step_name',
                               'test_name1'),
        disabled_test_variants={('config1',)},
        last_updated_time=datetime(2019, 6, 27, 0, 0))
    existent_tests.append(existent_test1)

    expected_test1 = LuciTest(
        key=LuciTest.CreateKey(_DEFAULT_LUCI_PROJECT, 'normal_step_name',
                               'test_name1'),
        disabled_test_variants=set(),
        last_updated_time=datetime(2019, 6, 28, 0, 0))
    expected_tests.append(expected_test1)

    # Test appeard in query, updated in _StoreMultipleLocalTests, no change.
    existent_test2 = LuciTest(
        key=LuciTest.CreateKey(_DEFAULT_LUCI_PROJECT, 'normal_step_name',
                               'test_name2'),
        disabled_test_variants={('config1',), ('config2',)},
        last_updated_time=datetime(2019, 6, 28, 0, 0))
    existent_tests.append(existent_test2)
    expected_tests.append(existent_test2)

    # Test not disabled, no change.
    existent_test3 = LuciTest(
        key=LuciTest.CreateKey(_DEFAULT_LUCI_PROJECT, 'normal_step_name',
                               'test_name3'),
        disabled_test_variants=set(),
        last_updated_time=datetime(2018, 6, 10, 0, 0))
    existent_tests.append(existent_test3)
    expected_tests.append(existent_test3)

    # Local tests are tests which appeared as disabled in latest query
    local_tests = {}
    local_tests[existent_test2.key] = existent_test2

    # Remove no longer disabled test variants
    ndb.put_multi(existent_tests)
    detect_disabled_tests._UpdateNoLongerDisabledTests(local_tests)
    stored_tests = LuciTest.query().fetch()
    self.assertEqual(3, len(stored_tests))
    for expected_test in expected_tests:
      self.assertIn(expected_test, stored_tests)

  @mock.patch.object(
      detect_disabled_tests,
      '_IdentifyTestPlatform',
      side_effect=['os:Fake1', 'os:Fake2', 'os:Fake3'])
  @mock.patch.object(
      time_util, 'GetUTCNow', return_value=datetime(2019, 6, 28, 0, 0, 0))
  @mock.patch.object(bigquery_helper, '_GetBigqueryClient')
  def testProcessQueryForDisabledTests(self, mocked_get_client, *_):
    # Existent tests are tests in datastore at the time of latest query
    existent_tests = []
    # Expected tests should appear in datastore after processing.
    expected_tests = []

    # Test appears in query, variants differ.
    existent_test1 = LuciTest(
        key=LuciTest.CreateKey(_DEFAULT_LUCI_PROJECT, 'normal_step_name',
                               'test_name1'),
        disabled_test_variants=set([('os:Fake1',), ('os:Fake3',)]))
    existent_tests.append(existent_test1)

    expected_test1 = LuciTest(
        key=LuciTest.CreateKey(_DEFAULT_LUCI_PROJECT, 'normal_step_name',
                               'test_name1'),
        disabled_test_variants=set([('os:Fake1',), ('os:Fake2',)]),
        last_updated_time=datetime(2019, 6, 28, 0, 0))
    expected_tests.append(expected_test1)

    # Test no longer appears in query.
    existent_test2 = LuciTest(
        key=LuciTest.CreateKey(_DEFAULT_LUCI_PROJECT, 'normal_step_name',
                               'test_name2'),
        disabled_test_variants=set([('os:Fake1',), ('os:Fake2',)]))
    existent_tests.append(existent_test2)

    expected_test2 = LuciTest(
        key=LuciTest.CreateKey(_DEFAULT_LUCI_PROJECT, 'normal_step_name',
                               'test_name2'),
        disabled_test_variants=set(),
        last_updated_time=datetime(2019, 6, 28, 0, 0))
    expected_tests.append(expected_test2)

    # Newly detected test.
    expected_test3 = LuciTest(
        key=LuciTest.CreateKey(_DEFAULT_LUCI_PROJECT, 'normal_step_name',
                               'test_name3'),
        disabled_test_variants=set([('os:Fake3',)]),
        last_updated_time=datetime(2019, 6, 28, 0, 0))
    expected_tests.append(expected_test3)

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

    ndb.put_multi(existent_tests)
    detect_disabled_tests.ProcessQueryForDisabledTests()
    actual_tests = LuciTest.query().fetch()

    self.assertEqual(3, len(actual_tests))
    for expected_test in expected_tests:
      self.assertIn(expected_test, actual_tests)
