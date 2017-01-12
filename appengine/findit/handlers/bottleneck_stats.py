# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import datetime
import re

from google.appengine.ext import ndb

from common.base_handler import BaseHandler, Permission
from libs import time_util
from model.wf_analysis import WfAnalysis
from waterfall.analyze_build_failure_pipeline import (
    AnalyzeBuildFailurePipeline)
from pipeline_utils.appengine_third_party_pipeline_python_src_pipeline \
    import pipeline as pipeline


now = time_util.GetUTCNow()
DEFAULT_PERIOD = now - datetime.timedelta(days=30), now


class BottleneckStats(BaseHandler):
  PERMISSION_LEVEL = Permission.ANYONE

  def _timesFromPipeline(self, pid):
    #ab_pipeline = AnalyzeBuildFailurePipeline.from_id(pid)
    result = []
    status_tree = pipeline.get_status_tree(pid)
    for child_pid, child_status in status_tree.get('pipelines', {}).iteritems():
      result.extend([
          child_pid,
          child_status['classPath'],
          child_status.get('startTimeMs'),
          child_status.get('endTimeMs')])
    return result


  def _isOfInterest(self, v):
    # TODO: filter based on parameters
    return True

  def _addStat(self, s):
    """Accumulates statistics for one Analysis instance"""
    self.stats.append(s)

  def _getTimes(self, a):
    """Obtains times of interest from a WfAnalysis instance."""
    pipeline_root = re.search(r'(?<=root\=)[^&]*',
                              a.pipeline_status_path).group(0)
    result = [
        a.build_start_time,
        a.request_time,
        a.start_time,
        a.end_time,
        a.updated_time,
        a.result_status,
    ]
    result.extend(self._timesFromPipeline(pipeline_root))
    return result

  def HandleGet(self):
    """Gets stats for the specified(or default) period."""
    # TODO: Read period from parameters
    period = DEFAULT_PERIOD
    self.stats = [['some data', 'where', 'headers', 'should', 'be']]
    # Pull Analyses
    q = WfAnalysis.query(ndb.AND(
        WfAnalysis.build_start_time >= period[0],
        WfAnalysis.build_start_time < period[1]))
    for v in q.order(-WfAnalysis.build_start_time).fetch(100):
      if self._isOfInterest(v):
        self._addStat(self._getTimes(v))
    return {'template': 'bottleneck.html', 'data': {'rows':self.stats}}


