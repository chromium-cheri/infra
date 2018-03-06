# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

import logging
import webapp2
import json

from datetime import date, datetime, timedelta

from businesslogic import work_env
from framework import framework_constants
from framework import jsonfeed
from framework import monorailrequest
from framework import sql


class SnapshotCounts(jsonfeed.InternalTask):
  """Handles IssueSnapshot queries.

  URL params:
    bucketby: One of (label, component). Defines the second dimension for
      bucketing IssueSnapshot counts.
    start_timestamp: Beginning of date range, e.g. 1514764800
    end_timestamp: End of date range, e.g. 1517443200
    more... TODO(CL)

  Output:
    A JSON response with the following structure:
    {
      TODO(CL)
    }
  """

  def HandleRequest(self, mr):
    bucketby = mr.GetParam('bucketby') or 'label'
    start_timestamp = int(mr.GetParam('start_timestamp'))
    end_timestamp = mr.GetParam('end_timestamp')
    if end_timestamp:
      end_timestamp = int(mr.GetParam('end_timestamp'))
    label_prefix = mr.GetParam('label_prefix')

    # TODO(CL): Unit test these
    # TODO(CL): Is there a standard way to return errors? Maybe part of pRPC?
    if not start_timestamp:
      return { 'error': 'start_timestamp required.' }
    if end_timestamp and start_timestamp > end_timestamp:
      return { 'error': 'end_timestamp must be greater than start_timestamp.' }
    if bucketby == 'label' and not label_prefix:
      return { 'error': 'label_prefix required when bucketing by label.' }

    if not end_timestamp:
      end_timestamp = start_timestamp + framework_constants.SECS_PER_DAY

    daily_results = []

    # TODO(CL): Unit test this date range
    with work_env.WorkEnv(mr, self.services) as we:
      for day_start in range(start_timestamp, end_timestamp,
                             framework_constants.SECS_PER_DAY):
        counts = we.SnapshotCountsQuery(day_start, bucketby, label_prefix)
        daily_results.append((day_start, counts))

    unique_names, daily_results_vectors = self._vectorizeResults(daily_results)

    return {
      'columns': ['Date'] + unique_names,
      'daily_results': daily_results_vectors,
    }

  def _vectorizeResults(self, daily_results):
    """Take a list of dicts and squashes them into lists.

    Useful in order to reduce duplication in the response we send to a client.

    TODO(jeffcarp): Is this optimization worth the extra code?
      For large responses it might be.

    Args:
      daily_results (list): A list of: [
        (timestamp1, ((name_1, count), (name_2, count))),
        (timestamp2, ((name_1, count), (name_3, count)))
      ]

    Returns:
      1. A list of unique names, e.g. [name_1, name_2, name_3].
      2. A list of: [
        (timestamp1, (name1_count, name2_count, name3_count))),
        (timestamp2, (name1_count, name2_count, name3_count))),
      ]
      Where the size and order of the counts corresponds directly to the first
      return value.
    """
    daily_results_vectors = []
    unique_name_set = set()
    for day, results in daily_results:
      for name, _ in results:
        unique_name_set.add(name)

    unique_name_list = sorted(unique_name_set)
    unique_name_to_index_dict = {}
    for index, name in enumerate(unique_name_list):
      unique_name_to_index_dict[name] = index

    daily_results_vectors = []
    for day, results in daily_results:
      daily_result_vector = [day] + [0] * len(unique_name_list)
      for name, count in results:
        name_index = unique_name_to_index_dict[name] + 1
        daily_result_vector[name_index] = count
      daily_results_vectors.append(daily_result_vector)

    return unique_name_list, daily_results_vectors
