# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Evaluators for finding isolates.

This module includes evaluators that follow the contract defined by
chromeperf.engine.evaluator.evaluate_graph.
"""

import logging
import dataclasses

from chromeperf.engine import combinators
from chromeperf.engine import predicates
from chromeperf.engine import evaluator
from chromeperf.pinpoint.actions import builds
from chromeperf.pinpoint.actions import updates
from chromeperf.pinpoint.models import change as change_module
from chromeperf.pinpoint.models import commit as commit_module
from chromeperf.pinpoint.models import task as task_module
from chromeperf.pinpoint.models import isolate as isolate_module


class InitiateEvaluator(object):

  def __init__(self, job):
    """Creates an InitiateEvaluator.

    Args:
    - job: a Pinpoint Job.
    """
    self._job = job

  @updates.log_transition_failures
  def __call__(self, task, _, change):
    # TODO(abennetts): Port this part to use Pinpoint Task protobufs.
    if task.state == 'ongoing':
      logging.warning(
          'Ignoring an initiate event on an ongoing task; task = %s', task.id)
      return None

    # Outline:
    #   - Check if we can find the isolate for this revision.
    #     - If found, update the payload of the task and update accumulator with
    #       result for this task.
    #     - If not found, schedule a build for this revision, update the task
    #       payload with the build details, wait for updates.
    try:
      change = change_module.Change(
          commits=[
              commit_module.Commit(c['repository'], c['git_hash'])
              for c in task.payload.get('change', {}).get('commits', [])
          ],
          patch=task.payload.get('patch'))
      logging.debug('Looking up isolate for change = %s', change)
      isolate_server, isolate_hash = isolate_module.get(
          task.payload.get('builder'), change, task.payload.get('target'))
      task.payload.update({
          'isolate_server': isolate_server,
          'isolate_hash': isolate_hash,
      })

      # At this point we've found an isolate from a previous build, so we mark
      # the task 'completed' and allow tasks that depend on the isolate to see
      # this information.
      @updates.log_transition_failures
      def _complete_with_cached_isolate(_):
        updates.update_task(
            self._job, task.id, new_state='completed', payload=task.payload)

      return [_complete_with_cached_isolate]
    except KeyError as e:
      logging.error('Failed to find isolate for task = %s;\nError: %s', task.id,
                    e)
      return [builds.ScheduleBuildBucketBuild(self._job, task, change)]
    return None


class UpdateEvaluator(object):

  def __init__(self, job):
    self._job = job

  def __call__(self, task, event, _):
    # Outline:
    #   - Check build state payload.
    #     - If successful, update the task payload with state and relevant
    #       information, propagate information into the accumulator.
    #     - If unsuccessful:
    #       - Retry if the failure is a retryable error (update payload with
    #         retry information)
    #       - Fail if failure is non-retryable or we've exceeded retries.
    if event.type == 'update':
      change = change_module.reconstitute_change(task.payload.get('change'))
      return [builds.UpdateBuildStatusAction(self._job, task, change, event)]
    return None


class Evaluator(combinators.SequenceEvaluator):

  def __init__(self, job):
    super(Evaluator, self).__init__(
        evaluators=(
            combinators.TaskPayloadLiftingEvaluator(),
            combinators.FilteringEvaluator(
                predicate=predicates.All(
                    predicates.TaskTypeEq('find_isolate'),
                    predicates.TaskIsEventTarget(),
                    predicates.Not(
                        predicates.TaskStateIn(
                            {'completed', 'failed', 'cancelled'})),
                ),
                delegate=combinators.DispatchByEventTypeEvaluator({
                    'initiate': InitiateEvaluator(job),
                    'update': UpdateEvaluator(job),
                })),
        ))

@dataclasses.dataclass
class TaskOptions:
  builder: str
  target: str
  bucket: str
  change: change_module.Change

def create_graph(options: TaskOptions) -> evaluator.TaskGraph:
  change_id = '_'.join(options.change.id_string.split(' '))
  return evaluator.TaskGraph(
    vertices=[
      evaluator.TaskVertex(
        id=f'find_isolate_{change_id}',
        vertex_type='find_isolate',
        payload=dataclasses.asdict(options)
      )
    ], edges=[])