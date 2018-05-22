# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""PubSub notifications about builds."""

import json

from google.appengine.api import app_identity
from google.appengine.api import taskqueue
from google.appengine.ext import ndb
from google.protobuf import timestamp_pb2
import webapp2

from components import decorators
from components import pubsub
from components import utils

from proto import notification_pb2
import api_common
import model
import v2


# Mocked in tests.
@ndb.tasklet
def enqueue_tasks_async(queue, tasks):  # pragma: no cover
  # Cannot just return add_async's return value because it is
  # a non-Future object and does not play nicely with `yield fut1, fut2`
  yield taskqueue.Queue('backend-default').add_async(tasks, transactional=True)


def enqueue_notifications_async(build, build_ann=None):
  """Enqueues push tasks to publish pubsub notifications.

  Args:
    build: model.Build that we are notifying about.
    build_ann: model.BuildAnnotations that corresponds to build. If it is None,
      it will be fetched from the Datastore.
  """
  assert ndb.in_transaction()
  assert build

  now = utils.utcnow()

  def pubsub_task(topic, attrs, message):
    assert isinstance(message, str), message
    return taskqueue.Task(
        url='/internal/task/buildbucket/pubsub',
        payload=message,
        headers={
            'Pubsub-Topic': topic,
            'Pubsub-Attrs': json.dumps(attrs),
        },
        retry_options=taskqueue.TaskRetryOptions(
            task_age_limit=model.BUILD_TIMEOUT.total_seconds()),
    )

  message_v1 = {
      'build': api_common.build_to_dict(build),
      'hostname': app_identity.get_default_version_hostname(),
  }
  attrs_v1 = {
      'build_id': str(build.key.id()),
      'version': 'v1',
  }
  tasks = [
      pubsub_task(
          'projects/%s/topics/builds' % app_identity.get_application_id(),
          attrs_v1,
          json.dumps(message_v1)),
  ]

  # Global V2 topic
  now_ts = timestamp_pb2.Timestamp()
  now_ts.FromDatetime(now)
  build_ann = build_ann or model.BuildAnnotations.key_for(build.key).get()
  build_v2 = v2.build_to_v2(build, build_ann)
  status_change = notification_pb2.NotificationTrigger.BuildStatusChange(
      new_status=build_v2.status)
  notif = notification_pb2.Notification(
      timestamp=now_ts,
      hostname=app_identity.get_default_version_hostname(),
      build=build_v2,
      trigger=notification_pb2.NotificationTrigger(
          build_status_change=status_change))
  attrs_v2 = {
      'build_id': str(build.key.id()),
      'version': 'v2',
  }
  tasks.append(pubsub_task(
      'projects/%s/topics/builds' % app_identity.get_application_id(),
      attrs_v2,
      notif.SerializeToString(),
  ))

  if build.pubsub_callback:  # pragma: no branch
    if build.pubsub_callback.v2:
      notif.user_data = str(build.pubsub_callback.user_data)
      message_data = notif.SerializeToString()
      attrs = attrs_v2
    else:
      message_v1['user_data'] = build.pubsub_callback.user_data
      message_data = json.dumps(message_v1)
      attrs = attrs_v1
    attrs['auth_token'] = build.pubsub_callback.auth_token
    tasks.append(pubsub_task(build.pubsub_callback.topic, attrs, message_data))

  return enqueue_tasks_async('backend-default', tasks)


class PublishPubSubMessage(webapp2.RequestHandler):  # pragma: no cover
  """Publishes a PubSub message."""

  @decorators.require_taskqueue('backend-default')
  def post(self):
    pubsub.publish(
        self.request.headers.get('Pubsub-Topic'),
        self.request.body,
        json.loads(self.request.headers.get('Pubsub-Attrs', '{}')),
    )
