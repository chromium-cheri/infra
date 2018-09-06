#!/usr/bin/env python
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Flakiness Swarming Task Experiment - Task Triggering Script

To determine if separate single-run swarming tasks show similar flakiness to
swarming tasks with multiple runs.

Expects as an argument a path to a json file with the following structure:
{
  "dimensions": "os:Windows-7-SP1,pool:Chrome",
  "additional_args_template": "--gtest_repeat=%d <...more args...>",
  "task_count": 100,
  "repeats_per_task": 1,
  "rows": [
    {
      "isolate_hash": "fd4454258e116e999f16ccd6de5faca7b737fbf4",
      "swarming_task_ids": [
        "3f630daffb9cce10"
      ]
    },
    {
      "isolate_hash": "ca8c6b3c106f5fd03df487ab062479ff315ee9a4"
    },
    {
      "isolate_hash": "4ff8e831b038aa18c40715eccf45eda7820484a5"
    },
    {
      "isolate_hash": "d18714f2fe36f603836b8592fbfdc486fe661de5"
    }
  ]
}

This script will read the file, trigger the swarming tasks and add the task ids
to each row, then dump the object back to the file. If there are tasks already,
only trigger the needed amount to reach the specified task count, so as to
increment the task count if necessary without losing the previous ones.

A separate script will read this file and get the results from swarming server
and aggregate them.

see
https://docs.google.com/document/d/1zHGwa2bcCY8galQmWMc0fiogCj_p3aiC3KUBgXMUQTg/edit?usp=sharing
"""
import os
import sys
import subprocess
import json

REQUIRED_EXPERIMENT_PARAMETERS = ('dimensions', 'additional_args_template',
                                  'task_count', 'repeats_per_task', 'rows')


class NoSwarmingTaskIdException(Exception):
  pass


def ParseSwarmingCommandResult(output):
  """Get the task id from the trigger command output"""
  for line in output.splitlines():
    if line.strip().startswith('swarming.py collect'):
      result = line.strip().split()[-1]
      print 'Triggered swarming task:', result
      return result
  raise NoSwarmingTaskIdException(output)


def ComposeSwarmingTaskTriggerCommand(dimensions, isolate_hash, repeat_count,
                                      additional_args_template):

  def DimensionFlags(dimensions):
    """E.g. convert `os:Mac,pool:Chrome` to `-d os Mac -d pool Chrome`."""
    result = []
    for d in dimensions.split(','):
      k, v = d.split(':')
      result.append('-d {0} {1}'.format(k, v))
    return ' '.join(result)

  command_template = ' '.join([
      'python {swarming_py} trigger',
      '-I isolateserver.appspot.com',
      '-S chromium-swarm.appspot.com',
      '{dimension_flags}',
      '-s {isolate_hash}',
      '--priority=190',
      '--expiration=86399', # 23:59:59
      '-- {additional_args}',
  ])
  command = command_template.format(
      swarming_py=os.environ.get('SWARMING_PY', 'swarming.py'),
      dimension_flags=DimensionFlags(dimensions),
      isolate_hash=isolate_hash,
      additional_args=additional_args_template % repeat_count,
  )
  return command.split()


def main(experiment_path):
  try:
    experiment = json.load(open(experiment_path))
  except:  # pylint: disable bare-except
    print 'Unable to open the json file at', experiment_path
    raise
  for parameter in REQUIRED_EXPERIMENT_PARAMETERS:
    assert parameter in experiment, \
        '"%s" is a required parameter, and missing from %s' % (
            parameter, experiment_path)
  dimensions = experiment['dimensions']
  additional_args_template = experiment['additional_args_template']
  task_count = experiment['task_count']
  repeats_per_task = experiment['repeats_per_task']
  rows = experiment['rows']
  try:
    for row in rows:
      row.setdefault('swarming_task_ids', [])
      if len(row['swarming_task_ids']) < task_count:
        for _ in range(task_count - len(row['swarming_task_ids'])):
          row['swarming_task_ids'].append(
              ParseSwarmingCommandResult(
                  subprocess.check_output(
                      ComposeSwarmingTaskTriggerCommand(
                          dimensions, row['isolate_hash'], repeats_per_task,
                          additional_args_template))))
    return 0
  finally:
    json.dump(
        experiment,
        open(experiment_path, 'w'),
        indent=4,
        separators=(',', ': '))


if __name__ == '__main__':
  assert len(sys.argv) > 1, 'Path to a json file expected as first argument'
  sys.exit(main(sys.argv[1]))
