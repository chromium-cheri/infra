# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import functools


class Error(Exception):
  pass


class InvalidAmendment(Error):
  pass


class TaskNotFound(Error):
  pass


class InvalidTransition(Error):
  pass


def update_task(*args, **kwargs):
  # TODO(fancl): Implement this!
  del args
  del kwargs


def log_transition_failures(wrapped_action):
  """Decorator to log state transition failures.

  This is a convenience decorator to handle state transition failures, and
  suppress further exception propagation of the transition failure.
  """

  @functools.wraps(wrapped_action)
  def ActionWrapper(*args, **kwargs):
    try:
      return wrapped_action(*args, **kwargs)
    except InvalidTransition as e:
      logging.error('State transition failed: %s', e)
      return None

  return ActionWrapper