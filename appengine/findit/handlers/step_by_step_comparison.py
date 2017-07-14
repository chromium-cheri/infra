# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Given two tryjob urls, compare their executions."""

import json

from common import rpc_util
from gae_libs.handlers.base_handler import BaseHandler
from gae_libs.handlers.base_handler import Permission
from gae_libs.http.http_client_appengine import HttpClientAppengine
from libs import time_util

from waterfall import buildbot


def _Flatten(build_info):
  steps = []
  labels = set()
  if 'name' in build_info['step']:
    steps.append(build_info['step'])
    labels.add(build_info['step']['name'])
  for step in build_info['step'].get('substep', []):
    inner_steps, inner_labels = _Flatten(step)
    steps += inner_steps
    labels = labels | inner_labels
  return steps, labels


def _GetStepsForTryJob(url, http_client):
  if not buildbot.ValidateBuildUrl(url):
    raise ValueError('Invalid Url')
  build_info = json.loads(buildbot.GetBuildInfo(url, http_client))
  return _Flatten(build_info)


def _FindLabel(label, steps):
  for s in steps:
    if s.get('name') == label:
      return s


def _ArrangeStepsSideBySide(steps_and_labels_a, steps_and_labels_b):
  steps_a, labels_a = steps_and_labels_a
  steps_b, labels_b = steps_and_labels_b
  table = [[], []]
  common_labels = labels_a & labels_b
  while steps_a and steps_b:
    top_a = steps_a[0].get('name')
    top_b = steps_b[0].get('name')
    if top_a == top_b:
      table[0].append(steps_a.pop(0))
      table[1].append(steps_b.pop(0))
    elif top_a not in common_labels:
      table[0].append(steps_a.pop(0))
      table[1].append(None)
    elif top_b not in common_labels:
      table[0].append(None)
      table[1].append(steps_b.pop(0))
    else:
      # Out of order, use a's order
      table[0].append(steps_a[0])
      matching_step = _FindLabel(top_a, steps_b)
      table[1].append(matching_step)
      steps_a.pop(0)
      steps_b.remove(matching_step)
  if steps_a:
    b_side = [None] * len(steps_a)
    table[0].extend(steps_a)
    table[1].extend(b_side)
  if steps_b:
    a_side = [None] * len(steps_b)
    table[0].extend(a_side)
    table[1].extend(steps_b)
  return table


def _ParseTime(t):
  # Discard nanosecond data and Zulu time suffix.
  seconds, sub_second = t.split('.')
  t = '.'.join([seconds, sub_second[:6]])
  return time_util.DatetimeFromString(t)


def _ComputeElapsedTime(step):
  if step and 'ended' in step and 'started' in step:
    return (_ParseTime(step.get('ended')) -
            _ParseTime(step.get('started'))).total_seconds()
  return 0


def _MakeRow(left, right):
  left = left or {}
  right = right or {}
  result = [
      left.get('name'),
      _ComputeElapsedTime(left),
      right.get('name'),
      _ComputeElapsedTime(right), None
  ]
  result[4] = result[3] - result[1]
  return result


class StepByStepComparison(BaseHandler):
  PERMISSION_LEVEL = Permission.ANYONE

  def HandleGet(self):
    left_url = self.request.get('try_job_a')
    right_url = self.request.get('try_job_b')
    http_client = HttpClientAppengine()
    table = _ArrangeStepsSideBySide(
        _GetStepsForTryJob(left_url, http_client),
        _GetStepsForTryJob(right_url, http_client))

    rows = []

    # Accumulators for step duration sums.
    common_left = common_right = only_left = only_right = 0
    # Counters for number of steps.
    common_steps = left_only_steps = right_only_steps = 0

    for i in range(len(table[0])):
      row = _MakeRow(table[0][i], table[1][i])
      rows.append(row)
      if row[1] and row[3]:
        common_left += row[1]
        common_right += row[3]
        common_steps += 1
      elif row[3]:
        only_right += row[3]
        right_only_steps += 1
      else:
        only_left += row[1]
        left_only_steps = 1

    return {
        'data': {
            'left_url': left_url,
            'right_url': right_url,
            'rows': rows,
            'common_left_sum': common_left,
            'common_right_sum': common_right,
            'common_steps_count': common_steps,
            'only_left_sum': only_left,
            'only_right_sum': only_right,
            'only_left_count': left_only_steps,
            'only_right_count': right_only_steps,
        }
    }
