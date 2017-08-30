# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import os
import threading
import time


class BigQueryHelper(object):
  """BigQueryHelper helps with some common BigQuery tasks."""
  def __init__(self, now=time.time):
    # httplib2 can cause SSL errors when multiple threads use the same
    # connection. Use lock to prevent that.
    self._lock = threading.RLock()
    self._now = now
    self._id_counter = 0

  def generate_insert_id(self, prefix=None):
    """Used by BigQuery for deduplicating upload attempts."""
    with self._lock:
      insert_id = '%s:%s:%s:%d' % (prefix if prefix else '', os.getpid(),
                                   self._now(), self._id_counter)
      self._id_counter += 1
    return insert_id

  def send_rows(self, bq_client, dataset_id, table_id, rows, row_ids=None):
    """
      bq_client: an instance of google.cloud.bigquery.client.Client
      rows: list of tuples, one tuple per row. Each tuple should contain data of
        the correct type for each schema field on the current table and in the
        same order as the schema fields.
      row_ids: list of strings, one per row. used by bigquery to deduplicate
        upload attempts.
    """
    if bq_client is None:
      logging.error('send_rows called with null BigQuery client')
      return
    if row_ids is None or len(rows) != len(row_ids):
      row_ids = [self.generate_insert_id() for _ in rows]
    with self._lock:
      table = bq_client.dataset(dataset_id).table(table_id)
      table.reload(bq_client)
      insert_errors = table.insert_data(rows, row_ids)
    if insert_errors:
      logging.error('Failed to send event to bigquery: %s', insert_errors)
      raise BigQueryInsertError(insert_errors)


class BigQueryInsertError(Exception):
  """
  Handles errors from insert_data() calls on BigQuery tables.

  insert_errors is in the form of a list of mappings, where each mapping
  contains an "index" key corresponding to a row and an "errors" key.
  """
  def __init__(self, insert_errors):
    message = self._construct_message(insert_errors)
    super(BigQueryInsertError, self).__init__(message)

  @staticmethod
  def _construct_message(insert_errors):
    message = ""
    for row_mapping in insert_errors:
      index = row_mapping.get('index')
      errs = row_mapping.get('errors')
      for err in errs:
        message += "Error inserting row %d: %s\n" % (index, err)
    return message
