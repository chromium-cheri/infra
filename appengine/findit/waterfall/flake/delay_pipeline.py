# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import logging

from google.appengine.api import taskqueue
from gae_libs.pipeline_wrapper import pipeline


class DelayPipeline(pipeline.Pipeline):
  """Delays pipeline execution by n seconds

  Usage:

    delay = yield DelayPipeline(seconds=<n seconds>)
    with pipeline.After(delay):
      DoSomethingAfterDelay()
  """
  async = True

  def run(self, seconds=None):
    task = self.get_callback_task(
        countdown=seconds, name='delay-' + self.pipeline_id)
    try:
      task.add(self.queue_name)
    except (taskqueue.TombstonedTaskError,
            taskqueue.TaskAlreadyExistsError):  # pragma: no cover
      pass

  def run_test(self, seconds=None):
    logging.debug('Delay pipeline pretending to sleep %0.2f seconds', seconds)
    self.complete(seconds)

  def callback(self):
    self.complete(self.kwargs['seconds'])