# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import importlib
import json
import logging
import re

from gae_libs.handlers.base_handler import BaseHandler
from gae_libs.handlers.base_handler import Permission
from libs.structured_object import StructuredObject

from google.appengine.api import taskqueue

URL_PATTERN = '/task/async_task/*'

_URL_TEMPLATE = '/task/async_task/{module}/{cls}'
_URL_REGEX = re.compile(r'.*/task/async_task/[^/]+/.*')


class TaskContext(object):
  """
    queue (str): The name of the task queue to run function.
    target (str): The appengine service to run the task with.
    retries (int): How many times to retry upon failure. Must not be negative.
  """

  def __init__(self, queue, target, retries=3):
    assert queue, 'Task queue must be set'
    assert target, 'Target service must be set'
    assert retries >= 0 and retries <= 10, 'Retries should be >= 0 and <= 10'
    self.queue = queue
    self.target = target
    self.retries = retries


class AbortedException(Exception):
    """Indicates that the task should be aborted without retries."""


class AsyncTask(object):
  """Defines an asynchronous task.

  All functions should be idempotent as they might be retried multiple times.
  """
  def __init__(self, data, context=None):
    """
    Args:
      data (jsonable object, StructuredObject): the input data to the task.
      context (TaskContext): the context to execute the task. 
    """
    self.data = data
    self.context = context

  def OnAborted(self):
    """Executed if the task is aborted.

    User code should NOT call this function directly.

    A task is aborted in the following cases:
    * AbortedException is raised
    * Limit of retries is reached, and there is an exception.

    Args:
      data (jsonable object, StructuredObject): The input data to the task.
    """
    raise NotImplementedError()

  def Run(self):
    """Does the work as defined for this task.
    
    Returns:
      AsyncTask if another task should be run; otherwise None.
    """
    raise NotImplementedError()


def ScheduleTask(task):
  """Schedules the task to run asynchronously.

  Args:
    task (AsyncTask): The task to be run asynchronously.
  """
  assert task, 'Task must not be None.'

  if isinstance(task.data, StructuredObject):
    data = task.data.ToSerializable()
  else:
    data = task.data

  url = _URL_TEMPLATE.format(module=task.__class__.__module__,
                             cls=task.__class__.__name__)
  payload = json.dumps({
    'data_module': task.data.__class__.__module__,
    'data_class': task.data.__class__.__name__,
    'data': data,
    'context': {
      'retries': task.context.retries,
    },
  })

  task = taskqueue.add(
      url=url,
      payload=payload,
      target=task.context.target,
      queue_name=task.context.target)

  logging.info('Task %s was scheduled for %s',
               task.name, task.__class__.__name__)


class AsyncTaskExecutor(BaseHandler):
  """Executes an asynchronous task."""

  PERMISSION_LEVEL = Permission.APP_SELF

  def HandlePost(self):
    match = _URL_REGEX.match(self.request.path)
    if not match:
       logging.info('No module/class found: %s', self.request.path)
       return

    task_module, task_class= match.groups()
    task_module = importlib.import_module(task_module)
    cls = getattr(module, class_name)
    assert cls, 'Class %s not found in module %s' % (class_name, module_name)

    payload = json.loads(self.request.body)

