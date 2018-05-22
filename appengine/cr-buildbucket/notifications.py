# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""PubSub notifications about builds."""

import json

from google.appengine.api import app_identity
from google.appengine.api import taskqueue
from google.appengine.ext import ndb
import webapp2

from components import decorators
from components import pubsub

import api_common
import model


# Mocked in tests.
@ndb.tasklet
def enqueue_tasks_async(queue, tasks):  # pragma: no cover
  # Cannot just return add_async's return value because it is
  # a non-Future object and does not play nicely with `yield fut1, fut2`
  yield taskqueue.Queue('backend-default').add_async(tasks, transactional=True)


def enqueue_notifications_async(build):
  assert ndb.in_transaction()
  assert build

  def pubsub_task(topic, attrs, message):
    return taskqueue.Task(
        url='/internal/task/buildbucket/pubsub',
        payload=json.dumps(message, sort_keys=True),
        headers={
            'Pubsub-Topic': topic,
            'Pubsub-Attrs': json.dumps(attrs),
        },
        retry_options=taskqueue.TaskRetryOptions(
            task_age_limit=model.BUILD_TIMEOUT.total_seconds()),
    )

  message = {
      'build': api_common.build_to_dict(build),
      'hostname': app_identity.get_default_version_hostname(),
  }
  attrs = {'build_id': str(build.key.id())}
  tasks = [pubsub_task(
      'projects/%s/topics/builds' % app_identity.get_application_id(), attrs,
      message)]

  if build.pubsub_callback:  # pragma: no branch
    message['user_data'] = build.pubsub_callback.user_data
    attrs['auth_token'] = build.pubsub_callback.auth_token
    tasks.append(pubsub_task(build.pubsub_callback.topic, attrs, message))

  return enqueue_tasks_async('backend-default', tasks)


class PublishPubSubMessage(webapp2.RequestHandler):  # pragma: no cover
  """Publishes a PubSub message."""

  @decorators.require_taskqueue('backend-default')
  def post(self, build_id):  # pylint: disable=unused-argument
    pubsub.publish(
        self.request.headers.get('Pubsub-Topic'),
        self.request.body,
        json.loads(self.request.headers.get('Pubsub-Attrs', '{}')),
    )
