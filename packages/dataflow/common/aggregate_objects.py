# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


class BigQueryObject(object):
  """A BigQueryObject holds data that will be read from/written to BigQuery."""

  @staticmethod
  def get_bigquery_attributes():
    """Returns a list of attributes that exist in the BigQuery schema.

       These attributes should be strings.
    """
    raise NotImplementedError()

  def as_bigquery_row(self):
    """Returns data in a suitable format for writing to BigQuery.

       The default behavior constructs a dictionary from the attributes listed
       by get_bigquery_attributes and their values. This behavior can be
       overridden.
    """
    return {attr: self.__dict__.get(attr)
            for attr in self.get_bigquery_attributes()}


class CQAttempt(BigQueryObject):
  """A CQAttempt represents a single CQ attempt.

     It is created by aggregating all CQ events for a given attempt.
  """
  def __init__(self):
    self.attempt_start_msec = None

    self.first_start_msec = None
    self.patch_committed_msec = None
    self.patch_started_to_commit_msec = None
    self.first_stop_msec = None

    self.last_start_msec = None
    self.last_stop_msec = None

    self.committed = False
    self.was_throttled = False
    self.waited_for_tree = False

  @staticmethod
  def get_bigquery_attributes():
    return [
        'attempt_start_msec',
        'first_start_msec',
        'last_start_msec',
        'committed',
        'first_stop_msec',
        'last_stop_msec',
        'was_throttled',
        'waited_for_tree',
    ]
