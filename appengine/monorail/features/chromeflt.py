# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Classes to handle cron requests to approve/punt Chrome feature issues."""

from framework import jsonfeed

class ApproveChromeFeatures(jsonfeed.InternalTask):

  """Add launch labels to approved Chrome feature launch tracking issues."""

  def HandleRequest(self, mr):
    """TODO(jojwang):monorail:3606"""
    pass
