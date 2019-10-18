# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Unit tests for GerritPendingManager."""

import copy
import datetime
import logging
import threading
import unittest

import attr
import mock
import requests.exceptions
from google.protobuf import duration_pb2

from infra_libs import infra_types
from infra_libs import ts_mon

from infra_internal.services.cq import tryjob_cancelator
from infra_internal.services.cq import errors
from infra_internal.services.cq import gerrit_util
from infra_internal.services.cq import project_utils
from infra_internal.services.cq import service_util
from infra_internal.services.cq import zulu
from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.pending_manager import base
from infra_internal.services.cq.pending_manager import gerrit as gpm
from infra_internal.services.cq.test import cros_migration_test
from infra_internal.services.cq.test import gerrit_fakes
from infra_internal.services.cq.test import gerrit_util_test
from infra_internal.services.cq.test import mocks


_REVISION_CREATED_GERRIT = '2014-03-12 10:12:14.000000'
_NO_DEPS = ()


def _cqed_of_pm(change_info, pm):
  return gerrit_util.CQedChange.fake(
      change_info, pm._config.config_groups[0], dependencies=())


def ts_after_cur_rev(**kwargs):
  return (
      gerrit_util.parse_time(_REVISION_CREATED_GERRIT) +
      datetime.timedelta(**kwargs))


def _get_raw_change_info(cq_votes=None, number=None, project=mocks.PROJECT_NAME,
                         messages=None, current_revision='THIRD', desc=None,
                         owner_account_id=None, status=None):
  res = copy.deepcopy(gerrit_util_test.TEST_RAW_CHANGE_INFO)
  res['status'] = status or 'NEW'
  res['project'] = project
  res['current_revision'] = current_revision
  number = number or 345678
  res['_number'] = number
  res['change_id'] = 'I%s' % res['_number']
  res['id'] = '%s~%s~%s' % (res['project'], res['branch'], res['change_id'])
  if owner_account_id:
    res['owner']['_account_id'] = owner_account_id
  res['revisions'].setdefault(current_revision, {})
  res['revisions'][current_revision]['_number'] = 3
  res['revisions'][current_revision]['created'] = _REVISION_CREATED_GERRIT
  res['revisions'][current_revision].setdefault('commit', {
    'parents': [{}],
  })['message'] = (
      desc if desc else 'Description %s' % res['_number'])
  res['revisions'][current_revision]['files'] = {'some/file.py': {}}
  res['revisions'][current_revision]['kind'] = 'REWORK'
  res['revisions'][current_revision]['description'] = 'patchset title'
  res['revisions'][current_revision]['ref'] = 'refs/changes/%d/%d/3' % (
      number % 100, number)
  _set_cq_label_data(res, cq_votes)
  if messages:
    res['messages'].extend(
        {
          'id': 1 + i + len(res['messages']),
          'date': gerrit_util.format_time(ts_after_cur_rev(seconds=i+1)),
          'message': m,
        } for i, m in enumerate(messages)
    )
  return res


def _get_change_info(cq_votes=None, number=None, project=mocks.PROJECT_NAME,
                     messages=None, current_revision='THIRD',
                     desc=None, owner_account_id=None,
                     hostname=mocks.HOSTNAME, status=None):
  return gerrit_util.ChangeInfo.from_raw(
      hostname,
      _get_raw_change_info(
          cq_votes, number, project, messages, current_revision, desc,
          owner_account_id, status))


def _get_cqed_change(
    cq_votes=None, config_group=mocks.CONFIG_GROUP, dependencies=(), **kwargs):
  ci = _get_change_info(cq_votes, **kwargs)
  return gerrit_util.CQedChange.fake(ci, config_group, dependencies)


def _get_cl(**kwargs):
  return gpm.GerritCL.from_cqed(_get_cqed_change(**kwargs))


def _get_singular_candidate(**kwargs):
  cqed = _get_cqed_change(**kwargs)
  return gpm.GerritCandidate([cqed])


def _get_singular_attempt(**kwargs):
  candidate = _get_singular_candidate(**kwargs)
  return gpm.GerritAttempt(candidate)


def _set_cq_label_data(raw_change_info, cq_votes=None):
  # If given, cq_votes is a list of either:
  #  * vote
  #  * (vote, date)
  #  * (vote, date, account_id)
  #  * {<whatever properties>}
  res = {
    u'values': {
      u' 0': u'Not Ready',
      u'+1': u'Dry Run',
      u'+2': u'Ready',
    }
  }
  if cq_votes is not None:
    res['all'] = []
    for i, v in enumerate(cq_votes):
      if isinstance(v, dict):
        res['all'].append(v)
        continue

      date = gerrit_util.format_time(ts_after_cur_rev(minutes=1))
      account_id = i + 1
      if isinstance(v, tuple) and len(v) == 3:
        vote, date, account_id = v
      elif isinstance(v, tuple) and len(v) == 2:
        vote, date = v
        if isinstance(date, datetime.datetime):
          date = gerrit_util.format_time(date)
      else:
        assert isinstance(v, int), ('invalid vote %r' % v)
        vote = v
        if vote == 0:
          date = None  # That's what is observed to be returned by Gerrit.

      approval = {
        '_account_id': account_id,
        'email': 'r%i@example.com' % account_id,
        'value': vote,
      }
      if date:
        approval['date'] = date
      res['all'].append(approval)
  raw_change_info.setdefault('labels', {})['Commit-Queue'] = res


def _add_message(change, message, timestamp):
  if isinstance(change, gerrit_util.CQedChange):
    change_info = _add_message(change.change_info, message, timestamp)
    return gerrit_util.CQedChange.fake(
        change_info, change.config_group, change.dependencies)

  assert isinstance(change, gerrit_util.ChangeInfo), type(change)
  messages = list(change.messages)
  messages.append(gerrit_util.ChangeMessageInfo(timestamp, message))
  return attr.evolve(change, messages=tuple(messages))


def _add_message_with_bot_data(
    change_info_or_cqed, timestamp, action, attempt=None):
  if isinstance(change_info_or_cqed, gerrit_util.ChangeInfo):
    cqed = gerrit_util.CQedChange.fake(
        change_info_or_cqed, mocks.CONFIG_GROUP, ())
    cqed = _add_message_with_bot_data(cqed, timestamp, action, attempt)
    return cqed.change_info

  assert isinstance(change_info_or_cqed, gerrit_util.CQedChange), type(
      change_info_or_cqed)
  cqed = change_info_or_cqed
  triggered_at = gpm._get_cq_triggered_info(cqed.change_info).timestamp
  attempt = attempt or gpm.GerritAttempt(gpm.GerritCandidate([cqed]))
  if action == 'cancel':
    message = gpm._make_cq_self_canceled_message(
        'For human', triggered_at, cqed.change_info.current_revision,
        attempt.cls)
  else:
    assert action == 'start'
    message = 'CQ trying the patch\n\n%s' % gpm._make_bot_data(
        'start', triggered_at, cqed.change_info.current_revision,
        attempt.cls)
  return _add_message(cqed, message, timestamp)


def _add_cq_vote(change_info_or_cqed, **kwargs):
  if isinstance(change_info_or_cqed, gerrit_util.CQedChange):
    cqed = change_info_or_cqed
    return gerrit_util.CQedChange.fake(
        _add_cq_vote(cqed.change_info, **kwargs),
        cqed.config_group, cqed.dependencies)

  assert isinstance(change_info_or_cqed, gerrit_util.ChangeInfo), type(
      change_info_or_cqed)
  ci = change_info_or_cqed
  ci = change_info_or_cqed
  vote = gerrit_util.VoteInfo(
      value=1,
      date=ci.current_revision_info.created + datetime.timedelta(seconds=10),
      account_id=777)
  if kwargs:
    vote = attr.evolve(vote, **kwargs)
  labels = dict(ci.labels)
  cq_label = labels.get('Commit-Queue', gerrit_util.LabelInfo(
      possible_values=(0,1,2), votes=()))
  labels['Commit-Queue'] = attr.evolve(
      cq_label, votes=tuple(list(cq_label.votes) + [vote]))
  return attr.evolve(ci, labels=labels)


