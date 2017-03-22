# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import urlparse

from google.appengine.api import urlfetch

from gae_libs.http.http_client_appengine import HttpClientAppengine
from infra_api_clients.codereview.rietveld import Rietveld
from infra_api_clients.codereview.gerrit import Gerrit
from model.wf_config import FinditConfig

HTTP_CLIENT = HttpClientAppengine()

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
  """Attempts to compose a url to the change based on the change_id.

  This function iterates over the available hosts for the appropriate change
  type: int for Rietveld, and str for Gerrit. It returns the first composed URL
  that returns an HTTTP 200 status code.

  Args:
    change_id: The change id for a code review.
  Returns:
    A URL to the code review. None if not found.
  """
  settings = FinditConfig().Get().code_review_settings
  try:
    int(change_id)
    rietveld_hosts = settings.get('rietveld_hosts')
    for host in rietveld_hosts:
      rietveld = Rietveld(host)
      url = rietveld.GetCodeReviewUrl(change_id)
      try:
        status, _content = HTTP_CLIENT.Get(url)
        if status == 200:
          return url
        logging.warning('URL %s returned status %d', url, status)
      except urlfetch.Error:  # pragma: no cover
        continue
  except ValueError:  # Can't cast change_id to int, try gerrit.
    gerrit_hosts = settings.get('gerrit_hosts')
    for host in gerrit_hosts:
      gerrit = Gerrit(host)
      url = gerrit.GetCodeReviewUrl(change_id)
      try:
        status, _content = HTTP_CLIENT.Get(url)
        if status == 200:
          return url
        logging.warning('URL %s returned status %d', url, status)
      except urlfetch.Error:  # pragma: no cover
        continue
  logging.warning('change_id %s was not found', change_id)
  return None
