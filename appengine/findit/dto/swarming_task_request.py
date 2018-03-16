# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from dto.list_of_basestring import ListOfBasestring
from libs.structured_object import TypedList
from libs.structured_object import StructuredObject


class SwarmingTaskInputsRef(StructuredObject):
  """Contains information on the locations of the binaries to run against."""
  isolated = basestring
  isolatedserver = basestring
  namespace = basestring


class SwarmingTaskProperties(StructuredObject):
  """Fields populated in swarming task requests."""
  caches = list
  command = basestring
  env_prefixes = list
  cipd_input = dict
  dimensions = list
  env = list
  execution_timeout_secs = basestring  # String representation of int.
  extra_args = ListOfBasestring
  grace_period_secs = basestring  # String representation of int.
  idempotent = bool
  inputs_ref = SwarmingTaskInputsRef
  io_timeout_secs = basestring  # String representaiton of int.


class SwarmingTaskRequest(StructuredObject):
  """Represents a task request on Swarming server."""
  authenticated = basestring
  created_ts = basestring  # String representation of timestamp.
  expiration_secs = basestring  # String representation of int.
  name = basestring
  parent_task_id = basestring
  priority = basestring  # String representation of int.
  service_account = basestring
  tags = ListOfBasestring
  user = basestring
  properties = SwarmingTaskProperties

  # Pub/Sub parameters
  pubsub_topic = basestring
  pubsub_auth_token = basestring
  pubsub_userdata = basestring

  @staticmethod
  def GetDefaultSwarmingTaskRequest():
    return SwarmingTaskRequest(
        authenticated=None,
        created_ts=None,
        expiration_secs='3600',
        name='',
        parent_task_id='',
        priority='150',
        properties=SwarmingTaskProperties(
            caches=[],
            cipd_input={},
            command=None,
            dimensions=[],
            env=None,
            env_prefixes=[],
            execution_timeout_secs='3600',
            extra_args=None,
            grace_period_secs='30',
            io_timeout_secs='1200',
            idempotent=True,
            inputs_ref=SwarmingTaskInputsRef(
                isolated=None, isolatedserver=None, namespace=None)),
        pubsub_auth_token=None,
        pubsub_topic=None,
        pubsub_userdata=None,
        service_account=None,
        tags=ListOfBasestring(),
        user='')