def _add_revision(change_info_or_cqed, revision, **kwargs):
  if isinstance(change_info_or_cqed, gerrit_util.CQedChange):
    cqed = change_info_or_cqed
    return gerrit_util.CQedChange.fake(
        _add_revision(cqed.change_info, **kwargs),
        cqed.config_group, cqed.dependencies)

  assert isinstance(change_info_or_cqed, gerrit_util.ChangeInfo), type(
      change_info_or_cqed)
  ci = change_info_or_cqed
  assert revision not in ci.revisions, (rev, ci.revisions.keys())

  rev_info = gerrit_util.RevisionInfo(
      patchset=1 + ci.current_revision_info.patchset,
      kind=gerrit_util.RevisionKind.REWORK,
      title='rework',
      created=ci.current_revision_info.created + datetime.timedelta(hours=1),
      patch_ref='refs/changes/%02d/%d/%d' % (
          ci.number % 100, ci.number, 1 + ci.current_revision_info.patchset))
  if kwargs:
    rev_info = attr.evolve(rev_info, **kwargs)
  revs = dict(ci.revisions)
  revs[revision] = rev_info
  return attr.evolve(ci, revisions=revs, current_revision=revision)


class PreviousCanceledAttemptsTestCase(unittest.TestCase):
  when = gerrit_util.parse_time('2014-05-05 00:00:00.000000000')

  def test_no_canceled_attempts(self):
    self.assertIsNone(gpm._get_cq_self_canceled_tstamp(_get_change_info()))

  def test_no_canceled_attempts_for_current_patchset(self):
    ci = _get_change_info(cq_votes=[(1, self.when)])
    ci = _add_message_with_bot_data(
        ci,
        timestamp=self.when + datetime.timedelta(seconds=10),
        action='cancel')
    ci = _add_revision(
        ci, 'new_revision', created=self.when + datetime.timedelta(hours=1))
    self.assertIsNone(gpm._get_cq_self_canceled_tstamp(ci))

  def test_canceled_attempt(self):
    ci = _get_change_info(cq_votes=[(1, self.when)])
    ci = _add_message_with_bot_data(
        ci, self.when + datetime.timedelta(seconds=10), action='cancel')
    self.assertEqual(self.when, gpm._get_cq_self_canceled_tstamp(ci))

  def test_many_canceled_attempts(self):
    sec = datetime.timedelta(seconds=1)
    cqed1 = _get_cqed_change(cq_votes=[(1, self.when + 1 * sec)], number=1)
    cqed2 = _get_cqed_change(cq_votes=[(1, self.when + 2 * sec)], number=2)
    attempt = gpm.GerritAttempt(gpm.GerritCandidate([cqed1, cqed2]))

    cqed1_mod = _add_message_with_bot_data(
        cqed1, self.when + 6 * sec, 'cancel', attempt)
    cqed2_mod = _add_message_with_bot_data(
        cqed2, self.when + 6 * sec, 'cancel', attempt)
    self.assertEqual(
        self.when + 1 * sec,
        gpm._get_cq_self_canceled_tstamp(cqed1_mod.change_info))
    self.assertEqual(
        self.when + 2 * sec,
        gpm._get_cq_self_canceled_tstamp(cqed2_mod.change_info))


class IsTriggeredTestCase(unittest.TestCase):
  def test_triggered_max(self):
    change_info = _get_change_info(cq_votes=[0, 1, 2])
    triggered = gpm._get_cq_triggered_info(change_info)
    self.assertEqual(triggered.mode, gerrit_util.CQVote.FULL_RUN)
    self.assertTrue(gpm._is_cq_triggered(change_info))

  def test_triggered_max_whatever_date(self):
    change_info = _get_change_info(cq_votes=[
      (2, '2014-05-02 12:10:44.383000000'),
      (1, '2014-05-03 12:10:44.383000000'),  # 1 day later, but will be ignored.
    ])
    triggered = gpm._get_cq_triggered_info(change_info)
    self.assertEqual(triggered.mode, gerrit_util.CQVote.FULL_RUN)
    self.assertEqual(triggered.timestamp,
                     gerrit_util.parse_time(
                         '2014-05-02 12:10:44.383000000'))
    self.assertTrue(gpm._is_cq_triggered(change_info))

  def test_triggered_choose_earliest_among_equal_votes(self):
    change_info = _get_change_info(cq_votes=[
      (1, '2014-04-30 12:10:44.383000000'),
      (2, '2014-05-01 12:10:44.383000000'),  # First CQ+2 vote wins.
      (2, '2014-05-02 12:10:44.383000000'),
      (1, '2014-05-03 12:10:44.383000000'),  # 1 day later, but will be ignored.
    ])
    triggered = gpm._get_cq_triggered_info(change_info)
    self.assertEqual(triggered.mode, gerrit_util.CQVote.FULL_RUN)
    self.assertEqual(triggered.timestamp,
                     gerrit_util.parse_time('2014-05-01 12:10:44.383000000'))
    self.assertTrue(gpm._is_cq_triggered(change_info))

  def test_triggered(self):
    change_info = _get_change_info(cq_votes=[
      {
        '_account_id': 12345,
        'email': 'voter@example.com',
        'value': 1,
        'date': '2014-04-04 12:10:44.383000000',
      }
    ])
    self.assertTrue(gpm._is_cq_triggered(change_info))
    triggered = gpm._get_cq_triggered_info(change_info)
    self.assertEqual(triggered.timestamp,
                     gerrit_util.parse_time('2014-04-04 12:10:44.383000000'))
    self.assertEqual(triggered.mode, gerrit_util.CQVote.DRY_RUN)
    self.assertEqual(triggered.email, 'voter@example.com')
    self.assertEqual(triggered.account_id, 12345)

  def test_triggered_by_vote_copy_to_new_patchset(self):
    cq_1_voted = '2014-04-04 12:10:44.383000000'
    ps_created = '2014-05-05 13:11:45.494000000'
    raw = _get_raw_change_info(cq_votes=[(1, cq_1_voted)],
                               current_revision='deadbeef')
    raw['revisions']['deadbeef']['created'] = ps_created

    triggered = gpm._get_cq_triggered_info(gerrit_util.ChangeInfo.from_raw(
        mocks.HOSTNAME, raw))
    self.assertEqual(
        triggered.timestamp, gerrit_util.parse_time(ps_created))

  def test_triggered_after_canceled(self):
    first_voted_at = gerrit_util.parse_time('2019-04-02 12:10:44.383000000')
    canceled_at = first_voted_at + datetime.timedelta(hours=1)
    revoted_at = first_voted_at + datetime.timedelta(hours=6)
    ci = _get_change_info(cq_votes=[(1, first_voted_at)])
    ci = _add_message_with_bot_data(ci, canceled_at, 'cancel')
    self.assertEqual(first_voted_at, gpm._get_cq_self_canceled_tstamp(ci))

    ci = _add_cq_vote(ci, value=2, date=revoted_at)
    triggered = gpm._get_cq_triggered_info(ci)
    self.assertEqual(triggered.timestamp, revoted_at)
    self.assertEqual(triggered.mode, gerrit_util.CQVote.FULL_RUN)

  def test_triggered_after_canceled_other_patchset(self):
    change_info = _get_change_info(
      cq_votes=[(1, '2014-04-04 12:10:44.383000000')],
      number=777,
      messages=[
        gpm._make_cq_self_canceled_message(
            'human readable',
            gerrit_util.parse_time(
                # Even though 10s later than vote, it's diff patchset.
                '2014-04-04 12:10:54.383000000'),
            'other_revision',
            attempt_cls=[
              gerrit_util.IdentifiedChange(hostname=mocks.HOSTNAME, number=777),
            ],
        ),
      ],
      current_revision='current_revision',
    )
    triggered = gpm._get_cq_triggered_info(change_info)
    self.assertEqual(triggered.timestamp,
                     gerrit_util.parse_time(
                        '2014-04-04 12:10:44.383000000'))
    self.assertEqual(triggered.mode, gerrit_util.CQVote.DRY_RUN)

  def test_triggered_no_vote_value_is_ignored(self):
    change_info = _get_change_info(cq_votes=[
      {'_account_id': 123, 'email': 'r123@example.com'},
      1,
      0,
    ])
    triggered = gpm._get_cq_triggered_info(change_info)
    self.assertEqual(triggered.mode, gerrit_util.CQVote.DRY_RUN)
    self.assertTrue(gpm._is_cq_triggered(change_info))

  def test_triggered_weird_value(self):
    change_info = _get_change_info(cq_votes=[
      {'_account_id': 123, 'email': 'r123@example.com'},
      (100, '2014-04-04 12:10:44.383000000'),
      0,
    ])
    triggered = gpm._get_cq_triggered_info(change_info)
    self.assertEqual(triggered.mode, gerrit_util.CQVote.FULL_RUN)
    self.assertTrue(gpm._is_cq_triggered(change_info))

  def test_not_enough_info(self):
    # Missing approvals (no 'all' field).
    change_info = _get_change_info(cq_votes=None)
    self.assertIsNone(gpm._get_cq_triggered_info(change_info))

  def test_no_votes(self):
    change_info = _get_change_info(cq_votes=[])
    self.assertIsNone(gpm._get_cq_triggered_info(change_info))
    self.assertFalse(gpm._is_cq_triggered(change_info))

  def test_not_triggered(self):
    change_info = _get_change_info(cq_votes=[0])
    self.assertIsNone(gpm._get_cq_triggered_info(change_info))
    self.assertFalse(gpm._is_cq_triggered(change_info))

  def test_is_canceled(self):
    when = gerrit_util.parse_time('2014-04-04 12:10:44.383000000')
    ci = _get_change_info(cq_votes=[(1, when)])
    ci = _add_message_with_bot_data(
        ci,
        when + datetime.timedelta(seconds=10),
        action='cancel')
    self.assertIsNone(gpm._get_cq_triggered_info(ci))


