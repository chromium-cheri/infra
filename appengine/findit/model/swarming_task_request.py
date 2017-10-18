# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb
from google.appengine.ext.ndb import msgprop
from protorpc import messages

import json

from argparse import Namespace


class SwarmingTaskPriority():
  # Forced a rerun of a failure or flake.
  FORCE = 100
  FAILURE = 50
  FLAKE = 25
  # A request made through findit api.
  API_CALL = 10


class SwarmingTaskState(messages.Enum):
  # Task has been sent to taskqueue, but not to swarming.
  SCHEDULED = 250

  # Task has been sent to swarming, but it hasn't completed.
  PENDING = 500

  # Task has been complete, but results haven't been requested.
  COMPLETED = 750

  # Task is complete, and results have been requested and recieved.
  READY = 1000


class SwarmingTaskRequest(ndb.Model):
  taskqueue_state = msgprop.EnumProperty(SwarmingTaskState, indexed=True)
  taskqueue_priority = ndb.IntegerProperty()
  taskqueue_request_time = ndb.DateTimeProperty()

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
  def Create(taskqueue_state=SwarmingTaskState.SCHEDULED,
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
    request.taskqueue_state = taskqueue_state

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
    data = {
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
    return json.dumps(data)

  @staticmethod
  def Deserialize(data):
    """Deserializes and returns a Swarming task request from the given data.

    Args:
      data (dict): A serialized dict representing a Swarming task request.
    """

    def validate(json_object):
      # Verify base values.
      assert json_object.expiration_secs and type(
          json_object.expiration_secs) is int
      assert json_object.name and type(json_object.name) is unicode
      assert json_object.parent_task_id and type(
          json_object.parent_task_id) is unicode
      assert json_object.priority and type(json_object.priority) is int

      # Verify base lists.
      assert json_object.tags and type(json_object.tags) is list
      for tag in json_object.tags:
        assert tag and type(tag) is unicode

      # Verify properties.
      assert json_object.user and type(json_object.user) is unicode
      assert json_object.pubsub_topic and type(
          json_object.pubsub_topic) is unicode
      assert json_object.pubsub_auth_token and type(
          json_object.pubsub_auth_token) is unicode
      assert json_object.pubsub_userdata and type(
          json_object.pubsub_userdata) is unicode
      assert (json_object.properties and
              type(json_object.properties) is Namespace)
      assert json_object.properties.command and type(
          json_object.properties.command) is unicode
      assert (json_object.properties.idempotent and
              type(json_object.properties.idempotent) is bool)
      assert (json_object.properties.inputs_ref and
              type(json_object.properties.inputs_ref) is Namespace)
      assert (json_object.properties.io_timeout_secs and
              type(json_object.properties.io_timeout_secs) is int)
      assert json_object.properties.command and type(
          json_object.properties.command) is unicode
      assert (json_object.properties.execution_timeout_secs and
              type(json_object.properties.execution_timeout_secs) is int)

      # Verify property lists.
      assert (json_object.properties.dimensions and
              type(json_object.properties.dimensions) is list)
      for dimension in json_object.properties.dimensions:
        assert dimension and type(dimension) is Namespace
        assert dimension.key and type(dimension.key) is unicode
        assert dimension.value and type(dimension.value) is unicode

      assert json_object.properties.env and type(
          json_object.properties.env) is list
      for env in json_object.properties.env:
        assert env and type(env) is Namespace
        assert env.key and type(env.value) is unicode
        assert env.value and type(env.value) is unicode

      assert (json_object.properties.extra_args and
              type(json_object.properties.extra_args) is list)
      for arg in json_object.properties.extra_args:
        assert arg and type(arg) is unicode

    request_object = json.loads(data, object_hook=lambda d: Namespace(**d))
    validate(request_object)

    task_request = SwarmingTaskRequest()

    task_request.expiration_seconds = request_object.expiration_secs
    task_request.name = request_object.name
    task_request.parent_task_id = request_object.parent_task_id
    task_request.priority = request_object.priority
    task_request.tags = request_object.tags or []
    task_request.user = request_object.user
    task_request.pubsub_topic = request_object.pubsub_topic
    task_request.pubsub_auth_token = request_object.pubsub_auth_token
    task_request.pubsub_userdata = request_object.pubsub_userdata

    task_request.command = request_object.properties.command
    task_request.dimensions = [
        dimension.__dict__ for dimension in request_object.properties.dimensions
    ]
    task_request.environment = [
        env.__dict__ for env in request_object.properties.env
    ] or []
    task_request.execution_timeout_seconds = (
        request_object.properties.execution_timeout_secs)
    task_request.grace_period_seconds = (
        request_object.properties.grace_period_secs)
    task_request.extra_arguments = request_object.properties.extra_args or []
    task_request.idempotent = request_object.properties.idempotent
    task_request.inputs_ref = request_object.properties.inputs_ref.__dict__
    task_request.io_timeout_seconds = request_object.properties.io_timeout_secs

    return task_request