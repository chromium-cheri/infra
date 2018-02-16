# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

import logging
import webapp2
import json

from datetime import date, datetime, timedelta

from businesslogic import work_env
from framework import monorailrequest
from framework import sql
from framework import jsonfeed
from framework.exceptions import QueryTimeoutException


class BurndownComponentQuery(jsonfeed.InternalTask):
  """Fire off a query on issue snapshot by component."""

  def HandleRequest(self, mr):
    services = self.app.config.get('services')

    bucketby = mr.GetParam('bucketby') or 'label'

    with work_env.WorkEnv(mr, services) as we:
      # TODO(CL): Accept these as params
      start_date = datetime(2018, 1, 1)
      end_date = datetime(2018, 2, 1)
      try:
        daily_results = we.BurndownQuery(start_date, end_date, bucketby)
      except QueryTimeoutException:
        return { 'error': 'timeout' }

    unique_labels, daily_results_vectors = self._vectorizeResults(daily_results)

    return {
      'columns': ['Date'] + unique_labels,
      'daily_results': daily_results_vectors,
    }

  def _vectorizeResults(self, daily_results):
    """Vectorize results so we send less data."""
    daily_results_vectors = []
    unique_labels = set()
    for day, results in daily_results:
      for label, _ in results:
        unique_labels.add(label)

    unique_labels = list(unique_labels)

    daily_results_vectors = []
    for day, results in daily_results:
      daily_result_vector = [day] + [0] * len(unique_labels)
      for label, count in results:
        label_index = unique_labels.index(label) + 1
        daily_result_vector[label_index] = count
      daily_results_vectors.append(daily_result_vector)

    return unique_labels, daily_results_vectors
