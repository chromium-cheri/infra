# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from model.flake.detection.flake import Flake
from model.flake.detection.flake_occurrence import CQFalseRejectionFlakeOccurrence
from waterfall.test.wf_testcase import WaterfallTestCase
from services import bigquery_helper
from services.flake_detection.detect_cq_false_rejection_flakes import QueryAndStoreFlakes


class DetectCQFalseRejectionFlakesTest(WaterfallTestCase):

  def _GetQueryResponseFromTemplate(self):
    """TODO."""
    return {
        "rows": [],
        "jobComplete": True,
        "totalRows": "0",
        "schema": {
            "fields": [{
                "type": "STRING",
                "name": "luci_project",
                "mode": "NULLABLE"
            }, {
                "type": "STRING",
                "name": "luci_bucket",
                "mode": "NULLABLE"
            }, {
                "type": "STRING",
                "name": "luci_builder",
                "mode": "NULLABLE"
            }, {
                "type": "STRING",
                "name": "legacy_master_name",
                "mode": "NULLABLE"
            }, {
                "type": "INTEGER",
                "name": "build_id",
                "mode": "NULLABLE"
            }, {
                "type": "INTEGER",
                "name": "reference_succeeded_build_id",
                "mode": "NULLABLE"
            }, {
                "type": "STRING",
                "name": "step_name",
                "mode": "NULLABLE"
            }, {
                "type": "STRING",
                "name": "test_name",
                "mode": "NULLABLE"
            }, {
                "type": "TIMESTAMP",
                "name": "test_start_msec",
                "mode": "NULLABLE"
            }]
        }
    }

  # TODO: add comments.
  # The total number and order of the parameters must exactly match with the
  # schema in the template. Therefore, when adding a new field to the schema,
  # it is recommended to add as the last field, and keep existing orders the same.
  def _AddRowToQueryResponse(self, query_response, luci_project, luci_bucket,
                             luci_builder, legacy_master_name, build_id,
                             reference_succeeded_build_id, step_name, test_name,
                             test_start_msec):
    """TODO."""
    row = {
        "f": [
            {
                "v": luci_project
            },
            {
                "v": luci_bucket
            },
            {
                "v": luci_builder
            },
            {
                "v": legacy_master_name
            },
            {
                "v": build_id
            },
            {
                "v": reference_succeeded_build_id
            },
            {
                "v": step_name
            },
            {
                "v": test_name
            },
            {
                "v": test_start_msec
            },
        ]
    }
    query_response['rows'].append(row)
    query_response['totalRows'] = str(int(query_response['totalRows']) + 1)

  @mock.patch.object(bigquery_helper, '_GetBigqueryClient')
  def testOneFlakeOccurrence(self, mocked_get_client):
    query_response = self._GetQueryResponseFromTemplate()
    self._AddRowToQueryResponse(
        query_response=query_response,
        luci_project='chromium',
        luci_bucket='try',
        luci_builder='linux_chromium_rel_ng',
        legacy_master_name='tryserver.chromium.linux',
        build_id='123',
        reference_succeeded_build_id='456',
        step_name='step_name (with patch) on Android',
        test_name='instance/suite.PRE_PRE_test/0',
        test_start_msec='0')

    mocked_client = mock.Mock()
    mocked_get_client.return_value = mocked_client
    mocked_client.jobs().query().execute.return_value = query_response

    QueryAndStoreFlakes()

    all_flakes = Flake.query().fetch()
    self.assertEqual(1, len(all_flakes))

    all_flake_occurrences = CQFalseRejectionFlakeOccurrence.query().fetch()
    self.assertEqual(1, len(all_flake_occurrences))
    self.assertEqual(all_flakes[0], all_flake_occurrences[0].key.parent().get())

  @mock.patch.object(bigquery_helper, '_GetBigqueryClient')
  def testTwoIdenticalFlakeOccurrences(self, mocked_get_client):
    query_response = self._GetQueryResponseFromTemplate()
    self._AddRowToQueryResponse(
        query_response=query_response,
        luci_project='chromium',
        luci_bucket='try',
        luci_builder='linux_chromium_rel_ng',
        legacy_master_name='tryserver.chromium.linux',
        build_id='123',
        reference_succeeded_build_id='456',
        step_name='step_name',
        test_name='test_name',
        test_start_msec='0')
    self._AddRowToQueryResponse(
        query_response=query_response,
        luci_project='chromium',
        luci_bucket='try',
        luci_builder='linux_chromium_rel_ng',
        legacy_master_name='tryserver.chromium.linux',
        build_id='123',
        reference_succeeded_build_id='456',
        step_name='step_name',
        test_name='test_name',
        test_start_msec='0')

    mocked_client = mock.Mock()
    mocked_get_client.return_value = mocked_client
    mocked_client.jobs().query().execute.return_value = query_response

    QueryAndStoreFlakes()

    all_flakes = Flake.query().fetch()
    self.assertEqual(1, len(all_flakes))

    all_flake_occurrences = CQFalseRejectionFlakeOccurrence.query().fetch()
    self.assertEqual(1, len(all_flake_occurrences))
    self.assertEqual(all_flakes[0], all_flake_occurrences[0].key.parent().get())

  # TODO: add more tests.