# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

from __future__ import print_function
from __future__ import division
from __future__ import absolute_import

from framework import exceptions
from framework import paginate
from proto import secrets_pb2


def CoercePageSize(page_size, max_size, default_size=None):
  # type: (int, int, Optional[int]) -> int
  """Validates page_size and coerces it to max_size if needed.

  Args:
    page_size: The page_size requested by the user.
    max_size: the maximum page size allowed.
    default_size: the page size to use if. If not provided, max_size is used.
  Returns:
    page_size if not greater than max_size. Otherwise returns the default size
    (max_size if no default_size provided).
  Raises:
    InputException: if page_size is negative.
  """
  if page_size and page_size < 0:
    raise exceptions.InputException('`page_size` must be negative.')
  if max_size < 1:
    raise exceptions.InputException('`max_size` must be positive.')
  if default_size is not None and default_size < 1:
    raise exceptions.InputException('`default_size` must be positive.')
  if not page_size:
    return default_size or max_size
  if page_size > max_size:
    return max_size
  return page_size


class Paginator(object):
  """Class to manage API pagination.

  Paginator handles the pagination tasks and info of a single List or
  Search API method implementation, given the contents of the request.
  """

  def __init__(self, parent=None, page_size=None, order_by=None, query=None):
    # type: (Optional[str], Optional[int], Optional[str], Optional[str]) -> None
    self.request_contents = secrets_pb2.ListRequestContents(
        parent=parent, page_size=page_size, order_by=order_by, query=query)

  def GetStart(self, page_token):
    # type: (str) -> int
    """Validates a request.page_token and returns the start index for it."""
    if page_token:
      return paginate.ValidateAndParsePageToken(
          page_token, self.request_contents)
    return 0

  def GenerateNextPageToken(self, next_start):
    # type: (int) -> str
    """Generates the `next_page_token` for the API response."""
    return paginate.GeneratePageToken(self.request_contents, next_start)
