# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from gae_libs.http.http_client_appengine import HttpClientAppengine
from infra_api_clients.codereview.rietveld import Rietveld
from infra_api_clients.codereview.gerrit import Gerrit

HTTP_CLIENT = HttpClientAppengine()


def GetCodeReviewForReview(review_server_host, code_review_settings=None):
  """Returns an instance of CodeReview implementation or None if unknown."""
  if not review_server_host:
    return None

  if IsCodeReviewRietveld(review_server_host, code_review_settings):
    return Rietveld(review_server_host)
  elif IsCodeReviewGerrit(review_server_host, code_review_settings):
    return Gerrit(review_server_host)
  return None


def IsCodeReviewRietveld(review_server_host, code_review_settings=None):
  settings = code_review_settings or {}
  if review_server_host in settings.get('rietveld_hosts',
                                        ['codereview.chromium.org']):
    return True
  return False


def IsCodeReviewGerrit(review_server_host, code_review_settings=None):
  settings = code_review_settings or {}
  if review_server_host in settings.get('gerrit_hosts',
                                        ['chromium-review.googlesource.com']):
    return True
  return False
