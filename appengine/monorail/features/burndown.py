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


class BurndownComponentQuery(jsonfeed.InternalTask):
  """Fire off a query on issue snapshot by component."""

  def HandleRequest(self, mr):
    services = self.app.config.get('services')

    with work_env.WorkEnv(mr, services) as we:
      start_date = datetime(2018, 1, 1)
      end_date = datetime(2018, 2, 1)
      daily_results_query = we.BurndownQuery(start_date, end_date)

    # TODO(CL): Vectorize daily_results so we don't send as much
    return daily_results_query
