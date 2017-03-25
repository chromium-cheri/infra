# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from gae_libs.http.http_client_appengine import HttpClientAppengine
from infra_api_clients.codereview.rietveld import Rietveld
from infra_api_clients.codereview.gerrit import Gerrit
from waterfall import waterfall_config

HTTP_CLIENT = HttpClientAppengine()

def GetCodeReviewForReview(review_server_host):
  """Returns an instance of CodeReview implementation or None if unknown."""
  if not review_server_host:
    return None

  settings = waterfall_config.GetCodeReviewSettings() or {}
  # TODO(robertocn): remove these hardcoded hostnames when the config is set.
  if review_server_host in settings.get(
      'rietveld_hosts', ['codereview.chromium.org']):
    return Rietveld(review_server_host)
  elif review_server_host in settings.get(
      'gerrit_hosts', ['chromium-review.googlesource.com']):
    return Gerrit(review_server_host)
  return None
