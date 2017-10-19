# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import json
from protorpc import messages

from libs import time_util

from model import swarming_task_request


class TaskPriorityQueueItem(object):

  def __init__(self, item, priority):
    self._item = item
    self._priority = priority

  @property
  def item(self):
    return self._item

  @property
  def priority(self):
    return self._priority

  @priority.setter
  def priority(self, value):
    assert value > 0
    self._priority = value


class TaskPriorityQueue(object):

  def __init__(self):
    self._queue = []

  def Enqueue(self, item, priority, time=time_util.GetUTCNow()):
    self._queue.append(TaskPriorityQueueItem(item, priority))
    self._queue.sort(key=lambda task: (task.priority, time), reverse=True)

  def Dequeue(self):
    assert self._queue

    self._queue = [
        TaskPriorityQueueItem(item.item, item.priority * 2)
        for item in self._queue
    ]

    return self._queue.pop(0).item

  def IsEmpty(self):
    return len(self._queue) == 0


class TaskPriorityMultiQueue(object):

  def __init__(self):
    self._queues = {}
    self._dequeue_ptr = 0

  def Enqueue(self, key, item, priority, time=time_util.GetUTCNow()):
    assert key
    assert item
    assert priority
    assert time

    if key not in self._queues:
      self._queues[key] = TaskPriorityQueue()

    self._queues[key].Enqueue(item, priority, time)

  def Dequeue(self):
    keys = sorted(self._queues.keys())
    print keys
    assert keys

    current_key = keys[self._dequeue_ptr % len(keys)]
    self._dequeue_ptr += 1

    val = self._queues[current_key].Dequeue()
    if self._queues[current_key].IsEmpty():
      del self._queues[current_key]

    return val


# Tasks that have been queued, but not sent to swarming.
scheduled_tasks = TaskPriorityMultiQueue()

# Tasks that have been sent to swarming, but no results have been recieved.
pending_tasks = []

# Tasks that have been been completed, but the results haven't been retreived.
completed_tasks = []

# Tasks that have results and need to be sent to calling pipeline.
ready_tasks = []

# Flag to indicate this is the first call to the module. If it is the first
# call to the module, some initial population is required.
has_initialized = False


def _InitializeTaskQueue():
  """Fetch and fill queues with existing data."""

  def _FetchAndFillList(query, lst):
    """ Fetch everything from the query and fill the given list with it.

    This function mutates the given list rather than returning a new one.

    Args:
      query (query): SwarmingTaskRequest query that contains all
          the SCHEDULED tasks.
      lst (list): List to populate with query data.
    """
    more = True
    cursor = None
    while more:
      results, cursor, more = query.fetch_page(100, start_cursor=cursor)
      lst.extend(results)

  def _FetchAndFillDimensionMultiqueue(query, queue):
    more = True
    cursor = None
    while more:
      results, cursor, more = query.fetch_page(100, start_cursor=cursor)
      _ = [
          queue.Enqueue(
              json.dumps(result.dimensions),
              result,
              result.taskqueue_priority,
              time=result.taskqueue_request_time) for result in results
      ]

  global scheduled_tasks
  global pending_tasks
  global completed_tasks
  global ready_tasks
  global has_initialized

  scheduled_tasks = TaskPriorityMultiQueue()
  pending_tasks = []
  completed_tasks = []
  ready_tasks = []

  query = swarming_task_request.SwarmingTaskRequest.query(
      swarming_task_request.SwarmingTaskRequest.taskqueue_state ==
      swarming_task_request.SwarmingTaskState.SCHEDULED)
  _FetchAndFillDimensionMultiqueue(query, scheduled_tasks)

  query = swarming_task_request.SwarmingTaskRequest.query(
      swarming_task_request.SwarmingTaskRequest.taskqueue_state ==
      swarming_task_request.SwarmingTaskState.PENDING)
  _FetchAndFillList(query, pending_tasks)

  query = swarming_task_request.SwarmingTaskRequest.query(
      swarming_task_request.SwarmingTaskRequest.taskqueue_state ==
      swarming_task_request.SwarmingTaskState.COMPLETED)
  _FetchAndFillList(query, completed_tasks)

  query = swarming_task_request.SwarmingTaskRequest.query(
      swarming_task_request.SwarmingTaskRequest.taskqueue_state ==
      swarming_task_request.SwarmingTaskState.READY)
  _FetchAndFillList(query, ready_tasks)

  has_initialized = True


def EnqueueTask(request, priority):
  """Enqueue a SwarmingTaskRequest to the TaskQueue."""
  if not has_initialized:
    Update()

  request.taskqueue_state = swarming_task_request.SwarmingTaskState.SCHEDULED
  request.taskqueue_priority = priority
  request.taskqueue_request_time = time_util.GetUTCNow()
  request.put()
  scheduled_tasks.Enqueue(
      json.dumps(request.dimensions),
      request,
      request.taskqueue_priority,
      time=request.taskqueue_request_time)


def Update():
  """Tick method that queries for tasks, and dispatches them if necessary."""
  _InitializeTaskQueue()
  # TODO(crbug.com/776440): Dispatch requests to swarming.
