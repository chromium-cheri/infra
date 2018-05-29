# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb

class CqFalseRejectionFlakeOccurrence(ndb.model):
  """Tracks a flake occurrence that caused CQ false rejections."""

