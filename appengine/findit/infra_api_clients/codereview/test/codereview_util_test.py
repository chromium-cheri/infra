# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from infra_api_clients.codereview import codereview_util
from infra_api_clients.codereview.rietveld import Rietveld
from infra_api_clients.codereview.gerrit import Gerrit
from waterfall.test.wf_testcase import WaterfallTestCase


class CodeReviewUtilTest(WaterfallTestCase):

  def testGetCodeReviewForReviewOnRietveld(self):
    review_url = 'https://codereview.chromium.org/1234'
    codereview = codereview_util.GetCodeReviewForReview(review_url)
    self.assertTrue(isinstance(codereview, Rietveld))
    self.assertEqual('codereview.chromium.org', codereview._server_hostname)

  def testGetCodeReviewForReviewOnGerrit(self):
    review_url = 'https://chromium-review.googlesource.com/c/1234'
    codereview = codereview_util.GetCodeReviewForReview(review_url)
    self.assertIsInstance(codereview, Gerrit)

  def testGetCodeReviewForInvalidReviewUrl(self):
    self.assertIsNone(codereview_util.GetCodeReviewForReview(None))

  def testGetChangeIdForReviewOnRietveld(self):
    review_url = 'https://codereview.chromium.org/1234'
    change_id = codereview_util.GetChangeIdForReview(review_url)
    self.assertEqual('1234', change_id)

  def testGetChangeIdForReviewOnGerrit(self):
    review_url = 'https://chromium-review.googlesource.com/c/1234'
    with self.assertRaises(NotImplementedError):
      codereview_util.GetChangeIdForReview(review_url)

  def testGetChangeIdForInvalidReviewUrl(self):
    self.assertIsNone(codereview_util.GetChangeIdForReview(None))

  def testGetChangeIdBadLink(self):
    self.assertIsNone(
        codereview_util.GetChangeIdForReview('https://badurl.code/911666'))

  def testGetCodeReviewUrlForChangeId(self):
    gerrit_change_id = 'I55c11525204d1bb4941f11f091f852352d9f7f28'
    gerrit_codereview_url = codereview_util.GetCodeReviewUrlForChangeId(
        gerrit_change_id)
    self.assertIn('chromium-review.googlesource.com', gerrit_codereview_url)

    rietveld_change_id = '2649773010'
    rietveld_codereview_url = codereview_util.GetCodeReviewUrlForChangeId(
        rietveld_change_id)
    self.assertIn('codereview.chromium.org', rietveld_codereview_url)
