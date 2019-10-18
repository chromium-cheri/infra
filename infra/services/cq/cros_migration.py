# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""CrOS migration helpers.

TODO(tandrii): delete after crbug/965615.
"""

import logging
import re

from infra_internal.services.cq import gerrit_util
from infra_internal.services.cq.verification import base


# TODO(crbug/965615): delete after migration of CrOS is completed.
# If a CL has >0 vote for this label, the CL is designated to CrOS legacy CQ
# regardless config of LUCI CQ.
# Normally, only LUCI CQ can set this label to delegate CLs to CrOS legacy CQ.
LEGACY_LABEL = 'Legacy-Commit-Queue'


def has_legacy_vote(change_info):
  """Returns whether given ChangeInfo has vote for `LEGACY_LABEL`."""
  if change_info is None:
    # Change was deleted or CQ lost access to it.
    return False
  legacy_label_info = change_info.labels.get(LEGACY_LABEL)
  if not legacy_label_info:
    return False
  return any(v.value > 0 for v in legacy_label_info.votes)


def _is_cl_for_legacy(change_info, config_group):
  """Returns whether Gerrit CL  should be handled by legacy CQ.

  Args:
    change_info (gerrit_util.ChangeInfo): gerrit CL.
    config_group (cq_pb2.ConfigGroup): config applicable to the change_info.
  """
  if has_legacy_vote(change_info):
    return True
  for g in config_group.gerrit:
    if gerrit_util.gerrit_host_from_url(g.url) != change_info.hostname:
      continue
    for p in g.projects:
      if p.name != change_info.project:
        continue
      if not p.HasField('cros_migration'):
        return False
      # Only in case of cros_migration, there may be >1 projects{} block in
      # config to vary luci_percentage for different refs of the same repo.
      if not p.ref_regexp:
        regexp = '^refs/heads/master$'
      else:
        regexp = '^%s$' % ('|'.join('(%s)' % r for r in p.ref_regexp))
      if not re.match(regexp, change_info.target_ref):
        continue
      # luci_percentage is how much % to send to LUCI CQ, hence negation below.
      return not base.is_in_experiment(
          p.cros_migration.luci_percentage, change_info.number)
  logging.critical(
      '%s/%s @ %s does not match any in %s',
      change_info.hostname, change_info.project, change_info.target_ref,
      config_group)
  assert False, 'a config_group must match host/project of change_info.'


def is_for_legacy(cl, config_group):
  """Returns whether Gerrit CL or any its dependencies should be handled by
  legacy CQ.

  Args:
    cl (pending_manager.gerrit.GerritCL): gerrit CL.
    config_group (cq_pb2.ConfigGroup): config applicable to the CL.
  """
  if _is_cl_for_legacy(cl.change_info, config_group):
    return True
  for dep in cl.dependencies:
    if dep.outofscope:
      return True
    # Temporary measure to onboard just a single repo of many to LUCI CQ,
    # making all legit dependencies out of scope for LUCI CQ.
    if _is_cl_for_legacy(dep.details, config_group):
      return True
  return False
