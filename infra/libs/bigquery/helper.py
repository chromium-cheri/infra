# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import os
import threading
import time

from google.protobuf import message as message_pb
from google.protobuf import timestamp_pb2


class BigQueryHelper(object):
  """BigQueryHelper is a thread safe helper for some common BigQuery tasks."""

  def __init__(self, bq_client, now=time.time):
    """bq_client: an instance of google.cloud.bigquery.client.Client"""
    self._bq_client = bq_client
    self._now = now

    self._lock = threading.RLock()
    self._id_counter = 0

  def _generate_insert_id(self, prefix=None):
    """Used by BigQuery for deduplicating upload attempts.

      prefix: used to ensure uniqueness between different processes
    """
    with self._lock:
      insert_id = '%s:%s:%d' % (prefix or os.urandom(4).encode('hex'),
                                self._now(), self._id_counter)
      self._id_counter += 1
    return insert_id

  @staticmethod
  def row_from_message(msg, nested=False):
    """Returns a row formatted for google.cloud.bigquery.table.insert_data().

      msg: an instance of google.protobuf.message.Message corresponding to the
        schema for the given table.

      The returned row is a tuple that contains data for each schema field on
      the current table and in the same order as the schema fields.

      RECORD fields, represented as nested messages in the protobuf, are
      formatted as dictionaries where the keys are the field names and the
      values are the corresponding values.
    """
    row = []
    field_names = []
    values = {fd.name: val for (fd, val) in msg.ListFields()}
    # ListFields returns only the fields that are set, for our return value we
    # need to know about all fields.
    for field_desc in msg.DESCRIPTOR.fields:
      field_names.append(field_desc.name)
      value = values.get(field_desc.name)
      if field_desc.label == field_desc.LABEL_REPEATED:
        row.append([] if not value else
                   [BigQueryHelper._get_value(elem) for elem in value])
      else:
        row.append(BigQueryHelper._get_value(value))
    if nested:
      return dict(zip(field_names, row))
    return tuple(row)

  @staticmethod
  def _get_value(value):
    if isinstance(value, timestamp_pb2.Timestamp):
      return value.ToDatetime()
    elif isinstance(value, message_pb.Message):
      return BigQueryHelper.row_from_message(value, nested=True)
    return value

  def send_rows(self, dataset_id, table_id, rows, prefix=None):
    """
      rows: one of the following:
        * List of tuples, one tuple per row. Each tuple should contain data of
        the correct type for each schema field on the current table and in the
        same order as the schema fields.
        * List of google.protobuf.message.Message instances.

      Please use google.protobuf.message.Message instances moving forward.
      Tuples will be deprecated.
    """
    for i, row in enumerate(rows):
      if isinstance(row, tuple):
        continue
      elif isinstance(row, message_pb.Message):
        rows[i] = BigQueryHelper.row_from_message(row)
      else:
        raise UnsupportedTypeError(type(row).__name__)
    with self._lock:
      row_ids = [self._generate_insert_id(prefix) for _ in rows]
      table = self._bq_client.dataset(dataset_id).table(table_id)
      table.reload(self._bq_client)
      insert_errors = table.insert_data(rows, row_ids)
    if insert_errors:
      logging.error('Failed to send event to bigquery: %s', insert_errors)
      raise BigQueryInsertError(insert_errors)


class UnsupportedTypeError(Exception):
  """BigQueryHelper only supports row representations described by send_rows.

    row_type: string representation of type.
  """
  def __init__(self, row_type):
    msg = 'Unsupported row type for BigQueryHelper.send_rows: %s' % row_type
    super(UnsupportedTypeError, self).__init__(msg)


class BigQueryInsertError(Exception):
  """Error from insert_data() call on BigQuery tables.

  insert_errors is in the form of a list of mappings, where each mapping
  contains an "index" key corresponding to a row and an "errors" key.
  """
  def __init__(self, insert_errors):
    message = self._construct_message(insert_errors)
    super(BigQueryInsertError, self).__init__(message)

  @staticmethod
  def _construct_message(insert_errors):
    message = ''
    for row_mapping in insert_errors:
      index = row_mapping.get('index')
      for err in row_mapping.get('errors') or []:
        message += "Error inserting row %d: %s\n" % (index, err)
    return message
