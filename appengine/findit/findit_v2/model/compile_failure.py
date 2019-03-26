# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb

from findit_v2.model.gitiles_commit import GitlesCommit
from findit_v2.model.luci_build import BaseFailureBuild





class CompileFailureBuild(BaseFailureBuild):
  """Class for a build with compile failures."""
  failure = ndb.StructuredProperty(
    CompileFailure, required=True, repeated=True, indexed=False)
