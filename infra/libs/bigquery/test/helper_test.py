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
    now = lambda: 0
    bq_client = mock.Mock()
    self.bq_helper = helper.BigQueryHelper(bq_client, now=now)

    self.dataset_id = 'test_dataset'
    self.table_id = 'test_table'
    self.mock_insert_data = bq_client.dataset(self.dataset_id).table(
        self.table_id).insert_data
    self.mock_insert_data.return_value = None

  @patch('os.urandom', new=lambda _: '123')
  def test_generate_insert_id(self):
    s = '123'.encode('hex')
    self.assertEqual(self.bq_helper._generate_insert_id(), '%s:0:0' % s)
    self.assertEqual(self.bq_helper._generate_insert_id('prefix'), 'prefix:0:1')

  def test_send_rows(self):
    rows = [tuple('a'), tuple('b'), tuple('c')]
    self.bq_helper.send_rows(self.dataset_id, self.table_id, rows, '1')
    self.mock_insert_data.assert_any_call(rows,
                                          ['1:0:%s' % i for i in range(3)])

  def test_send_rows_unsupported_type(self):
    with self.assertRaises(helper.UnsupportedTypeError):
      self.bq_helper.send_rows(self.dataset_id, self.table_id, [{}], '1')

  def test_send_rows_with_message(self):
    msg = testmessage_pb2.TestMessage()
    msg.name = 'test_name'
    rows = [msg]
    self.bq_helper.send_rows(self.dataset_id, self.table_id, rows, '1')
    expected_rows_arg = [tuple([unicode('test_name'), None, [], []])]
    self.mock_insert_data.assert_any_call(expected_rows_arg, ['1:0:0'])

  @patch('os.urandom', new=lambda _: '123')
  def test_send_rows_without_ids(self):
    s = '123'.encode('hex')
    rows = [tuple('a'), tuple('b'), tuple('c')]
    expected_row_ids = ['%s:0:%d' % (s, i) for i in range(3)]
    self.bq_helper.send_rows(self.dataset_id, self.table_id, rows)
    self.mock_insert_data.assert_any_call(rows, expected_row_ids)

  def test_send_rows_with_errors(self):
    rows = [tuple('a'), tuple('b'), tuple('c')]
    self.mock_insert_data.return_value = [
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
