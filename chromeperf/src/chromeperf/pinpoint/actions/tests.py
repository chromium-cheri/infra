# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import dataclasses
import typing

from google.cloud import datastore
from chromeperf.pinpoint.actions import updates
from chromeperf.pinpoint.models import task as task_module


@dataclasses.dataclass
class MarkTestFailedAction(updates.ErrorAppendingMixin):
    job: typing.Any
    task: task_module.Task
    datastore_client: datastore.Client
    reason: str
    message: str

    def __str__(self):
        return f'MarkTestFailedAction(task = {self.task.id})'

    @updates.log_transition_failures
    def __call__(self, _):
        return self.update_task_with_error(
            datastore_client=self.datastore_client,
            job=self.job,
            task=self.task,
            payload=self.task.payload,
            reason=self.reason,
            message=self.message,
        )
