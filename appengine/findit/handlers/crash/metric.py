# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from gae_libs.handlers.base_handler import BaseHandler, Permission
from model.crash.cracas_crash_analysis import CracasCrashAnalysis

class Metric(BaseHandler):
  PERMISSION_LEVEL = Permission.CORP_USER

  def HandleGet(self):
    self.response.write('<b>Metrics for crashes from Cracas (chromecrash/)</b><br><br>')
    suspect_num = CracasCrashAnalysis.query(
        CracasCrashAnalysis.found_suspects == True).count()
    self.response.write('# of identified suspects: %s<br>' % suspect_num)
    regression_range_num = CracasCrashAnalysis.query(
        CracasCrashAnalysis.has_regression_range == True).count()
    self.response.write('# of identified regression ranges: %s<br>' % regression_range_num)
    components_num = CracasCrashAnalysis.query(
        CracasCrashAnalysis.found_components == True).count()
    self.response.write('# of suggested component to file bug with: %s<br>' % components_num)
    analysis_num = CracasCrashAnalysis.query().count()
    self.response.write('# of analyzed unique crashes: %s<br>' % analysis_num)
