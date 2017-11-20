# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock
import unittest
from mock import patch

from google.protobuf import timestamp_pb2

from infra.libs.bigquery import helper
from infra.libs.bigquery.test import testmessage_pb2


class TestBigQueryHelper(unittest.TestCase):
  def setUp(self):
    super(TestBigQueryHelper, self).setUp()
    bq_client = mock.Mock()
    self.bq_helper = helper.BigQueryHelper(bq_client)

    self.dataset_id = 'test_dataset'
    self.table_id = 'test_table'
    self.table = bq_client.get_table(
        bq_client.dataset(self.dataset_id).table(self.table_id))
    self.mock_create_rows = bq_client.create_rows
    self.mock_create_rows.return_value = None

  def test_send_rows(self):
    rows = [tuple('a'), tuple('b'), tuple('c')]
    self.bq_helper.send_rows(self.dataset_id, self.table_id, rows)
    self.mock_create_rows.assert_any_call(self.table, rows)

  def test_send_rows_unsupported_type(self):
    with self.assertRaises(helper.UnsupportedTypeError):
      self.bq_helper.send_rows(self.dataset_id, self.table_id, [{}])

  def test_send_rows_with_message(self):
    msg = testmessage_pb2.TestMessage()
    msg.name = 'test_name'
    rows = [msg]
    self.bq_helper.send_rows(self.dataset_id, self.table_id, rows)
    expected_rows_arg = [tuple([unicode('test_name'), None, [], []])]
    self.mock_create_rows.assert_any_call(self.table, expected_rows_arg)

  def test_send_rows_with_errors(self):
    rows = [tuple('a'), tuple('b'), tuple('c')]
    self.mock_create_rows.return_value = [
        {
            'index': 0,
            'errors': ['some err'],
        },
    ]
    with self.assertRaises(helper.BigQueryInsertError):
      self.bq_helper.send_rows(self.dataset_id, self.table_id, rows)

  def test_row_from_message(self):
    msg = testmessage_pb2.TestMessage()
    msg.name = 'test_name'
    ts_pb = timestamp_pb2.Timestamp()
    ts_dt = ts_pb.ToDatetime()
    msg.nesteds.extend([
        testmessage_pb2.NestedMessage(),
        testmessage_pb2.NestedMessage(),
    ])
    msg.nesteds[0].timestamps.extend([ts_pb, ts_pb])
    row = self.bq_helper.row_from_message(msg)
    expected = tuple([
        'test_name',
        None,
        [],
        [
            {'timestamps': [ts_dt, ts_dt]},
            {'timestamps': []},
        ],
    ])
    self.assertEqual(row, expected)


if __name__ == '__main__':
  unittest.main()