class CQCommentMessageTest(unittest.TestCase):
  def test_parse(self):
    self.assertEqual(gpm._parse_cq_message('msg.\nBot data: {"mode": 1}'),
                     (u'msg.', {u'mode': 1}))
    self.assertEqual(gpm._parse_cq_message('Bot data: []'), (u'', []))

  def test_parse_bad(self):
    self.assertIsNone(gpm._parse_cq_message('this "string" is not even json'))
    self.assertIsNone(gpm._parse_cq_message('Bot data: but this ain\'t json'))


class CommonTestCase(mocks.TestCase):
  def setUp(self):
    super(CommonTestCase, self).setUp()
    ts_mon.reset_for_unittest()
    self._pm = None
    self._gerrit = mock.create_autospec(gerrit_util.Gerrit, spec_set=True)

  def tearDown(self):
    if self._pm:
      self._pm.close()

  def new_pm(self, config=mocks.PROJECT_CONFIG):
    assert not self._pm
    self._pm = gpm.GerritPendingManager(
        config=config,
        rpc_clients=service_util.RPCClients(
            self.status_app, self._gerrit, None, None),
        tryjob_cancelator=tryjob_cancelator.Cancelator.fake(config))
    return self._pm


class GerritCandidateTest(CommonTestCase):
  def test_basic(self):
    time11 = mocks.gen_dt_after(3600)
    time22 = mocks.gen_dt_after(7200)
    cqed11 = gerrit_fakes.cqed(11, dry_run=True, triggered_at=time11)
    dep11 = gerrit_util.Dependency(
        cqed11.hostname, 11, outofscope=False, details=cqed11.change_info)
    cqed22 = gerrit_fakes.cqed(
        22, dry_run=True, triggered_at=time22, dependencies=(dep11,))
    t11 = gpm._get_cq_triggered_info(cqed11.change_info)
    t22 = gpm._get_cq_triggered_info(cqed22.change_info)
    self.assertEqual(t11.timestamp, time11)
    self.assertEqual(t22.timestamp, time22)

    # Sorted order of CLs. time22 is the most recently triggered.
    candidate1122 = gpm.GerritCandidate([cqed11, cqed22])
    candidate2211 = gpm.GerritCandidate([cqed22, cqed11])
    self.assertEqual(candidate1122, candidate2211)
    self.assertEqual(
        [(cl.number, cl.triggered_at) for cl in candidate2211.cls],
        [(22, time22), (11, time11)])
    self.assertEqual(
        repr(candidate2211),
        ('GerritCandidate(x-review.example.com/22, x-review.example.com/11)'))
    self.assertEqual(repr(candidate2211), str(candidate2211))

  def test_unique_attempt_key(self):
    vote1 = (1, '2014-05-01 12:10:44.383000000')
    vote2 = (2, '2014-05-02 12:10:44.383000000')
    candidate_old = _get_singular_candidate(cq_votes=[vote1])
    candidate_new = _get_singular_candidate(cq_votes=[vote1, vote2])
    attempt_old = gpm.GerritAttempt(candidate_old)
    attempt_new = gpm.GerritAttempt(candidate_new)
    self.assertEqual(
        candidate_old.unique_attempt_key,
        attempt_old.unique_attempt_key)
    self.assertEqual(
        candidate_new.unique_attempt_key,
        attempt_new.unique_attempt_key)
    self.assertNotEqual(
        candidate_old.unique_attempt_key,
        candidate_new.unique_attempt_key)

    self.assertNotEqual(attempt_old.monitoring_attempt_key,
                        attempt_new.monitoring_attempt_key)
    # If this fails, make sure you want to change hashing scheme AND
    # understand the implications of doing so since changes may apply in the
    # middle of CQ attempt, resulting in one attempt being referenced by 2
    # identifiers which will break assumptions of customer queries
    # on top of CQ, Buildbucket, Swarming BigQuery data.
    self.assertEqual(attempt_old.monitoring_attempt_key,
                     '9382d88bfc1ee6b877c59285c795829e8101569646fe2ed836c9000d')
    self.assertEqual(attempt_new.monitoring_attempt_key,
                     '2db63baf6e3d90cb080a92c2132c1931b9c20261d890a0b0cdbc308b')

  def test_get_try_job_valid_patchsets_smoke(self):
    attempt = _get_singular_attempt(cq_votes=[1])
    self.assertEqual(attempt.get_try_job_valid_patchsets(), [3])


