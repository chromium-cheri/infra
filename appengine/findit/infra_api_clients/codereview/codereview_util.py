# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import urlparse

from infra_api_clients.codereview.rietveld import Rietveld
from infra_api_clients.codereview.gerrit import Gerrit
from model.wf_config import FinditConfig


def GetCodeReviewForReview(review_url):
  """Returns an instance of CodeReview implementation or None if unknown."""
  if not review_url:
    return None
  u = urlparse.urlparse(review_url)
  settings = FinditConfig().Get().code_review_settings
  # TODO(robertocn): remove these hardcoded hostnames when the config is set.
  if u.netloc in settings.get('rietveld_hosts', ['codereview.chromium.org']):
    return Rietveld(u.netloc)
  elif u.netloc in settings.get(
      'gerrit_hosts', ['chromium-review.googlesource.com']):
    return Gerrit(u.netloc)
  return None


def GetChangeIdForReview(review_url):
  """Returns the change id or issue number of the review or None if unknown."""
  if not review_url:
    return None
  codereview_instance = GetCodeReviewForReview(review_url)
  if not codereview_instance:
    return None
  return codereview_instance.GetChangeIdForReview(review_url)


def GetCodeReviewUrlForChangeId(change_id):
  settings = FinditConfig().Get().code_review_settings
  try:
    int(change_id)
    rietveld_host = settings.get(
        'rietveld_hosts', ['codereview.chromium.org'])[0]
    rietveld = Rietveld(rietveld_host)
    return rietveld.GetCodeReviewUrl(change_id)
  except ValueError:  # Can't cast change_id to int, try gerrit.
    gerrit_host = settings.get(
      'gerrit_hosts', ['chromium-review.googlesource.com'])[0]
    gerrit = Gerrit(gerrit_host)
    return gerrit.GetCodeReviewUrl(change_id)
