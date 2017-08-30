# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock
import unittest

from mock import patch
from infra.libs.bigquery import helper


class TestBigQueryHelper(unittest.TestCase):
  def setUp(self):
    super(TestBigQueryHelper, self).setUp()
    now = lambda: 0
    self.bq_helper = helper.BigQueryHelper(now=now)

    self.bq_client = mock.Mock()
    self.dataset_id = 'test_dataset'
    self.table_id = 'test_table'
    self.mock_insert_data = self.bq_client.dataset(self.dataset_id).table(
        self.table_id).insert_data
    self.mock_insert_data.return_value = None

  @patch('os.getpid', new=lambda: 123)
  def test_generate_insert_id(self):
    self.assertEqual(self.bq_helper.generate_insert_id(), ':123:0:0')
    self.assertEqual(self.bq_helper.generate_insert_id('prefix'),
                     'prefix:123:0:1')

  def test_send_rows(self):
    rows = ['a', 'b', 'c']
    row_ids = [1, 2, 3]
    self.bq_helper.send_rows(self.bq_client, self.dataset_id, self.table_id,
                             rows, row_ids)
    self.mock_insert_data.assert_any_call(rows, row_ids)

  @patch('os.getpid', new=lambda: 123)
  def test_send_rows_without_ids(self):
    rows = ['a', 'b', 'c']
    expected_row_ids = [':123:0:0', ':123:0:1', ':123:0:2']
    self.bq_helper.send_rows(self.bq_client, self.dataset_id, self.table_id,
                             rows)
    self.mock_insert_data.assert_any_call(rows, expected_row_ids)

  def test_send_rows_with_errors(self):
    rows = ['a', 'b', 'c']
    self.mock_insert_data.return_value = [
        {
            'index': 0,
            'errors': ['some err'],
        },
    ]
    with self.assertRaises(helper.BigQueryInsertError):
      self.bq_helper.send_rows(self.bq_client, self.dataset_id, self.table_id,
                               rows)

  def test_send_rows_no_client(self):
    rows = ['a']
    self.bq_helper.send_rows(None, self.dataset_id, self.table_id, rows)
    self.mock_insert_data.assert_not_called()


if __name__ == '__main__':
  unittest.main()
