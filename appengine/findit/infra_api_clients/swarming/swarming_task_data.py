# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


def GetTagsDict(raw_tags):
  tags = {}
  for raw_tag in raw_tags:
    key, value = raw_tag.split(':')
    tags[key] = value
  return tags


class SwarmingTaskData(object):
  """Represent a swarming task's data."""

  def __init__(self, item):
    self.task_id = item.get('task_id')
    self.outputs_ref = item.get('outputs_ref')
    self.tags = GetTagsDict(item.get('tags', []))
    self.inputs_ref = self.tags.get('data')
    self.failure = item.get('failure')
    self.internal_failure = item.get('internal_failure')
    self.build_failure = self.failure and not self.internal_failure
