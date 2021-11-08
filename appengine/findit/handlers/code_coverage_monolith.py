# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""This module is to process the code coverage metadata.

The code coverage data format is defined at:
https://chromium.googlesource.com/infra/infra/+/refs/heads/master/appengine/findit/model/proto/code_coverage.proto.
"""

import collections
import datetime
import json
import logging
import re
import time
import urlparse
import zlib

import cloudstorage

from google.appengine.api import taskqueue
from google.appengine.api import users
from google.appengine.ext import ndb
from google.appengine.runtime import apiproxy_errors
from google.protobuf.field_mask_pb2 import FieldMask
from google.protobuf import json_format

from common import constants
from common import monitoring
from common.findit_http_client import FinditHttpClient
from common.waterfall.buildbucket_client import GetV2Build
from gae_libs.appengine_util import IsInternalInstance
from gae_libs.caches import PickledMemCache
from gae_libs.dashboard_util import GetPagedResults
from gae_libs.handlers.base_handler import BaseHandler, Permission
from gae_libs.gitiles.cached_gitiles_repository import CachedGitilesRepository
from handlers.code_coverage import utils
from libs.cache_decorator import Cached
from libs.deps import chrome_dependency_fetcher
from libs.time_util import ConvertUTCToPST
from model import entity_util
from model.proto.gen.code_coverage_pb2 import CoverageReport
from model.code_coverage import CoverageReportModifier
from model.code_coverage import DependencyRepository
from model.code_coverage import PostsubmitReport
from model.code_coverage import FileCoverageData
from model.code_coverage import PresubmitCoverageData
from model.code_coverage import SummaryCoverageData
from services.code_coverage import code_coverage_util
from services.code_coverage import files_absolute_coverage
from services.code_coverage import referenced_coverage
from services import bigquery_helper as bq
from services import test_tag_util
from waterfall import waterfall_config

class CreateReferencedCoverageMetricsCron(BaseHandler):
  PERMISSION_LEVEL = Permission.APP_SELF

  def _GetSourceBuilders(self):
    """Returns CI builders for which coverage metrics are to be generated."""
    return [
        'linux-code-coverage', 'mac-code-coverage', 'win10-code-coverage',
        'android-code-coverage', 'android-code-coverage-native',
        'ios-simulator-code-coverage', 'linux-chromeos-code-coverage',
        'linux-code-coverage_unit', 'mac-code-coverage_unit',
        'win10-code-coverage_unit', 'android-code-coverage_unit',
        'android-code-coverage-native_unit', 'ios-simulator-code-coverage_unit',
        'linux-chromeos-code-coverage_unit'
    ]

  def HandleGet(self):
    modifier_id = utils.GetActiveReferenceCommit(
        server_host='chromium.googlesource.com', project='chromium/src')
    if modifier_id:
      for builder in self._GetSourceBuilders():
        url = '/coverage/task/referenced-coverage?modifier_id=%d&builder=%s' % (
            modifier_id, builder)
        taskqueue.add(
            method='GET',
            queue_name=constants.REFERENCED_COVERAGE_QUEUE,
            target=constants.CODE_COVERAGE_BACKEND,
            url=url)
    return {'return_code': 200}


class CreateReferencedCoverageMetrics(BaseHandler):
  PERMISSION_LEVEL = Permission.APP_SELF

  def HandleGet(self):
    modifier_id = int(self.request.get('modifier_id'))
    builder = self.request.get('builder')
    referenced_coverage.CreateReferencedCoverage(modifier_id, builder)
    return {'return_code': 200}
