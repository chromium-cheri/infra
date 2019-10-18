# Copyright (c) 2012 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Common mocks."""

import copy
import datetime
import json
import logging
import os
import sys
import time

import attr
import mock
from google.protobuf import duration_pb2

from testing_support import auto_stub
from testing_support import trial_dir

from infra_internal.services.cq import async_push
from infra_internal.services.cq import buildbucket_util
from infra_internal.services.cq import gerrit_util
from infra_internal.services.cq import project_utils
from infra_internal.services.cq import zulu
from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.pending_manager import base as pending_base
from infra_internal.services.cq.pending_manager import gerrit
from infra_internal.services.cq.test import test_utils


HOSTNAME = 'x-review.example.com'
PROJECT_NAME = 'cq_test'
CONFIG_GROUP = cq_pb2.ConfigGroup(
    gerrit=[cq_pb2.ConfigGroup.Gerrit(
        url='https://' + HOSTNAME,
        projects=[cq_pb2.ConfigGroup.Gerrit.Project(
            name=PROJECT_NAME,
            ref_regexp=['refs/heads/master'],
        )],
    )],
)

COMBINABLE_CONFIG_GROUP = cq_pb2.ConfigGroup()
COMBINABLE_CONFIG_GROUP.CopyFrom(CONFIG_GROUP)
COMBINABLE_CONFIG_GROUP.combine_cls.CopyFrom(cq_pb2.CombineCLs(
    stabilization_delay=duration_pb2.Duration(seconds=360)))

CANCEL_TRYJOB_CONFIG_GROUP = cq_pb2.ConfigGroup()
CANCEL_TRYJOB_CONFIG_GROUP.CopyFrom(CONFIG_GROUP)
CANCEL_TRYJOB_CONFIG_GROUP.verifiers.tryjob.cancel_stale_tryjobs = cq_pb2.YES

PROJECT_CONFIG = project_utils.ProjectConfig(
    cq_pb2.Config(config_groups=[CONFIG_GROUP]),
    project = 'luci-project',
    revision = 'deadbeef01')
PROJECT_CONFIG_CANCEL_TRYJOBS = project_utils.ProjectConfig(
    cq_pb2.Config(config_groups=[CANCEL_TRYJOB_CONFIG_GROUP]),
    project = 'luci-project',
    revision = 'deadbeef01')

CREDENTIAL_FILE = os.path.join(
    os.path.dirname(__file__), 'data', 'fake.service.account.creds.json')


def gen_dt_after(delta_sec):
  """Generate valid timezone-aware datetime.datetime objects with known
  relative offset."""
  return zulu.utc(2014, 12, 1) + datetime.timedelta(seconds=delta_sec)


# From http://stackoverflow.com/q/1167617.
def overrides(interface_class):
  """Decorator to check that the method exists in the base class.

  Example:
    class SubClass(BaseClass):
      @overrides(BaseClass)
      def do_magic(self):
        print 'Poof!"
  """
  def overrider(method):
    message = 'method %s is not in the base class %s' % (
        method.__name__, interface_class)
    assert method.__name__ in dir(interface_class), message
    return method
  return overrider


class CLMock(pending_base.CL):
  @classmethod
  def default(cls):
    return cls(
      hostname=HOSTNAME,
      number=123,
      triggered_at=zulu.utc(2018, 10, 22, 11, 58, 58),
      patchset=4,
      earliest_equivalent_patchset=3,
      dry_run=False,
      project=PROJECT_NAME,
      target_ref='refs/heads/master',
      description='Blah/n/nFoo: bar',
      triggered_by='triggerer@example.com',
      owner='owner@example.com',
      is_private=False,
      filenames=('c.txt', 'd/a.py'),
      dependencies=())

  @overrides(pending_base.CL)
  def add_unique_comment_per_run(self, codereview_obj, comment, send_email):
    logging.debug('add_unique_comment_per_run: %s', comment)

  @overrides(pending_base.CL)
  def get_try_job_buildset(self, patchset):
    raise NotImplementedError

  @overrides(pending_base.CL)
  def get_try_job_properties(self, patchset):
    raise NotImplementedError

  @overrides(pending_base.CL)
  def get_try_job_valid_patchsets(self):
    return [self.patchset]


class AttemptMock(pending_base.Attempt):
  def __init__(self, number=42, patchset=4,
               owner='owner@example.com', description='bleh', **kwargs):
    assert 1 <= patchset <= 20, patchset
    config_group = kwargs.pop('config_group', None)
    kwargs.setdefault('project', PROJECT_NAME)
    kwargs.setdefault('hostname', HOSTNAME)
    kwargs.setdefault('triggered_at', gen_dt_after(0))
    kwargs.setdefault('target_ref', 'refs/heads/master')
    cl = attr.evolve(CLMock.default(),
        number=number, patchset=patchset, owner=owner, description=description,
        **kwargs)
    super(AttemptMock, self).__init__(cls=[cl], config_group=config_group)
    self.change_info = mock.create_autospec(gerrit_util.ChangeInfo)

  @overrides(pending_base.Attempt)
  def get_try_job_changes(self):
    raise NotImplementedError


class AsyncPushStub(async_push.AsyncPush):
  """Testing instance of AsyncPush."""

  def __init__(self, now=time.time, bigquery_client=None):
    super(AsyncPushStub, self).__init__(
        url='http://localhost', password='pwd',
        bigquery_client=bigquery_client, now=now)
    self._packets = []

  @overrides(async_push.AsyncPush)
  def _enqueue_legacy_event(self, event):
    self._packets.append(event)

  def pop_packets(self):
    packets = self._packets
    self._packets = []
    return packets

  def pop_actions(self):
    packets = self.pop_packets()
    return [i.fields['action'] for i in packets if 'action' in i.fields]


class TestCase(trial_dir.TestCase):
  def setUp(self):
    super(TestCase, self).setUp()
    self.buildbucket = mock.create_autospec(buildbucket_util.Buildbucket,
                                            spec_set=True)
    self.bigquery_client = mock.Mock()
    self.bigquery_client.create_rows.return_value = None
    # hardcode now() to fixed value to ensure text expectations don't depend on
    # actual time of the run.
    now_timestamp = (zulu.utc(2018, 12, 24) - zulu.EPOCH).total_seconds()
    self.status_app = AsyncPushStub(
        bigquery_client=self.bigquery_client,
        now=lambda: now_timestamp)
    self.attempt = AttemptMock()

  def tearDown(self):
    self.status_app.close()
    super(TestCase, self).tearDown()

  def wait_for_async_push_theads(self):
    logging.debug('waiting for async push threads to process all items...')
    self.status_app._async_bq_sender._queue.join()
    logging.debug('async push thread processed all items.')

  def get_bigquery_events(self):
    self.wait_for_async_push_theads()
    events = []
    for call in self.status_app._bigquery_client.create_rows.mock_calls:
      # Actual call is <obj>.create_rows(table, rows).
      _, (_, rows), _ = call
      events.extend(async_push._CQEvent(*row) for row in rows)
    return events

  def get_events_for_expectations(self):
    return {'bigquery': [e.asdict() for e in self.get_bigquery_events()]}
