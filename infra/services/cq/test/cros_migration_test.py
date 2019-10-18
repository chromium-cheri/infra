# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime
import unittest

import attr

from infra_internal.services.cq import cros_migration
from infra_internal.services.cq import gerrit_util
from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.test import gerrit_fakes
from infra_internal.services.cq.test import mocks


class CrOSMigrationTest(unittest.TestCase):
  def test_not_legacy_is_default(self):
    config_group = cq_pb2.ConfigGroup(
        gerrit=[cq_pb2.ConfigGroup.Gerrit(
            url='https://' + mocks.HOSTNAME,
            projects=[cq_pb2.ConfigGroup.Gerrit.Project(name='luci')],
        )],
    )
    cl = gerrit_fakes.cl(project='luci')
    self.assertFalse(cros_migration.is_for_legacy(cl, config_group))

  def test_maybe_legacy(self):
    config_group = cq_pb2.ConfigGroup(
        gerrit=[cq_pb2.ConfigGroup.Gerrit(
            url='https://' + mocks.HOSTNAME,
            projects=[cq_pb2.ConfigGroup.Gerrit.Project(
                name='percentage-based',
                cros_migration=cq_pb2.ConfigGroup.Gerrit.Project.CrOSMigration(
                    luci_percentage=50.0,
                )
            )],
        )],
    )
    cl = gerrit_fakes.cl(project='percentage-based')
    self.assertTrue(cros_migration.is_for_legacy(cl, config_group))
    config_group.gerrit[0].projects[0].cros_migration.luci_percentage = 0.0
    self.assertTrue(cros_migration.is_for_legacy(cl, config_group))
    config_group.gerrit[0].projects[0].cros_migration.luci_percentage = 100.0
    self.assertFalse(cros_migration.is_for_legacy(cl, config_group))

  def test_maybe_legacy_dup_project_blocks(self):
    config_group = cq_pb2.ConfigGroup(gerrit=[cq_pb2.ConfigGroup.Gerrit(
        url='https://' + mocks.HOSTNAME,
        projects=[
          cq_pb2.ConfigGroup.Gerrit.Project(
              name='percentage-based',
              ref_regexp=['refs/heads/0'],
              cros_migration=cq_pb2.ConfigGroup.Gerrit.Project.CrOSMigration(
                  luci_percentage=0.0001,  # ie 99.9999% legacy.
              )
          ),
          cq_pb2.ConfigGroup.Gerrit.Project(
              name='percentage-based',
              ref_regexp=['refs/heads/1'],
              cros_migration=cq_pb2.ConfigGroup.Gerrit.Project.CrOSMigration(
                  luci_percentage=0.0001, # ie 99.9999% legacy.
              )
          ),
        ],
    )])
    cl0 = gerrit_fakes.cl(project='percentage-based', target_ref='refs/heads/0')
    cl1 = gerrit_fakes.cl(project='percentage-based', target_ref='refs/heads/1')

    self.assertTrue(cros_migration.is_for_legacy(cl0, config_group))
    self.assertTrue(cros_migration.is_for_legacy(cl1, config_group))

    config_group.gerrit[0].projects[0].cros_migration.luci_percentage = 100.0
    self.assertFalse(cros_migration.is_for_legacy(cl0, config_group))
    self.assertTrue(cros_migration.is_for_legacy(cl1, config_group))

    config_group.gerrit[0].projects[1].cros_migration.luci_percentage = 100.0
    self.assertFalse(cros_migration.is_for_legacy(cl0, config_group))
    self.assertFalse(cros_migration.is_for_legacy(cl1, config_group))

  def test_legacy_dep(self):
    config_group = cq_pb2.ConfigGroup(
        gerrit=[cq_pb2.ConfigGroup.Gerrit(
            url='https://' + mocks.HOSTNAME,
            projects=[
              cq_pb2.ConfigGroup.Gerrit.Project(name='luci'),
              cq_pb2.ConfigGroup.Gerrit.Project(
                name='legacy',
                cros_migration=cq_pb2.ConfigGroup.Gerrit.Project.CrOSMigration(
                    luci_percentage=0.0,
                )
              ),
            ],
        )],
    )
    cl = gerrit_fakes.cl(
        project='luci',
        dependencies=(gerrit_fakes.dep(project='legacy'),))
    self.assertTrue(cros_migration.is_for_legacy(cl, config_group))

  def test_has_legacy_vote(self):
    without = gerrit_fakes.CHANGE_INFO
    self.assertFalse(cros_migration.has_legacy_vote(without))
    self.assertTrue(cros_migration.has_legacy_vote(add_legacy_vote(without)))


def add_legacy_vote(change):
  if isinstance(change, gerrit_util.CQedChange):
    change_info = add_legacy_vote(change.change_info)
    return gerrit_util.CQedChange.fake(
        change_info, change.config_group, change.dependencies)

  assert isinstance(change, gerrit_util.ChangeInfo), type(change)
  labels = dict(change.labels)
  assert cros_migration.LEGACY_LABEL not in labels
  labels[cros_migration.LEGACY_LABEL] = gerrit_util.LabelInfo(
      possible_values=(0, 1),
      votes=(
        gerrit_util.VoteInfo(
          value=1,
          date=gerrit_util.parse_time('2014-03-11 00:21:08.946000000'),
          account_id=42,
        ),
      ),
  )
  return attr.evolve(change, labels=labels)