class GerritCLTest(unittest.TestCase):
  def test_basic(self):
    cl = _get_cl(
        cq_votes=[1], number=345678,
        current_revision='THIRD',
        desc='H\n\nCOMMIT=False',
        hostname='test-review.example.com',
        dependencies=())
    self.assertEqual(cl.get_patch_ref(cl.patchset), 'refs/changes/78/345678/3')
    self.assertEqual(cl.number, 345678)
    self.assertEqual(cl.patchset, 3)
    self.assertEqual(cl.get_url(), 'https://test-review.example.com/345678')

  def _add_unique_comment_per_run_dry_run(self, cq_votes, to, owner_account_id):
    cl = _get_cl(
        cq_votes=cq_votes,
        owner_account_id=owner_account_id)
    self.assertTrue(cl.dry_run)
    gerrit = mock.Mock(gerrit_util.Gerrit, autospec=True)
    gerrit.get_change_details_ignore_cache.return_value = (
        cl.change_info, None)

    cl.add_unique_comment_per_run(gerrit, 'unique', send_email=True)
    gerrit.add_comment.assert_called_once_with(
        cl.change_info, 'unique', tag='autogenerated:cq:dry-run',
        to=to, notify=gerrit_util.NotifyOptions.NONE)

  def test_add_unique_comment_per_run_dry_run(self):
   self._add_unique_comment_per_run_dry_run(
       cq_votes=[
         (1, '2014-02-11 12:11:15.311200000', 222),
         (0, None, 333),  # 0 votes don't get need to be notified.
       ],
       owner_account_id=99,
       to=[99, 222])

  def test_add_unique_comment_per_run_dry_run_triggered_by_owner(self):
   self._add_unique_comment_per_run_dry_run(
       cq_votes=[
         (1, '2014-02-11 12:11:14.311200000', 222),
       ],
       owner_account_id=222,
       to=[222])

  def test_add_unique_comment_per_run_dry_run_two_triggerers(self):
   self._add_unique_comment_per_run_dry_run(
       cq_votes=[
         (1, '2014-02-11 12:11:15.311200000', 333),
         (1, '2014-02-11 12:11:20.311200000', 99),
       ],
       owner_account_id=99,
       to=[99, 333])

  def test_add_unique_comment_per_run_dry_run_two_reviewers(self):
   self._add_unique_comment_per_run_dry_run(
       cq_votes=[
         (1, '2014-02-11 12:11:14.311200000', 222),
         (1, '2014-02-11 12:11:15.311200000', 333),
       ],
       owner_account_id=99,
       to=[99, 222, 333])

  def test_add_unique_comment_per_run(self):
    cl = _get_cl(cq_votes=[2])
    gerrit = mock.Mock(gerrit_util.Gerrit, autospec=True)
    gerrit.get_change_details_ignore_cache.return_value = (
        cl.change_info, None)

    cl.add_unique_comment_per_run(gerrit, 'unique', send_email=True)
    gerrit.add_comment.assert_called_once_with(
        cl.change_info, 'unique', tag='autogenerated:cq:full-run',
        to=None, notify=gerrit_util.NotifyOptions.OWNER_REVIEWERS)

  def test_add_unique_comment_per_run_second_run(self):
    raw_change_info = _get_raw_change_info(cq_votes=[2])
    raw_change_info['labels']['Commit-Queue']['all'][-1]['date'] = (
      gerrit_util.format_time(ts_after_cur_rev(seconds=1)))
    raw_change_info['messages'].append({
      # Gerrit appends current patchset number automatically.
      'message': 'Patch Set 1:\n\nunique',
      # Set 'unique' message date BEFORE trigger date, meaning previous run.
      'date': gerrit_util.format_time(ts_after_cur_rev(seconds=-10))
    })

    change_info = gerrit_util.ChangeInfo.from_raw(
        mocks.HOSTNAME, raw_change_info)
    cl = gpm.GerritCL.from_cqed(gerrit_util.CQedChange.fake(
        change_info, mocks.CONFIG_GROUP, dependencies=()))
    gerrit = mock.Mock(gerrit_util.Gerrit, autospec=True)
    gerrit.get_change_details_ignore_cache.return_value = (
        change_info, None)

    cl.add_unique_comment_per_run(gerrit, 'unique', send_email=True)
    gerrit.add_comment.assert_called_once_with(
        change_info, 'unique', tag='autogenerated:cq:full-run',
        to=None, notify=gerrit_util.NotifyOptions.OWNER_REVIEWERS)

  def test_add_unique_comment_per_run_same_run(self):
    raw_change_info = _get_raw_change_info(cq_votes=[2])
    raw_change_info['labels']['Commit-Queue']['all'][-1]['date'] = (
        gerrit_util.format_time(ts_after_cur_rev(seconds=1)))
    raw_change_info['messages'].append({
      # Gerrit appends current patchset number automatically.
      'message': 'Patch Set 1:\n\nunique',
      # Set 'unique' message date AFTER trigger date, meaning this run.
      'date': gerrit_util.format_time(ts_after_cur_rev(seconds=10))
    })

    change_info = gerrit_util.ChangeInfo.from_raw(
        mocks.HOSTNAME, raw_change_info)
    cl = gpm.GerritCL.from_cqed(gerrit_util.CQedChange.fake(
        change_info, mocks.CONFIG_GROUP, dependencies=()))
    gerrit = mock.Mock(gerrit_util.Gerrit, autospec=True)
    gerrit.get_change_details_ignore_cache.return_value = (change_info, None)

    cl.add_unique_comment_per_run(gerrit, 'unique', send_email=True)
    self.assertFalse(gerrit.add_comment.called)


class GerritAttemptTest(unittest.TestCase):
  def test_basic(self):
    attempt = _get_singular_attempt(
        cq_votes=[1], number=345678,
        current_revision='THIRD',
        desc='H\n\nCOMMIT=False',
        hostname='test-review.example.com',
        dependencies=(),
        config_group=mocks.CONFIG_GROUP)
    self.assertEqual(attempt.get_try_job_changes(), [
      {
        'repo_url': 'https://test.example.com/cq_test',
        'author': {'email': 'owner@example.com'},
      }
    ])
    self.assertEqual(
        repr(attempt), 'GerritAttempt(test-review.example.com/345678)')
    self.assertEqual(repr(attempt), str(attempt))
    self.assertEqual(attempt.description, 'H\n\nCOMMIT=False')


