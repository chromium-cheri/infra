# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


# TODO(http://crbug.com/660462): this needs to actually do something.
# pylint: disable=E0711, W0613, R0201
class CodeReview(object):
  """An interface to interact with code review."""

  def PostMessage(self, codereview_url, message):
    """Posts the given message to the CL codereview of the specified url.

    Args:
      codereview_url(str): The url to a CL codereview.
      message(str): The message to be posted to the codereview.
    """
    raise NotImplementedError()

  def CreateRevert(self, server_url, change_id, patchset_id=None):
    """Creates a revert CL for the given issue and patchset.

    Args:
      server_url (str): The url of the code-review server. eg:
          https://codereview.chromium.org or
          https://chromium-review.googlesource.com
      change_id (str or int): The change id on Gerrit or the issue id on
          Rietveld to create the revert for.
      patchset_id (int): The patchset id on Rietveld to create the revert for.
          Optional for Gerrit.

    Returns:
      The change id (or issue id) of the revert CL, or None upon failures.
    """
    raise NotImplementedError()
