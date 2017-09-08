# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


class TryBotException(Exception):
  pass


class ReproduceToolError(TryBotException):

  def __init__(self, exit_code, message=''):
    message = 'Reproduce tool error with exit code %d\n%s' % (exit_code,
                                                              message)
    super(ReproduceToolError, self).__init__(message)
    self.exit_code = exit_code