class GerritPendingManagerStartingTest(CommonTestCase):
  """Tests starting attempt for a single candidate."""

  def setUp(self):
    super(GerritPendingManagerStartingTest, self).setUp()
    self.latest_ci = None  # will be set in _prepare.
    self.latency_add_mock = mock.patch.object(
        gpm.GerritPendingManager.cq_pickup_latency_distribution_metric, 'add',
        autospec=True).start()

  def tearDown(self):
    super(GerritPendingManagerStartingTest, self).tearDown()
    mock.patch.stopall()

  def _prepare(self,
               mode=gerrit_util.CQVote.DRY_RUN,
               pickup_latency_secs=10,
               add_comment_error=None,
               get_change_details_purge_cache_error=None,
               already_started=False,
               latest_patchset_after_lgtm=False,
               pm=None):
    voted_at = gerrit_util.parse_time('2014-05-01 12:10:44.383000000')

    raw = _get_raw_change_info(
        [(mode.value, gerrit_util.format_time(voted_at))], 300001,
        current_revision='deadbeef')
    raw['revisions']['deadbeef']['created'] = gerrit_util.format_time(
        voted_at - datetime.timedelta(hours=2))  # patchset is 2 hours ago
    raw['labels']['Code-Review']['all'][0]['date'] = gerrit_util.format_time(
        voted_at - datetime.timedelta(hours=4)   # lgtm is 4 hours ago
        if latest_patchset_after_lgtm else
        voted_at - datetime.timedelta(hours=1))  # lgtm is 1 hours ago

    voted_ci = gerrit_util.ChangeInfo.from_raw(mocks.HOSTNAME, raw)
    if pm is None:
      pm = self.new_pm()
    cqed = _cqed_of_pm(voted_ci, pm)
    if already_started:
      cqed = _add_message_with_bot_data(
          cqed,
          action='start',
          timestamp=voted_at + datetime.timedelta(seconds=pickup_latency_secs))

    self._gerrit.get_candidates.side_effect = [
      ([cqed], None),
    ]
    self.latest_ci = cqed.change_info

    def add_comment(_, message, **__):
      logging.debug('add_comment(%r)', message)
      if not add_comment_error:
        self.latest_ci = _add_message(
            self.latest_ci,
            message,
            voted_at + datetime.timedelta(seconds=pickup_latency_secs))
      return None, add_comment_error
    self._gerrit.add_comment.side_effect = add_comment

    self._gerrit.get_change_details_cached.return_value = (
        cqed.change_info, None)

    def get_change_details_purge_cache(_):
      if get_change_details_purge_cache_error:
        return None, get_change_details_purge_cache_error
      return self.latest_ci, None
    self._gerrit.get_change_details_purge_cache.side_effect = (
        get_change_details_purge_cache)
    return pm

  def test_look_for_candidates(self):
    pm = self._prepare(pickup_latency_secs=22)
    pm.look_for_new_attempts()
    self.assertEqual(1, len(pm._active_attempts))
    self.latency_add_mock.assert_called_with(22.0)
    self.assertIn('trying the patch', self.latest_ci.messages[-1].message)
    self.assertEqual(self._gerrit.add_comment.call_count, 1)
    self.assertEqual(self._gerrit.get_change_details_cached.call_count, 1)
    self.assertEqual(self._gerrit.get_change_details_purge_cache.call_count, 1)

  def test_look_for_candidates_cros_migration(self):
    config_group = cq_pb2.ConfigGroup(
        gerrit=[cq_pb2.ConfigGroup.Gerrit(
            url='https://' + mocks.HOSTNAME,
            projects=[
              cq_pb2.ConfigGroup.Gerrit.Project(name=mocks.PROJECT_NAME,
                cros_migration=cq_pb2.ConfigGroup.Gerrit.Project.CrOSMigration(
                    luci_percentage=0.0,
                )
              ),
            ],
        )],
    )
    pm = self.new_pm(config=project_utils.ProjectConfig(
        cq_pb2.Config(config_groups=[config_group]),
        project='luci-project',
        revision='deadbeef'))
    self._prepare(pm=pm)
    pm.look_for_new_attempts()
    self.assertEqual(1, len(pm._active_attempts))
    self.assertIn('analyzing the patch', self.latest_ci.messages[-1].message)

  def test_look_for_candidates_cant_add_comment(self):
    pm = self._prepare(add_comment_error='error')
    pm.look_for_new_attempts()
    self.assertEqual(0, len(pm._active_attempts))
    self.assertEqual(0, self.latency_add_mock.call_count)
    self.assertEqual(self._gerrit.get_change_details_purge_cache.call_count, 1)
    self.assertEqual(self._gerrit.get_change_details_cached.call_count, 1)

  def test_look_for_candidates_cant_read_after_write(self):
    pm = self._prepare(get_change_details_purge_cache_error='read-after-write')
    pm.look_for_new_attempts()
    self.assertEqual(0, len(pm._active_attempts))
    self.assertEqual(0, self.latency_add_mock.call_count)

  def test_look_for_candidates_do_not_post_twice(self):
    pm = self._prepare(pickup_latency_secs=55, already_started=True)
    pm.look_for_new_attempts()
    self.assertEqual(1, len(pm._active_attempts))
    self.latency_add_mock.assert_called_with(55.0)
    self.assertEqual(self._gerrit.add_comment.call_count, 0)

  def test_starting_message_full_run(self):
    pm = self._prepare(mode=gerrit_util.CQVote.FULL_RUN)
    pm.look_for_new_attempts()
    self._gerrit.add_comment.assert_called_once_with(
        mock.ANY, mock.ANY,  # change_info, message.
        notify=gerrit_util.NotifyOptions.NONE,
        tag='autogenerated:cq:full-run', to=None)
    (_, message), _ = self._gerrit.add_comment.call_args
    self.assertIn('CQ is trying the patch.\n\nFollow status at: http', message)

  def test_starting_message_full_run_patch_after_lgtm(self):
    pm = self._prepare(mode=gerrit_util.CQVote.FULL_RUN,
                       latest_patchset_after_lgtm=True)
    pm.look_for_new_attempts()
    self._gerrit.add_comment.assert_called_once_with(
        mock.ANY, mock.ANY,  # change_info, message.
        notify=gerrit_util.NotifyOptions.OWNER_REVIEWERS,
        tag='autogenerated:cq:full-run', to=None)
    (_, message), _ = self._gerrit.add_comment.call_args
    self.assertIn(
        'CQ is trying the patch.\n\n'
        'Note: The patchset sent to CQ was uploaded after this CL was approved',
        message)

  def test_starting_message_dry_run(self):
    pm = self._prepare(mode=gerrit_util.CQVote.DRY_RUN)
    pm.look_for_new_attempts()
    self._gerrit.add_comment.assert_called_once_with(
        mock.ANY, mock.ANY,  # change_info, message.
        notify=gerrit_util.NotifyOptions.NONE,
        tag='autogenerated:cq:dry-run', to=None)
    (_, message), _ = self._gerrit.add_comment.call_args
    self.assertIn(
        'Dry run: CQ is trying the patch.\n\nFollow status at: http', message)

  def test_start_verification_multi_cls(self):
    cqed11 = gerrit_fakes.cqed(11, triggered_at=mocks.gen_dt_after(11*10))
    cqed22 = gerrit_fakes.cqed(22, triggered_at=mocks.gen_dt_after(22*10))
    candidate = gpm.GerritCandidate([cqed11, cqed22])

    def with_start_message(ci):
      return _add_message_with_bot_data(
          ci,
          action='start',
          timestamp=mocks.gen_dt_after(ci.number * 10), # 110 or 220s.
          attempt=gpm.GerritAttempt(candidate))

    self._gerrit.get_change_details_cached.side_effect = lambda ci, **_: (
        # 11 is up-to-date, while 22 has acquired starting message.
        (ci if ci.number == 11 else with_start_message(ci)), None)
    self._gerrit.add_comment.return_value = (None, None)  # succeed.
    self._gerrit.get_change_details_purge_cache.side_effect = lambda ci: (
        with_start_message(ci), None)

    attempt, latencies, errs = self.new_pm()._start_verification(candidate)
    self.assertEqual(self._gerrit.get_change_details_cached.call_count, 2)
    self.assertEqual(self._gerrit.add_comment.call_count, 1)
    self.assertEqual(self._gerrit.get_change_details_purge_cache.call_count, 1)
    self.assertEqual(len(attempt.cls), 2)
    self.assertEqual(len(latencies), 2)
    self.assertEqual(errs, [])

  def test_start_verification_multi_cls_errors(self):
    cqed11 = gerrit_fakes.cqed(11, triggered_at=mocks.gen_dt_after(11*10))
    cqed22 = gerrit_fakes.cqed(22, triggered_at=mocks.gen_dt_after(22*10))
    candidate = gpm.GerritCandidate([cqed11, cqed22])

    def with_start_message(ci):
      return _add_message_with_bot_data(
          ci,
          action='start',
          timestamp=mocks.gen_dt_after(ci.number * 10), # 110 or 220s.
          attempt=gpm.GerritAttempt(candidate))

    self._gerrit.get_change_details_cached.side_effect = lambda ci, **_: (
        # 11 is up-to-date, while 22 has acquired starting message.
        (ci if ci.number == 11 else with_start_message(ci)), None)
    self._gerrit.add_comment.return_value = (None, 'oops')  # fail.
    self._gerrit.get_change_details_purge_cache.side_effect = lambda ci: (
        ci, None)  # add_comment failed on Gerrit side, too.

    _, _, errs = self.new_pm()._start_verification(candidate)
    self.assertEqual(self._gerrit.add_comment.call_count, 1)
    self.assertEqual(self._gerrit.get_change_details_purge_cache.call_count, 1)
    self.assertEqual(len(errs), 1)


