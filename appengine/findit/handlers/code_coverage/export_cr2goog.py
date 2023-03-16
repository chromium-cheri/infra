# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json
import time

from gae_libs.handlers.base_handler import BaseHandler, Permission
from handlers.code_coverage import utils
from services import bigquery_helper

_CHROMIUM_TO_GOOGLER_MAPPING_PATH = '/cr2goog/cr2goog_full.txt'


def _GetChromiumToGooglerMapping():
  content = utils.GetFileContentFromGs(_CHROMIUM_TO_GOOGLER_MAPPING_PATH)
  assert content, ('Failed to fetch account mappings data from %s' %
                   _CHROMIUM_TO_GOOGLER_MAPPING_PATH)
  return json.loads(content)


def _GetRunId():
  return int(time.time())


class ExportCr2GoogCron(BaseHandler):
  PERMISSION_LEVEL = Permission.APP_SELF

  def HandleGet(self):
    mapping = _GetChromiumToGooglerMapping()
    run_id = _GetRunId()
    rows = [{
        'chromium': chromium,
        'google': google,
        'run_id': run_id
    } for chromium, google in mapping.items()]
    bigquery_helper.ReportRowsToBigquery(rows, 'findit-for-me',
                                         'code_coverage_summaries', 'cr2goog')
    return {'return_code': 200}
