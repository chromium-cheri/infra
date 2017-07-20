# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Helper functions for updating culprits (WfSuspectedCL, FlakeCulprit)."""
from google.appengine.ext import ndb

from libs import time_util


@ndb.transactional
def UpdateCulpritNotificationStatus(culprit_urlsafe_key, new_status):
  """Updates a culprit (WfSuspectedCL, FalkeCulprit)'s status.

  Args:
    culprit_urlsafe_key (str): A urlsafe key corresponding to the culprit to
        update.
  """
  culprit = ndb.Key(urlsafe=culprit_urlsafe_key).get()
  assert culprit

  culprit.cr_notification_status = new_status
  if culprit.cr_notified:
    culprit.cr_notification_time = time_util.GetUTCNow()
  culprit.put()
