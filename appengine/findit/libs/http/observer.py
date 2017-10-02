# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging


class HttpObserverBase(object):
  """A modifying observer for http clients.

  This is a base class for observers that can intercept and modify:
    - A request before it is made
    - A response before it is returned to the caller
    - An exception before it is raised to the caller

  It is expected that the caller will use the returned values for each of these
  methods instead of the ones originally sent to them.
  """

  def OnRequest(self, request):
    return request

  def OnResponse(self, request, response):
    _ = request
    return response

  def OnException(self, request, exception):
    _ = request
    return exception


class LoggingObserver(HttpObserverBase):
  """A minimal observer that logs status code and url."""

  def OnResponse(self, request, response):
    logging.info('got response %d for url %s',
                 response.get('status_code', 0), request.get('url'))
    return super(LoggingObserver, self).OnResponse(request, response)

  def OnException(self, request, exception):
    logging.warning('got exception "%s" for url %s', exception.message,
                    request.get('url'))
    return super(LoggingObserver, self).OnException(request, exception)
