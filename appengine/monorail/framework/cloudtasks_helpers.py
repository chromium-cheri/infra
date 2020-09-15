# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""A helper module for interfacing with google cloud tasks."""

import grpc
import google
import logging

import settings

# This file is not tested as tests run on infra bots and rely on infra/ENV,
# which does not include grpcio, a binary package that's required by
# google.cloud.tasks. This is a simple shim and should rarely change.
# For clients, stub / mock out this shim and test that create_task is called.

if not settings.unit_test_mode:
  from google.cloud.tasks_v2 import CloudTasksClient

# This is defined by project config at project init time. In the infra-as-code
# future, ie Terraform, this should be read from that config instead of
# hard-coded here.
LOCATION = 'us-central1'

client = None


def GetClient():
  # type: () -> CloudTasksClientWrapper
  """Returns a singleton wrapped cloud tasks client."""
  global client
  if not client:
    client = CloudTasksClientWrapper()
  return client


class CloudTasksClientWrapper():
  """Class to simplify the interface with google cloud tasks client."""

  def __init__(self):
    # type: () -> CloudTasksClientWrapper
    """Creates a wrapped cloud tasks client."""
    if settings.local_mode:
      # Start local emulator at port 9090
      self.client = CloudTasksClient(
          channel=grpc.insecure_channel("127.0.0.1:9090"))
    else:
      self.client = CloudTasksClient()

  def create_task(self, *args, **kwargs):
    """Tries and catches creating a cloud task."""
    task = kwargs.get('task')
    parent = kwargs.get('parent')
    target = task.get('app_engine_http_request').get('relative_uri')
    logging.info('Enqueueing %s task to %s', target, parent)
    try:
      self.client.create_task(*args, **kwargs)
    except google.api_core.exceptions.GoogleAPICallError as e:
      logging.error('%s at enqueuing %s task to %s', e, target, parent)

  def get_parent(self, queue='default'):
    # type: (str) -> str
    """Gets Cloud Task parent string."""
    project = settings.app_id
    location = LOCATION
    return self.client.queue_path(project, location, queue)
