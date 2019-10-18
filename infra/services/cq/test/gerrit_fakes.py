# Copyright (c) 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Common fakes used in CQ tests."""
import attr

from infra_libs import infra_types

from infra_internal.services.cq import gerrit_util
from infra_internal.services.cq.pending_manager import gerrit
from infra_internal.services.cq.test import mocks


# Keep in sync with gerrit_util_test.TEST_RAW_CHANGE_INFO.
CHANGE_INFO = gerrit_util.ChangeInfo(
    hostname=mocks.HOSTNAME,
    number=316340,
    current_revision='rev3',
    project=mocks.PROJECT_NAME,
    target_ref='refs/heads/master',
    updated=gerrit_util.parse_time('2014-03-11 00:20:08.946000000'),
    status=gerrit_util.ChangeStatus.NEW,
    submittable=True,
    is_private=False,
    owner_account_id=101,
    owner_email='owner@example.com',
    description='Title\n\nChange-Id: Ideadbeef',
    filenames=('b.cpp', 'dir/a.txt'),
    revisions=infra_types.FrozenDict(sorted([
      ('rev3', gerrit_util.RevisionInfo(
        patchset=3,
        kind=gerrit_util.RevisionKind.NO_CODE_CHANGE,
        title='Updated commit description',
        created=gerrit_util.parse_time('2014-03-11 00:20:08.946000000'),
        patch_ref='refs/changes/40/316340/3',
      )),
      ('rev2', gerrit_util.RevisionInfo(
        patchset=2,
        kind=gerrit_util.RevisionKind.REWORK,
        title='Address comments',
        created=gerrit_util.parse_time('2014-03-11 00:10:33.154300000'),
        patch_ref='refs/changes/40/316340/2',
      )),
      ('rev1', gerrit_util.RevisionInfo(
        patchset=1,
        kind=gerrit_util.RevisionKind.REWORK,
        title='Initial commit',
        created=gerrit_util.parse_time('2014-02-11 12:14:28.135200000'),
        patch_ref='refs/changes/40/316340/1',
      )),
    ])),
    labels=infra_types.FrozenDict(sorted([
      ('Commit-Queue', gerrit_util.LabelInfo(
        possible_values=(0, 1, 2),
        votes=(
          gerrit_util.VoteInfo(
            value=1,
            date=gerrit_util.parse_time('2014-03-11 00:21:08.946000000'),
            account_id=1,
            email='cqer@example.com',
          ),
        ),
        optional=True,
      )),
      ('Test-Label', gerrit_util.LabelInfo(
        possible_values=(-1, 0, 1),
        votes=(
          gerrit_util.VoteInfo(
            value=-1,
            date=gerrit_util.parse_time('2014-03-11 00:21:08.946000000'),
            account_id=42,
            email=None,
          ),
        ),
      )),
      ('Code-Review', gerrit_util.LabelInfo(
        possible_values=(-1, 0, 1),
        votes=(
          gerrit_util.VoteInfo(
            value=1,
            date=gerrit_util.parse_time('2014-03-11 00:21:08.946000000'),
            account_id=2,
            email=None,
          ),
        ),
        approved=True,
      )),
    ])),
    messages=(
      gerrit_util.ChangeMessageInfo(
        date=gerrit_util.parse_time('2014-02-11 12:10:14.311200000'),
        message='MESSAGE1',
      ),
      gerrit_util.ChangeMessageInfo(
        date=gerrit_util.parse_time('2014-02-11 12:11:14.311200000'),
        message='MESSAGE2',
      ),
    ),
    requirements=(
      gerrit_util.Requirement(
        status=gerrit_util.Requirement.Status.OK,
        fallback_text='nothing required'
      ),
    ),
)


DEPENDENCY = gerrit_util.Dependency(
    hostname=CHANGE_INFO.hostname,
    number=CHANGE_INFO.number,
    outofscope=False,
    details=CHANGE_INFO)


# Used to distinguish None from actually unspecified argument.
_default = object()


def change_info(
    number=42, patchset=4,
    earliest_equivalent_patchset=None,
    triggered_at=None,
    triggered_by_email=_default,
    dry_run=False,
    status='NEW',
    **kwargs):
  assert 0 < patchset < 20, (patchset, 'don\'t simulate Rietveld')
  earliest_equivalent_patchset = earliest_equivalent_patchset or patchset
  revs = {}
  for ps in xrange(1, patchset+1):
    rev = 'rev%d' % ps
    kind = gerrit_util.RevisionKind.REWORK
    if ps > earliest_equivalent_patchset:
      kind = gerrit_util.RevisionKind.TRIVIAL_REBASE
    revs[rev] = gerrit_util.RevisionInfo(
        patchset=ps,
        kind=kind,
        title='Title of %d' % ps,
        created=mocks.gen_dt_after(delta_sec=ps),
        patch_ref='refs/changes/%02d/%d/%d' % (number%100, number, ps))
  cq_label = CHANGE_INFO.labels['Commit-Queue']
  vote = cq_label.votes[0]
  vote = attr.evolve(
      vote,
      value=1 if dry_run else 2,
      date=triggered_at or mocks.gen_dt_after(delta_sec=3600 * patchset),
      email=(vote.email if triggered_by_email is _default
             else triggered_by_email))
  cq_label = attr.evolve(cq_label, votes=(vote,))
  if isinstance(status, basestring):
    status = gerrit_util.ChangeStatus[status]
  return attr.evolve(
      CHANGE_INFO,
      number=number,
      current_revision='rev%d' % patchset,
      revisions=revs,
      labels={'Commit-Queue': cq_label},
      status=status,
      **kwargs)


def dep(*args, **kwargs):
  outofscope = kwargs.pop('outofscope', False)
  details = kwargs.pop('details', _default)
  hard_requirement = kwargs.pop('hard_requirement', False)
  ci = change_info(*args, **kwargs)
  if details is _default:
    details = ci
  else:
    assert details is None, (type(details), details)
    details = None
  return gerrit_util.Dependency(
      ci.hostname, ci.number, outofscope, details, hard_requirement)


def cqed(*args, **kwargs):
  deps = kwargs.pop('dependencies', ())
  config_group = kwargs.pop('config_group', mocks.CONFIG_GROUP)
  ci = change_info(*args, **kwargs)
  return gerrit_util.CQedChange.fake(ci, config_group, dependencies=deps)


def cl(*args, **kwargs):
  assert 'config_group' not in kwargs, 'cl has no associatd config_group'
  return gerrit.GerritCL.from_cqed(cqed(*args, **kwargs))


def candidate(cqed_changes):
  return gerrit.GerritCandidate(cqed_changes)


def singular_candidate(*args, **kwargs):
  return candidate([cqed(*args, **kwargs)])


def attempt(cqed_changes):
  return gerrit.GerritAttempt(candidate(cqed_changes))


def singular_attempt(*args, **kwargs):
  return attempt([cqed(*args, **kwargs)])
