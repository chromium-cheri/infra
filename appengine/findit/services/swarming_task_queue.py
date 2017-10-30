# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import json
import time
from protorpc import messages

from common import constants
from common.findit_http_client import FinditHttpClient
from libs import time_util
from libs import analysis_status
from model import swarming_task_queue_request
from model import base_swarming_task
from waterfall import swarming_util

_TASKQUEUE_UPDATE_DELAY_SECONDS = 120

HTTP_CLIENT = FinditHttpClient()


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

  def Enqueue(self, item, priority, request_time=time_util.GetUTCNow()):
    self._queue.append(TaskPriorityQueueItem(item, priority))
    self._queue.sort(
        key=lambda task: (task.priority, request_time), reverse=True)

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

  def Enqueue(self, key, item, priority, request_time=time_util.GetUTCNow()):
    assert key
    assert item
    assert priority
    assert request_time

    if key not in self._queues:
      self._queues[key] = TaskPriorityQueue()

    self._queues[key].Enqueue(item, priority, request_time)

  def Dequeue(self):
    keys = sorted(self._queues.keys())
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
has_been_initialized = False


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
              json.dumps(result.taskqueue_dimensions),
              result,
              result.taskqueue_priority,
              request_time=result.taskqueue_request_time) for result in results
      ]

  global scheduled_tasks
  global pending_tasks
  global completed_tasks
  global ready_tasks
  global has_been_initialized

  scheduled_tasks = TaskPriorityMultiQueue()
  pending_tasks = []
  completed_tasks = []
  ready_tasks = []

  query = swarming_task_queue_request.SwarmingTaskQueueRequest.query(
      swarming_task_queue_request.SwarmingTaskQueueRequest.taskqueue_state ==
      swarming_task_queue_request.SwarmingTaskQueueState.SCHEDULED)
  _FetchAndFillDimensionMultiqueue(query, scheduled_tasks)

  query = swarming_task_queue_request.SwarmingTaskQueueRequest.query(
      swarming_task_queue_request.SwarmingTaskQueueRequest.taskqueue_state ==
      swarming_task_queue_request.SwarmingTaskQueueState.PENDING)
  _FetchAndFillList(query, pending_tasks)

  query = swarming_task_queue_request.SwarmingTaskQueueRequest.query(
      swarming_task_queue_request.SwarmingTaskQueueRequest.taskqueue_state ==
      swarming_task_queue_request.SwarmingTaskQueueState.COMPLETED)
  _FetchAndFillList(query, completed_tasks)

  query = swarming_task_queue_request.SwarmingTaskQueueRequest.query(
      swarming_task_queue_request.SwarmingTaskQueueRequest.taskqueue_state ==
      swarming_task_queue_request.SwarmingTaskQueueState.READY)
  _FetchAndFillList(query, ready_tasks)

  has_been_initialized = True


# TODO(crbug.com/776440): Dispatch requests to swarming.
# TODO (crbug.com/775192): Get results and send the results to pipeline.
# TODO (wylieb): Cull or retry neglected tasks.


def EnqueueTask(request, priority):
  """Enqueue a SwarmingTaskRequest to the TaskQueue."""

  request.taskqueue_state = (
      swarming_task_queue_request.SwarmingTaskQueueState.SCHEDULED)
  request.taskqueue_priority = priority
  request.taskqueue_request_time = time_util.GetUTCNow()
  request.put()

  # pylint: disable=global-variable-not-assigned
  global has_been_initialized
  if not has_been_initialized:
    Update()


def Update():  # pragma: no cover
  """Update method that queries for tasks, and dispatches them if necessary."""
  _InitializeTaskQueue()

  time.sleep(_TASKQUEUE_UPDATE_DELAY_SECONDS)
  Update()


def GetSwarmingTaskError(task_id, result_data, result_error, log_data,
                         log_error):
  """Checks for error, and returns the error if any."""
  if result_error:
    return error

  if not result_data:
    logging.error(
        'No data was found for task_id %d even through task was completed.',
        task_id)
    return {
        'code': swarming_util.ERROR,
        'message': 'No data was found even though task was completed.'
    }

  outputs_ref = result_data['outputs_ref']
  if not outputs_ref:
    logging.error('outputs_ref for task %s is None', task_id)
    return {
        'code': swarming_util.NO_TASK_OUTPUTS,
        'message': 'outputs_ref is None'
    }

  if log_error or not log_data:
    logging.error('output_json for task %s is None', task_id)
    return log_error or {
        'code': swarming_util.NO_OUTPUT_JSON,
        'message': 'output_json is None',
    }

  if not log_data.get('per_iteration_data'):
    logging.error('outputs_ref.per_iteration_data for task %s is None', task_id)
    return {
        'code': swarming_util.NO_PER_ITERATION_DATA,
        'message': 'per_iteration_data is empty or missing'
    }

  return None


def IsTaskComplete(data):
  """Returns True if the task is done running on swarming."""
  task_state = data['state']
  return (task_state is not swarming_util.STATE_COMPLETED or
          task_state not in STATES_NOT_RUNNING)


def CompleteTask(task_id, data):
  """Called by pubsub push endpoint once this task is complete."""

  result_data, result_error = swarming_util.GetSwarmingTaskResultById(
      task_id, HTTP_CLIENT)
  log_data, log_error = swarming_util.GetSwarmingTaskFailureLog(
      outputs_ref, HTTP_CLIENT) if result_data['outputs_ref'] else None, None

  if not IsTaskComplete(data):
    return

  assert result_data
  assert log_data

  task = base_swarming_task.BaseSwarmingTask()
  task.task_id = task_id
  task.created_time = self._ConvertDateTime(data.get('created_ts'))
  task.started_time = self._ConvertDateTime(data.get('started_ts'))
  task.completed_time = self._ConvertDateTime(data.get('completed_ts'))

  error = GetSwarmingTaskError(task_id, data)
  if error:
    task.status = analysis_status.ERROR
    task.error = error
    CallbackPipelineForTask(task)
    return

  data, _ = swarming_util.GetSwarmingTaskResultById(task_id, HTTP_CLIENT)
  output_json, _ = swarming_util.GetSwarmingTaskFailureLog(
      data['outputs_ref'], HTTP_CLIENT)

  step_name_no_platform = (step_name_no_platform or swarming_util.GetTagValue(
      data.get('tags', {}), 'ref_name'))
  task.status = analysis_status.COMPLETED
  task.tests_statuses = self._CheckTestsRunStatuses(output_json, *call_args)
  task.canonical_step_name = step_name_no_platform
  CallbackPipelineForTask(task)
  return


def FindTaskqueueRequestByTask(task):
  return [
      task for task in completed_tasks if task.swarming_task_id == task.task_id
  ][0]


def CallbackPipelineForTask(task):
  taskqueue_request = FindTaskqueueRequestByTask(task)
  if not taskqueue_request:
    logging.error('Did not find taskqueue request for task id %d', task.task_id)

  url = taskqueue_request.taskqueue_callback_url + "&task_id=" + task.task_id
  target = appengine_util.GetTargetNameForModule(constants.WATERFALL_BACKEND)
  taskqueue.add(
      method='GET',
      url=url,
      target=target,
      queue_name=constants.WATERFALL_ANALYSIS_QUEUE)
