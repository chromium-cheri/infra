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


class BurndownComponentQuery(webapp2.RequestHandler):
  """Fire off a query on issue snapshot by component."""

  def get(self):
    user_id = 2507136630L # test@example.com
    cnxn = sql.MonorailConnection()
    services = self.app.config.get('services')
    mr = monorailrequest.MonorailRequestBase(
        services=services, user_id=user_id, cnxn=cnxn)

    with work_env.WorkEnv(mr, services) as we:
      start_date = datetime(2017, 1, 1)
      end_date = datetime(2018, 1, 1)
      we.BurndownQuery(start_date, end_date)

    self.response.write('hey')
