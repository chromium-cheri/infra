# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from findit_v2.model.base_luci_analysis import BaseLuciAnalysis
from libs import analysis_status
from waterfall.test import wf_testcase


class BaseAnalysisTest(wf_testcase.WaterfallTestCase):

  def testCreateBaseAnalysis(self):
    build_id = 87654321
    BaseLuciAnalysis.Create('chromium', 'ci', 'Linux Builder', build_id,
                            'chromium.googlesource.com', 'chromium/src',
                            'refs/heads/master', 'last_pass_git_hash', 65432,
                            'first_failure_git_hash', 65450,
                            'findit_variables').put()

    analysis = BaseLuciAnalysis.get_by_id(build_id)
    self.assertIsNotNone(analysis)
    self.assertEqual(analysis.status, analysis_status.PENDING)