class GerritPendingManagerTest(CommonTestCase):
  def test_look_for_candidates_none(self):
    pm = self.new_pm()
    self.assertEqual(0, len(pm._active_attempts))
    self._gerrit.get_candidates.return_value = ([], None)
    pm.look_for_new_attempts()
    self.assertEqual(0, len(pm._active_attempts))

  def test_look_for_candidates_sanitize(self):
    pm = self.new_pm()
    self._gerrit.get_candidates.return_value = ([
      # Simulate stale gerrit index which hasn't yet noticed that CQ vote has
      # been removed.
      _cqed_of_pm(_get_change_info([0]), pm),
      _cqed_of_pm(_get_change_info([1], project='wrong project'), pm),
    ], None)
    pm.look_for_new_attempts()
    self.assertEqual(0, len(pm._active_attempts))

  def test_on_cancel(self):
    # Pretend add_labels and add_comment always succeed.
    self._gerrit.add_comment.return_value = (None, None)
    self._gerrit.add_labels.return_value = (None, None)

    # Get 2 users voting on CQ label.
    acc10, acc11, acc12 = 10, 11, 12
    attempt = _get_singular_attempt(cq_votes=[
      (0, '2014-04-04 12:10:44.383000000', acc10),
      (1, '2014-04-04 12:10:45.383000000', acc11),
      (2, '2014-04-04 12:10:46.383000000', acc12),
    ])
    # Pretend change hasn't changed on Gerrit side.
    self._gerrit.get_change_details_ignore_cache.return_value = (
        attempt.cls[0].change_info, None)

    pm = self.new_pm()
    pm._on_cancel(attempt, 'tryjob failed')

    self.assertEqual(list(self._gerrit.mock_calls), [
      # The order is important: first lowest-value vote from user must be
      # removed.
      mock.call.add_labels(attempt.cls[0].change_info,
                           labels={'Commit-Queue': 0},
                           notify=gerrit_util.NotifyOptions.NONE,
                           on_behalf_of=acc11),
      # Then, the vote which actually triggered CQ must be removed.
      mock.call.add_labels(attempt.cls[0].change_info,
                           labels={'Commit-Queue': 0},
                           notify=gerrit_util.NotifyOptions.NONE,
                           on_behalf_of=acc12),
      # Finally, comment-based cancellation can proceed.
      mock.call.get_change_details_ignore_cache(attempt.cls[0].change_info),
      mock.call.add_comment(
          attempt.cls[0].change_info,
          'tryjob failed',
          tag='autogenerated:cq:full-run',
          to=None,
          notify=gerrit_util.NotifyOptions.OWNER_REVIEWERS),
    ])

  def test_on_cancel_many_cls(self):
    # Pretend add_labels and add_comment always succeed.
    self._gerrit.add_comment.return_value = (None, None)
    self._gerrit.add_labels.return_value = (None, None)

    cqed11 = gerrit_fakes.cqed(11)
    cqed22 = gerrit_fakes.cqed(22)

    def details_mock(ci):
      # Pretend CL has changed on Gerrit side.
      if ci.number == 11:
        return cqed11.change_info, None
      return cqed22.change_info, None
    self._gerrit.get_change_details_ignore_cache.side_effect = details_mock

    attempt = gerrit_fakes.attempt([cqed11, cqed22])
    pm = self.new_pm()
    pm._on_cancel(attempt, 'tryjob failed')

    self.assertEqual(self._gerrit.mock_calls, [
      mock.call.add_labels(cqed11.change_info, labels={'Commit-Queue': 0},
                           notify=mock.ANY, on_behalf_of=mock.ANY),
      mock.call.get_change_details_ignore_cache(cqed11.change_info),
      mock.call.add_comment(cqed11.change_info, 'tryjob failed',
                            tag=mock.ANY, to=mock.ANY, notify=mock.ANY),

      mock.call.add_labels(cqed22.change_info, labels={'Commit-Queue': 0},
                           notify=mock.ANY, on_behalf_of=mock.ANY),
      mock.call.get_change_details_ignore_cache(cqed22.change_info),
      mock.call.add_comment(cqed22.change_info, 'tryjob failed',
                            tag=mock.ANY, to=mock.ANY, notify=mock.ANY),
    ])

  def test_cancel_failure_removing_votes(self):
    # Pretend add_labels fails.
    self._gerrit.add_comment.return_value = (None, None)
    self._gerrit.add_labels.return_value = (None, 'error')

    account_id = 101
    attempt = _get_singular_attempt(cq_votes=[
      (1, '2014-04-04 12:10:46.383000000', account_id),
    ])
    # Pretend change hasn't changed on Gerrit side.
    self._gerrit.get_change_details_ignore_cache.return_value = (
        attempt.cls[0].change_info, None)

    pm = self.new_pm()
    pm._on_cancel(attempt, 'Dry run succeeded')

    self._gerrit.add_labels.assert_called_with(
        attempt.cls[0].change_info,
        labels={'Commit-Queue': 0}, notify=gerrit_util.NotifyOptions.NONE,
        on_behalf_of=account_id)
    # The comment should have a message to the user.
    (change_info, msg), _ = self._gerrit.add_comment.call_args
    self.assertEqual(attempt.cls[0].change_info, change_info)
    self.assertIn(
        ('Dry run succeeded\n\n'
         'The CQ failed to unset the Commit-Queue label on your behalf. '
         'Please unvote and revote on the Commit-Queue label to retry.'),
        msg)

  def test_cancel_failure_ignored(self):
    attempt = _get_singular_attempt(cq_votes=[2])
    # Pretend Gerrit mutations fail, but read ops still work.
    self._gerrit.add_comment.return_value = (None, 'error')
    self._gerrit.add_labels.return_value = (None, 'error')
    self._gerrit.get_change_details_ignore_cache.return_value = (
        attempt.cls[0].change_info, None)

    pm = self.new_pm()
    pm._on_cancel(attempt, 'Dry run succeeded')

  def test_is_attempt_stale(self):
    attempt = _get_singular_attempt(cq_votes=[2])
    self._gerrit.get_change_details_cached.return_value = (
        _add_revision(attempt.cls[0].change_info, 'deadbeef',
                      kind=gerrit_util.RevisionKind.REWORK), None)
    with mock.patch.object(zulu, 'now', return_value=attempt.attempt_start + (
        datetime.timedelta(hours=1))):
      self.assertTrue(self.new_pm()._is_attempt_stale(attempt))

  def test_is_attempt_stale_no_new_patchsets(self):
    attempt = _get_singular_attempt(cq_votes=[2])
    self._gerrit.get_change_details_cached.return_value = (
        attempt.cls[0].change_info, None)
    with mock.patch.object(zulu, 'now', return_value=attempt.attempt_start + (
        datetime.timedelta(hours=1))):
      self.assertFalse(self.new_pm()._is_attempt_stale(attempt))

  def test_is_attempt_stale_new_ps_is_equivalent(self):
    attempt = _get_singular_attempt(cq_votes=[2])
    # Add a new REWORK revision to the ChangeInfo, which will not be equivalent
    # to the current patchset.
    self._gerrit.get_change_details_cached.return_value = (
        _add_revision(attempt.cls[0].change_info, 'deadbeef',
                      kind=gerrit_util.RevisionKind.TRIVIAL_REBASE), None)
    with mock.patch.object(zulu, 'now', return_value=attempt.attempt_start + (
        datetime.timedelta(hours=1))):
      self.assertFalse(self.new_pm()._is_attempt_stale(attempt))

  def _check_commit_patch_success(self):
    self.attempt = _get_singular_attempt(cq_votes=[2])
    self.new_pm()._commit_patch(self.attempt)
    self._gerrit.submit_revision.assert_called_once_with(
        self.attempt.cls[0].change_info)

  def test_commit_patch_success(self):
    self._gerrit.submit_revision.return_value = (None, None)
    self._check_commit_patch_success()

  def test_commit_patch_success_despite_slow_gerrit(self):
    self._gerrit.submit_revision.return_value = (None, _gerrit_error(500))
    self._gerrit.get_change_details_purge_cache.return_value = (
        _get_change_info(status='MERGED'), None)
    self._check_commit_patch_success()
    self._gerrit.get_change_details_purge_cache.assert_called_once_with(
        self.attempt.cls[0].change_info)

  @mock.patch('infra_internal.services.cq.alerts.SendAlert', autospec=True)
  def _common_commit_patch_postponed(self, mock_send_alert):
    self.attempt = _get_singular_attempt(cq_votes=[2])
    self.new_pm()._commit_patch(self.attempt)
    self.assertEqual(
        self.attempt.get_committed_state(), base.AttemptCommitState.QUEUED)
    self.assertIsNone(self.attempt.get_error_message())
    # no alerts should be sent directly.
    self.assertFalse(mock_send_alert.called)

  def test_commit_patch_postponed_on_network_flake(self):
    self._gerrit.submit_revision.return_value = (
        None, errors.Error(
            error_object=requests.exceptions.RequestException('meh')))
    self._gerrit.get_change_details_purge_cache.return_value = (
        _get_change_info(status='NEW'), None)
    # pylint: disable=no-value-for-parameter
    self._common_commit_patch_postponed()

  def test_commit_patch_postponed_on_double_network_flake(self):
    self._gerrit.submit_revision.return_value = (
        None, errors.Error(
            error_object=requests.exceptions.RequestException('meh')))
    self._gerrit.get_change_details_purge_cache.return_value = (
        None, errors.Error(
            error_object=requests.exceptions.RequestException('meh')))
    # pylint: disable=no-value-for-parameter
    self._common_commit_patch_postponed()

  def test_commit_patch_postponed_on_gerrit_flake(self):
    self._gerrit.submit_revision.return_value = (None, _gerrit_error(500))
    self._gerrit.get_change_details_purge_cache.return_value = (
        _get_change_info(status='NEW'), None)
    # pylint: disable=no-value-for-parameter
    self._common_commit_patch_postponed()

  def test_commit_patch_postponed_on_double_gerrit_flake(self):
    self._gerrit.submit_revision.return_value = (None, _gerrit_error(500))
    self._gerrit.get_change_details_purge_cache.return_value = (
        None, _gerrit_error(500))
    # pylint: disable=no-value-for-parameter
    self._common_commit_patch_postponed()

  def _common_commit_patch_failure(self):
    self.attempt = gerrit_fakes.singular_attempt()
    self.new_pm()._commit_patch(self.attempt)
    self._gerrit.submit_revision.assert_called_once_with(
        self.attempt.cls[0].change_info)
    self._gerrit.get_change_details_purge_cache.assert_called_once_with(
        self.attempt.cls[0].change_info)
    self.assertEqual(
        self.attempt.get_committed_state(), base.AttemptCommitState.FAILED)
    self.assertEqual(self.attempt.failed_reason, {
      'fail_type': 'failed-commit',
      'failed_try_jobs': None,
    })
    self.assertIsNotNone(self.attempt.get_error_message())

  def test_commit_patch_failure(self):
    self._gerrit.submit_revision.return_value = (
        None, _gerrit_error(409, 'stale'))
    self._gerrit.get_change_details_purge_cache.return_value = (
        _get_change_info(status='NEW'), None)
    self._common_commit_patch_failure()
    self.assertIn(
        'Gerrit rejected submission with error: stale',
        self.attempt.get_error_message())

  @mock.patch('infra_internal.services.cq.alerts.SendAlert', autospec=True)
  def test_commit_patch_failure_with_network_flake(self, mock_send_alert):
    self._gerrit.submit_revision.return_value = (
        None, _gerrit_error(409, 'stale'))
    self._gerrit.get_change_details_purge_cache.return_value = (
        None, _gerrit_error(500))
    self._common_commit_patch_failure()
    self.assertFalse(mock_send_alert.called)
    self.assertIn(
        'Gerrit rejected submission with error: stale',
        self.attempt.get_error_message())

  @mock.patch('infra_internal.services.cq.alerts.SendAlert', autospec=True)
  def test_commit_patch_failure_missing_permission(self, mock_send_alert):
    self._gerrit.submit_revision.return_value = (None, _gerrit_error(403))
    self._gerrit.get_change_details_purge_cache.return_value = (
        _get_change_info(status='NEW'), None)
    self._common_commit_patch_failure()
    self.assertEqual(1, mock_send_alert.call_count)
    self.assertIn(
        'CQ couldn\'t submit your CL', self.attempt.get_error_message())

  @mock.patch('infra_internal.services.cq.alerts.SendAlert', autospec=True)
  def test_commit_patch_failure_unexpected_response(self, mock_send_alert):
    self._gerrit.submit_revision.return_value = (None, _gerrit_error(429))
    self._gerrit.get_change_details_purge_cache.return_value = (
        _get_change_info(status='NEW'), None)
    self._common_commit_patch_failure()
    self.assertEqual(1, mock_send_alert.call_count)
    self.assertIn(
        'CQ experienced an internal error', self.attempt.get_error_message())

  @mock.patch('infra_internal.services.cq.alerts.SendAlert', autospec=True)
  def test_commit_patch_failure_unexpected_exception(self, mock_send_alert):
    self._gerrit.submit_revision.return_value = (
        None, errors.Error(error_object=Exception('rare')))
    self._gerrit.get_change_details_purge_cache.return_value = (
        _get_change_info(status='NEW'), None)
    self._common_commit_patch_failure()
    self.assertEqual(1, mock_send_alert.call_count)
    self.assertIn(
        'CQ experienced an internal error', self.attempt.get_error_message())

  def test_commit_multi_success(self):
    attempt = gerrit_fakes.attempt([
      gerrit_fakes.cqed(2, dependencies=(
          gerrit_fakes.dep(1, hard_requirement=True),
      )),
      gerrit_fakes.cqed(1),
      gerrit_fakes.cqed(3, dependencies=(
          gerrit_fakes.dep(2, hard_requirement=True),
          gerrit_fakes.dep(1),
      )),
    ])
    self._gerrit.submit_revision.return_value = (None, None)
    self.new_pm()._commit_patch(attempt)
    self.assertEqual(
        attempt.get_committed_state(), base.AttemptCommitState.COMMITTED)

    cl = lambda n: [cl for cl in attempt.cls if cl.number == n][0]
    self._gerrit.submit_revision.assert_has_calls([
      # Order matters.
      mock.call(cl(1).change_info),
      mock.call(cl(2).change_info),
      mock.call(cl(3).change_info),
    ])

  def test_commit_multi_persistent_failure(self):
    attempt = gerrit_fakes.attempt([gerrit_fakes.cqed(1), gerrit_fakes.cqed(2)])
    self._gerrit.submit_revision.return_value = (None, _gerrit_error(500))
    self._gerrit.get_change_details_purge_cache.return_value = (
        None, _gerrit_error(500))
    self.new_pm()._commit_patch(attempt)
    self.assertEqual(
        attempt.get_committed_state(), base.AttemptCommitState.FAILED)

  def test_commit_multi_partial_failure(self):
    attempt = gerrit_fakes.attempt([gerrit_fakes.cqed(1), gerrit_fakes.cqed(2)])
    self._gerrit.submit_revision.side_effect = [
        (None, None),  # first CL succeeds.
    ] + gpm._CL_SUBMIT_TRIES * [
        # second CL fails during each retry.
        (None, _gerrit_error(500)),
    ]
    self._gerrit.get_change_details_purge_cache.return_value = (
        None, _gerrit_error(500))
    self.new_pm()._commit_patch(attempt)
    self.assertEqual(
        attempt.get_committed_state(), base.AttemptCommitState.FAILED)

  def test_commit_multi_success_on_retries(self):
    attempt = gerrit_fakes.attempt([gerrit_fakes.cqed(1), gerrit_fakes.cqed(2)])
    per_cl = (gpm._CL_SUBMIT_TRIES - 1) * [
        # first few submit calls fail.
        (None, _gerrit_error(500)),
    ] + [(None, None)]  # but last one succeeds.
    self._gerrit.submit_revision.side_effect = 2 * per_cl
    self._gerrit.get_change_details_purge_cache.return_value = (
        None, _gerrit_error(500))
    self.new_pm()._commit_patch(attempt)
    self.assertEqual(
        attempt.get_committed_state(), base.AttemptCommitState.COMMITTED)

  def test_commit_multi_handles_patch_failure(self):
    cqed1 = gerrit_fakes.cqed(1)
    cqed2 = gerrit_fakes.cqed(2)
    attempt = gerrit_fakes.attempt([cqed1, cqed2])
    self._gerrit.submit_revision.side_effect = [
        (None, None),  # Submitted.
        (None, _gerrit_error(409)),
    ]
    self._gerrit.get_change_details_purge_cache.return_value = (
        cqed2.change_info, None)  # Still not submitted.
    self.new_pm()._commit_patch(attempt)
    self.assertEqual(
        attempt.get_committed_state(), base.AttemptCommitState.FAILED)


