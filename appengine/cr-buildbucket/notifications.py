# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json

from google.appengine.api import taskqueue
from google.appengine.ext import ndb
import webapp2

from components import decorators
from components import pubsub

import model


@ndb.tasklet
def enqueue_callback_task_if_needed_async(build):
  assert ndb.in_transaction()
  assert build
  if not build.pubsub_callback:  # pragma: no cover
    return

  payload = json.dumps({
    'topic': build.pubsub_callback.topic,
    'message': {
      'build_id': build.key.id(),
      'user_data': build.pubsub_callback.user_data,
    },
    'attrs': {
      'build_id': str(build.key.id()),
      'auth_token': build.pubsub_callback.auth_token,
    },
  })
  task = taskqueue.Task(
      url=TaskPublishNotification.URL,
      payload=payload,
      retry_options=taskqueue.TaskRetryOptions(
          task_age_limit=model.BUILD_TIMEOUT.total_seconds()))
  yield taskqueue.Queue().add_async(task, transactional=True)


def enqueue_callback_task_if_needed(build):
  return enqueue_callback_task_if_needed_async(build).get_result()


class TaskPublishNotification(webapp2.RequestHandler):  # pragma: no cover
  URL = r'/internal/task/buildbucket/notify'

  @decorators.require_taskqueue('default')
  def post(self):
    body = json.loads(self.request.body)
    pubsub.publish(
        body['topic'],
        json.dumps(body['message'], sort_keys=True),
        body['attrs'])
