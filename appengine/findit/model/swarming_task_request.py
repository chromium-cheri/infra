# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb
from google.appengine.ext.ndb import msgprop
from protorpc import messages


class SwarmingTaskState(messages.Enum):
  # Task hasn't been sent to taskqueue.
  UNSCHEDULED = 125

  # Task has been sent to taskqueue, but not to swarming.
  SCHEDULED = 250

  # Task has been sent to swarming, but it hasn't completed.
  PENDING = 500

  # Task has been complete, but results haven't been requested.
  COMPLETED = 750

  # Task is complete, and results have been requested and recieved.
  READY = 1000


class SwarmingTaskRequest(ndb.Model):
  state = msgprop.EnumProperty(
      SwarmingTaskState, indexed=True, default=SwarmingTaskState.UNSCHEDULED)

  expiration_seconds = ndb.IntegerProperty(default=3600)
  name = ndb.StringProperty()

  task_id = ndb.StringProperty()
  parent_task_id = ndb.StringProperty()
  priority = ndb.IntegerProperty(default=150)
  tags = ndb.StringProperty(repeated=True)
  user = ndb.StringProperty()

  command = ndb.StringProperty()
  dimensions = ndb.JsonProperty(repeated=True)
  environment = ndb.JsonProperty(repeated=True)
  execution_timeout_seconds = ndb.IntegerProperty(default=3600)
  extra_arguments = ndb.StringProperty(repeated=True)
  grace_period_seconds = ndb.IntegerProperty(default=30)
  idempotent = ndb.BooleanProperty(default=True)
  inputs_ref = ndb.JsonProperty(default={})
  io_timeout_seconds = ndb.IntegerProperty(default=1200)

  # Pubsub fields.
  pubsub_topic = ndb.StringProperty()
  pubsub_auth_token = ndb.StringProperty()
  pubsub_userdata = ndb.StringProperty()

  @staticmethod
  def Create(state=SwarmingTaskState.UNSCHEDULED,
             expiration_seconds=3600,
             name=None,
             task_id=None,
             parent_task_id=None,
             priority=150,
             tags=None,
             user=None,
             command=None,
             dimensions=None,
             environment=None,
             execution_timeout_seconds=3600,
             extra_arguments=None,
             grace_period_seconds=30,
             idempotent=True,
             inputs_ref=None,
             io_timeout_seconds=1200,
             pubsub_topic=None,
             pubsub_auth_token=None,
             pubsub_userdata=None):
    request = SwarmingTaskRequest()
    request.state = state
    request.expiration_seconds = expiration_seconds
    request.name = name
    request.task_id = task_id
    request.parent_task_id = parent_task_id
    request.priority = priority
    request.tags = tags or []
    request.user = user
    request.pubsub_topic = pubsub_topic
    request.pubsub_auth_token = pubsub_auth_token
    request.pubsub_userdata = pubsub_userdata

    request.command = command
    request.dimensions = dimensions or []
    request.environment = environment or []
    request.execution_timeout_seconds = execution_timeout_seconds
    request.grace_period_seconds = grace_period_seconds
    request.extra_arguments = extra_arguments or []
    request.idempotent = idempotent
    request.inputs_ref = inputs_ref or {}
    request.io_timeout_seconds = io_timeout_seconds

    return request

  def Serialize(self):
    """Serializes and returns a dict representing the Swarming task request."""
    return {
        'expiration_secs': self.expiration_seconds,
        'name': self.name,
        'parent_task_id': self.parent_task_id,
        'priority': self.priority,
        'properties': {
            'command': self.command,
            'dimensions': self.dimensions,
            'env': self.environment,
            'execution_timeout_secs': self.execution_timeout_seconds,
            'extra_args': self.extra_arguments,
            'grace_period_secs': self.grace_period_seconds,
            'idempotent': self.idempotent,
            'inputs_ref': self.inputs_ref,
            'io_timeout_secs': self.io_timeout_seconds,
        },
        'tags': self.tags,
        'user': self.user,
        'pubsub_topic': self.pubsub_topic,
        'pubsub_auth_token': self.pubsub_auth_token,
        'pubsub_userdata': self.pubsub_userdata,
    }

  @staticmethod
  def Deserialize(data):
    """Deserializes and returns a Swarming task request from the given data.

    Args:
      data (dict): A serialized dict representing a Swarming task request.
    """
    task_request = SwarmingTaskRequest()

    task_request.expiration_seconds = data['expiration_secs']
    task_request.name = data['name']
    task_request.parent_task_id = data.get('parent_task_id')
    task_request.priority = data['priority']
    task_request.tags = data['tags'] or []
    task_request.user = data.get('user')
    task_request.pubsub_topic = data.get('pubsub_topic')
    task_request.pubsub_auth_token = data.get('pubsub_auth_token')
    task_request.pubsub_userdata = data.get('pubsub_userdata')

    task_request.command = data['properties'].get('command')
    task_request.dimensions = data['properties']['dimensions']
    task_request.environment = data['properties'].get('env') or []
    task_request.execution_timeout_seconds = data['properties'][
        'execution_timeout_secs']
    task_request.grace_period_seconds = data['properties']['grace_period_secs']
    task_request.extra_arguments = data['properties']['extra_args'] or []
    task_request.idempotent = data['properties']['idempotent']
    task_request.inputs_ref = data['properties']['inputs_ref']
    task_request.io_timeout_seconds = data['properties']['io_timeout_secs']

    return task_request