class CandidateTriageTest(unittest.TestCase):
  def setUp(self):
    self.cfg_allow_grouping = cq_pb2.ConfigGroup(
        gerrit=[cq_pb2.ConfigGroup.Gerrit(
            url='https://' + mocks.HOSTNAME,
            projects=[cq_pb2.ConfigGroup.Gerrit.Project(
                name=mocks.PROJECT_NAME,
            )],
        )],
        combine_cls=cq_pb2.CombineCLs(
            stabilization_delay=duration_pb2.Duration(seconds=2),
        ),
    )

  def test_basic(self):
    self.assertEqual(
        gpm._triage_candidate_cls([]), gpm._CandidateCLsTriageResult())

    not_cqed = gerrit_util.CQedChange.fake(
        _get_change_info(), mocks.CONFIG_GROUP, dependencies=[])
    dry_run = gerrit_util.CQedChange.fake(
        _get_change_info(cq_votes=[1]), mocks.CONFIG_GROUP, dependencies=[])
    self.assertEqual(
        gpm._triage_candidate_cls([not_cqed, dry_run]),
        gpm._CandidateCLsTriageResult(ignored=(not_cqed,), grouped=([dry_run],))
    )

  def test_ignore_regardless_of_grouping(self):
    c = gerrit_util.CQedChange.fake(
        _get_change_info(), self.cfg_allow_grouping, dependencies=[])
    self.assertEqual(
        gpm._triage_candidate_cls([c]),
        gpm._CandidateCLsTriageResult(ignored=(c,)))

  def gen_with_deps(self, number, deps_numbers, vote_time=None):
    cq_votes = [1] if vote_time is None else [(1, vote_time)]
    return gerrit_util.CQedChange.fake(
        _get_change_info(cq_votes=cq_votes, number=number),
        self.cfg_allow_grouping,
        dependencies=[
          gerrit_util.Dependency(
              mocks.HOSTNAME, dep, outofscope=False,
              details=_get_change_info(number=dep))
          for dep in deps_numbers
        ])

  def test_group_stabilization(self):
    self.cfg_allow_grouping.combine_cls.stabilization_delay.seconds = 4 * 60
    c1 = self.gen_with_deps(1, [], vote_time=ts_after_cur_rev(minutes=1))
    c3 = self.gen_with_deps(3, [1], vote_time=ts_after_cur_rev(minutes=3))
    c5 = self.gen_with_deps(5, [], vote_time=ts_after_cur_rev(minutes=5))
    c7 = self.gen_with_deps(7, [5], vote_time=ts_after_cur_rev(minutes=7))

    with mock.patch.object(zulu, 'now', lambda: ts_after_cur_rev(minutes=2)):
      self.assertEqual(
          gpm._triage_candidate_cls([c1]),
          gpm._CandidateCLsTriageResult(unstable=((c1,), )))

    with mock.patch.object(zulu, 'now', lambda: ts_after_cur_rev(minutes=4)):
      self.assertEqual(
          gpm._triage_candidate_cls([c1, c3]),
          gpm._CandidateCLsTriageResult(unstable=((c1, c3), )))

    with mock.patch.object(zulu, 'now', lambda: ts_after_cur_rev(minutes=6)):
      self.assertEqual(
          gpm._triage_candidate_cls([c1, c3, c5]),
          gpm._CandidateCLsTriageResult(unstable=((c1, c3), (c5,))))

    with mock.patch.object(zulu, 'now', lambda: ts_after_cur_rev(minutes=8)):
      self.assertEqual(
          gpm._triage_candidate_cls([c1, c3, c5, c7]),
          gpm._CandidateCLsTriageResult(
            grouped=((c1, c3),), unstable=((c5, c7),)))

    with mock.patch.object(zulu, 'now', lambda: ts_after_cur_rev(minutes=12)):
      self.assertEqual(
          gpm._triage_candidate_cls([c1, c3, c5, c7]),
          gpm._CandidateCLsTriageResult(grouped=((c1, c3), (c5, c7))))

  def test_partition_related_simple(self):
    c20 = self.gen_with_deps(20, [])
    c41 = self.gen_with_deps(41, [42])
    c42 = self.gen_with_deps(42, [41])
    res = gpm._partition_related([c20, c41, c42])
    self.assertEqual(_sorted_numbers_of_2d(res), [[20], [41, 42]])

  def test_partition_related_chain(self):
    c10 = self.gen_with_deps(10, [])
    c20 = self.gen_with_deps(20, [10])
    c40 = self.gen_with_deps(40, [20])
    res = gpm._partition_related([c10, c20, c40])
    self.assertEqual(_sorted_numbers_of_2d(res), [[10, 20, 40]])

  def test_partition_related_deps_overlap(self):
    c14 = self.gen_with_deps(14, [10, 12])
    c16 = self.gen_with_deps(16, [11, 12, 15])
    res = gpm._partition_related([c14, c16])
    self.assertEqual(_sorted_numbers_of_2d(res), [[14, 16]])

  def test_partition_related_cycle(self):
    c51 = self.gen_with_deps(51, [53])
    c52 = self.gen_with_deps(52, [51])
    c53 = self.gen_with_deps(53, [52])
    res = gpm._partition_related([c51, c52, c53])
    self.assertEqual(_sorted_numbers_of_2d(res), [[51, 52, 53]])

  def test_partition_outofscope_deps_ignored(self):
    c51 = self.gen_with_deps(51, [52])
    c52 = self.gen_with_deps(52, [99])
    c62 = self.gen_with_deps(62, [99])
    dep99 = attr.evolve(c52.dependencies[0], outofscope=True, details=None)
    c52._dependencies = (dep99,)
    c62._dependencies = (dep99,)
    res = gpm._partition_related([c51, c52, c62])
    self.assertEqual(_sorted_numbers_of_2d(res), [[51, 52], [62]])

  def test_cros_migration(self):
    def gen(number, deps, lcq=False):
      cqed = gerrit_fakes.cqed(
          number, config_group=self.cfg_allow_grouping,
          dependencies=tuple(
              gerrit_fakes.dep(n, outofscope=False) for n in deps))
      if lcq:
        cqed = cros_migration_test.add_legacy_vote(cqed)
      return cqed

    res = gpm._triage_candidate_cls([
      gen(12, [11]),
      gen(11, []),

      gen(29, [], lcq=True),  # already delegated to CrOS.

      # Missing LCQ+1 on 14, so still considered,
      # even though 24 has LCQ+1.
      gen(14, []),
      gen(24, [14], lcq=True),

      # Both have LCQ+1, so considered delegated.
      gen(16, [], lcq=True),
      gen(26, [16], lcq=True),
    ])
    self.assertEqual(_sorted_numbers_of_2d(res.grouped), [[11, 12], [14, 24]])
    self.assertEqual(_sorted_numbers_of_2d(res.cros_cq), [[16, 26], [29]])


def _sorted_numbers_of(values):
  return sorted(v.number for v in values)


def _sorted_numbers_of_2d(values2d):
  return sorted(_sorted_numbers_of(v) for v in values2d)


def _gerrit_error(status_code, text='oops'):
  response = gerrit_util._Response(status_code, text=text, json=None)
  return errors.Error(error_object=gerrit_util.Error(response))
