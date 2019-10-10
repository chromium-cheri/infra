# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime

from google.appengine.ext import ndb

from findit_v2.model.gitiles_commit import Culprit


class CulpritAction(ndb.Model):

  # Each action is related to exactly one culprit. Its ancestor path is
  # ['Culprit', <Culprit Key>, 'CulpritAction', DEFAULT_ID]
  DEFAULT_ID = 1

  # Values for action_type.
  REVERT = 1
  CULPRIT_NOTIFIED = 2

  VALID_ACTION_TYPES = [
      REVERT,
      CULPRIT_NOTIFIED,
  ]

  action_type = ndb.IntegerProperty(required=True, choices=VALID_ACTION_TYPES)
  revert_committed = ndb.BooleanProperty(required=True, default=False)
  revert_cl = ndb.StringProperty(required=False)
  timestamp = ndb.DateTimeProperty(required=True, auto_now_add=True)

  @classmethod
  def Create(cls, culprit, action_type, revert_committed=False, revert_cl=None):
    key = ndb.Key(Culprit, culprit.key.id(), cls, cls.DEFAULT_ID)
    return cls(
        key=key,
        action_type=action_type,
        revert_committed=revert_committed,
        revert_cl=revert_cl)

  @classmethod
  def GetActionForCulprit(cls, culprit):
    """Gets the action taken for the given culprit, if any."""
    return ndb.Key(Culprit, culprit.key.id(), cls, cls.DEFAULT_ID).get()

  @classmethod
  def GetRecentActionsByType(cls,
                             action_type,
                             revert_committed=False,
                             time_delta=datetime.timedelta(days=1)):
    """Gets the actions of the given type taken most recently (24 hr default).

    Args:
      action_type: One of {CulrpitAction.REVERT, CulpritAction.CULPRIT_NOTIFIED}
      revert_committed (bool): In the case of CulpritAction.REVERT whether the
          revert was automatically committed.
      time_delta (datetime.timedelta): How far back to look for actions.
    """
    return cls.query(
        cls.action_type == action_type,
        cls.revert_committed == revert_committed,
        cls.timestamp > datetime.datetime.utcnow() - time_delta).fetch()
