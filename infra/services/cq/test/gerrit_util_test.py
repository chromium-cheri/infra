# coding: utf-8
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import copy
import datetime
import json
import logging
import threading
import time
import unittest
import urllib2

import attr
import mock
import pytz
import requests

from infra_libs import infra_types
from infra_libs import instrumented_requests

from infra_internal.services.cq import gerrit_util
from infra_internal.services.cq import zulu
from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.test import gerrit_fakes
from infra_internal.services.cq.test import mocks
from infra_internal.services.cq.test import test_utils


# Keep in sync with gerrit_fakes.ChangeInfo.
TEST_RAW_CHANGE_INFO = {
    '_number': 316340,
    'id': 'project~master~Ideadbeaf~change',
    'branch': 'master',
    'change_id': 'Ideadbeaf',
    'project': mocks.PROJECT_NAME,
    'created': '2014-02-11 12:14:28.135200000',
    'updated': '2014-03-11 00:20:08.946000000',
    'status': 'NEW',
    'submittable': True,
    'current_revision': 'rev3',
    'owner': {
        'name': 'Owning Person',
        'email': 'owner@example.com',
        '_account_id': 101,
    },
    'revisions': {
        'rev3': {
            '_number': 3,
            'kind': 'NO_CODE_CHANGE',
            'description': 'Updated commit description',
            'created': '2014-03-11 00:20:08.946000000',
            'ref': 'refs/changes/40/316340/3',

            # 'commit' and 'file' are only requested by CQ for current revision.
            'commit': {
              'message': 'Title\n\nChange-Id: Ideadbeef',
              'parents': [
                {},  # Parent details. CQ only cares about the number of parents
              ],
            },
            'files': {
              'dir/a.txt': {},
              'b.cpp': {},
            }
        },
        'rev2': {
            '_number': 2,
            'kind': 'REWORK',
            'description': 'Address comments',
            'created': '2014-03-11 00:10:33.154300000',
            'ref': 'refs/changes/40/316340/2',
        },
        'rev1': {
            '_number': 1,
            'kind': 'REWORK',
            'description': 'Initial commit',
            'created': '2014-02-11 12:14:28.135200000',
            'ref': 'refs/changes/40/316340/1',
        },
    },
    'labels': {
        'Commit-Queue': {
            'all': [{
              'value': 1,
              '_account_id': 1,
              'email': 'cqer@example.com',
              'date': '2014-03-11 00:21:08.946000000',
            }],
            'values': {
              ' 0': 'Not Ready',
              '+1': 'Dry Run',
              '+2': 'Ready',
            },
            'optional': True,
        },
        'Test-Label': {
            'all': [{
              'value': -1,
              '_account_id': 42,
              'date': '2014-03-11 00:21:08.946000000',
            }],
            'values': {
              '-1': 'nay',
              ' 0': 'abstain',
              '+1': 'yay',
            },
        },
        'Code-Review': {
            'all': [{
              'value': 1,
              '_account_id': 2,
              'date': '2014-03-11 00:21:08.946000000',
            }],
            'values': {
              '-1': 'Do not submit',
              ' 0': 'No opinion',
              '+1': 'Looks good to me',
            },
            'approved': {
              # Vote data here but CQ doesn't care about it.
            },
        },
    },
    'messages': [
        {
            'id': 1,
            'author': 'test-user@test.org',
            'date': '2014-02-11 12:10:14.311200000',
            'message': 'MESSAGE1',
        },
        {
            'id': 2,
            'date': '2014-02-11 12:11:14.311200000',
            'message': 'MESSAGE2',
            '_revision_number': 2,
        },
    ],
    'requirements': [
        {
          'status': 'OK',
          'fallback_text': 'nothing required',
        }
    ],
}


class BasicTypesTestCase(unittest.TestCase):
  def test_revision_info_merged_patchset(self):
    r = gerrit_util.RevisionInfo.from_raw({
      'kind': 'NO_CODE_CHANGE',
      '_number': 4,
      'created': '2019-04-19 23:25:06.000000000',
      # note: no description here.
      'ref': 'refs/changes/18/1183118/4',
    })
    self.assertEqual(r.kind, gerrit_util.RevisionKind.NO_CODE_CHANGE)
    self.assertEqual(r.title, '')

  def test_change_message_info(self):
    r = gerrit_util.ChangeMessageInfo.from_raw({
      'id': 1,
      '_revision_number': 1,
      'author': 'test-user@example.org',  # ignored.
      'date': '2014-02-11 12:10:14.00000000',
      'message': 'foo/bar',
    })
    self.assertEqual(r, gerrit_util.ChangeMessageInfo(
        date=datetime.datetime(2014, 2, 11, 12, 10, 14, tzinfo=pytz.UTC),
        message='foo/bar'))

  def test_label_and_vote_info(self):
    raw = {
      'all': [
        {
          # Normal case.
          u'_account_id': 10001,
          u'email': u'r1@example.com',
          u'date': '2014-03-11 00:20:08.946000000',
          u'value': 2,
        },
        {
          # Account may have no preferred email.
          u'_account_id': 10002,
          u'date': '2014-03-11 00:20:08.946000000',
          u'value': 1,
        },
      ],
      'values': {
        u' 0': u'Not Ready',
        u'+1': u'Dry Run',
        u'+2': u'Ready',
      },
      'approved': {
        # yada, yada. CQ doesn't care.
      },
      'optional': True,
    }
    l = gerrit_util.LabelInfo.from_raw(raw)
    self.assertEqual(l.possible_values, (0, 1, 2))
    self.assertTrue(l.optional)
    self.assertTrue(l.approved)
    self.assertEqual(len(l.votes), 2)
    self.assertEqual(l.votes[0], gerrit_util.VoteInfo(
        account_id=10001,
        email='r1@example.com',
        date=gerrit_util.parse_time('2014-03-11 00:20:08.946000000'),
        value=2,
    ))
    self.assertEqual(l.votes[1], gerrit_util.VoteInfo(
        account_id=10002,
        date=gerrit_util.parse_time('2014-03-11 00:20:08.946000000'),
        value=1,
    ))

  def test_label_and_vote_info_ignored_votes(self):
    raw = {
      'all': [
        { # potential vote -- has no date field nor votes.
          u'_account_id': 10003,
          u'email': u'r3@example.com',
        },
        { # vote by a no longer active user.
          u'_account_id': 10004,
          u'date': '2014-03-11 00:20:08.946000000',
        },
        { # vote was removed by CQ on behalf of a no longer active user.
          u"tag": u"autogenerated:cq",
          u'_account_id': 10005,
          u'email': u'inactive@example.com',
          u'date': '2014-03-11 00:20:08.946000000',
        },
      ],
      'values': {
        u' 0': u'Not Ready',
        u'+1': u'Dry Run',
        u'+2': u'Ready',
      },
    }
    l = gerrit_util.LabelInfo.from_raw(raw)
    self.assertEqual(l.possible_values, (0, 1, 2))
    self.assertEqual(l.votes, ())
    self.assertFalse(l.approved)
    self.assertFalse(l.optional)

  def test_requirement(self):
    r = gerrit_util.Requirement.from_raw({
      'status': 'NOT_READY',
      'fallback_text': 'Approval from non-uploader required',
      'type': 'non_uploader_approval',
      'data': {},
    })
    self.assertEqual(r, gerrit_util.Requirement(
      status=gerrit_util.Requirement.Status.NOT_READY,
      fallback_text='Approval from non-uploader required'))

  def test_time_funcs(self):
    date_str = '2014-03-11 00:20:08.946000000'
    date = datetime.datetime(
        year=2014,
        month=3,
        day=11,
        hour=0,
        minute=20,
        second=8,
        microsecond=946000,
        tzinfo=pytz.UTC,
    )
    self.assertEquals(gerrit_util.parse_time(date_str), date)
    self.assertEquals(gerrit_util.format_time(date), date_str)

  def test_change_info_from_raw(self):
    from_raw = gerrit_util.ChangeInfo.from_raw(
        mocks.HOSTNAME, TEST_RAW_CHANGE_INFO)
    self.assertEqual(from_raw.messages, gerrit_fakes.CHANGE_INFO.messages)
    self.assertEqual(from_raw.labels, gerrit_fakes.CHANGE_INFO.labels)
    self.assertEqual(from_raw.revisions, gerrit_fakes.CHANGE_INFO.revisions)
    self.assertEqual(from_raw, gerrit_fakes.CHANGE_INFO)

  def test_max_cq_vote(self):
    self.assertEqual(gerrit_fakes.change_info(dry_run=True).max_cq_vote, 1)
    self.assertEqual(gerrit_fakes.change_info(dry_run=False).max_cq_vote, 2)
    ci = attr.evolve(gerrit_fakes.change_info(), labels={})
    self.assertEqual(ci.max_cq_vote, 0)

  def assert_repr(self, obj, expected):
    logging.info('%s: %s', type(obj), obj)
    self.assertEqual(repr(obj), expected)
    self.assertEqual(str(obj), expected)

  def test_sane_repr(self):
    """Tests that repr() of basic objects is small for readable logs and test
    failures.

    For fat objects, this means not emitting all the attributes, but only the
    most important ones.
    """
    self.assert_repr(
        gerrit_util.IdentifiedChange('x-review.example.com', 316340),
        'IdentifiedChange(x-review.example.com/316340)')

    self.assert_repr(
        gerrit_util.PinnedChange('x-review.example.com', 316340, 'rev3'),
        'PinnedChange(x-review.example.com/316340/rev3)')

    partial = gerrit_util.PartialChangeInfo.from_raw(
        'x-review.example.com', TEST_RAW_PARTIAL_CHANGE)
    self.assert_repr(
        partial, 'PartialChangeInfo(x-review.example.com/316340/rev3)')

    ci = gerrit_util.ChangeInfo.from_raw(
        'x-review.example.com', TEST_RAW_CHANGE_INFO)
    self.assert_repr(ci, 'ChangeInfo(x-review.example.com/c/316340/3)')

    dep_outofscope = gerrit_util.Dependency(
        hostname='y-review.example.com', number=403,
        outofscope=True)
    self.assert_repr(dep_outofscope, 'Dep(y-review.example.com/403 outofscope)')

    dep = gerrit_util.Dependency(
        hostname='x-review.example.com',
        number=123,
        outofscope=False,
        details=attr.evolve(ci, number=123))
    self.assert_repr(dep, 'Dep(x-review.example.com/c/123/3)')

    self.assert_repr(
        gerrit_util.CQedChange.fake(
            ci, mocks.CONFIG_GROUP, (dep, dep_outofscope)),
        ('CQed(x-review.example.com/c/316340/3'
         ' Dep(x-review.example.com/c/123/3),'
         ' Dep(y-review.example.com/403 outofscope))'))
    self.assert_repr(
        gerrit_util.CQedChange(partial, mocks.CONFIG_GROUP),
        'CQed(x-review.example.com/316340 <deps not computed yet>)')

  def test_get_url(self):
    ci = gerrit_util.ChangeInfo.from_raw(
        'x-review.example.com', TEST_RAW_CHANGE_INFO)
    self.assertEqual(ci.get_url(), 'https://x-review.example.com/316340')

  def test_earliest_equivalent_patchset(self):
    tmpl = gerrit_fakes.CHANGE_INFO.current_revision_info
    revs = {}

    revs['rev1'] = attr.evolve(
        tmpl, patchset=1, title='first upload',
        kind=gerrit_util.RevisionKind.REWORK)
    ci = attr.evolve(gerrit_fakes.CHANGE_INFO, revisions=revs)
    self.assertEqual(ci.earliest_equivalent_patchset, 1)

    revs['rev2'] = attr.evolve(
        tmpl, patchset=2, title='accidentally re-upload',
        kind=gerrit_util.RevisionKind.NO_CHANGE)
    revs['rev3'] = attr.evolve(
        tmpl, patchset=3, title='rebase',
        kind=gerrit_util.RevisionKind.TRIVIAL_REBASE)
    revs['rev4'] = attr.evolve(
        tmpl, patchset=4, title='edit description',
        kind=gerrit_util.RevisionKind.NO_CODE_CHANGE)
    ci = attr.evolve(gerrit_fakes.CHANGE_INFO, revisions=revs)
    self.assertEqual(ci.earliest_equivalent_patchset, 1)

    revs['rev5'] = attr.evolve(
        tmpl, patchset=5, title='address comments',
        kind=gerrit_util.RevisionKind.REWORK)
    ci = attr.evolve(gerrit_fakes.CHANGE_INFO, revisions=revs)
    self.assertEqual(ci.earliest_equivalent_patchset, 5)

    revs['rev5'] = attr.evolve(  # overwrite rev5.
        tmpl, patchset=5, title='unusual, but may happen',
        kind=gerrit_util.RevisionKind.MERGE_FIRST_PARENT_UPDATE)
    ci = attr.evolve(gerrit_fakes.CHANGE_INFO, revisions=revs)
    self.assertEqual(ci.earliest_equivalent_patchset, 5)

  def test_mising_votes_on(self):
    tmpl = gerrit_fakes.CHANGE_INFO.labels['Test-Label']
    ci = attr.evolve(gerrit_fakes.CHANGE_INFO, labels={
      'Missing': attr.evolve(tmpl, approved=False, optional=False),
      'Approved': attr.evolve(tmpl, approved=True),
      'Optional': attr.evolve(tmpl, approved=False, optional=True),
    })
    self.assertEqual(ci.missing_votes_on, ['Missing'])


TEST_RAW_PARTIAL_CHANGE = TEST_RAW_CHANGE_INFO.copy()
TEST_RAW_PARTIAL_CHANGE.pop('labels')
TEST_RAW_PARTIAL_CHANGE.pop('messages')
TEST_RAW_PARTIAL_CHANGE.pop('revisions')


NO_RELATED_CHANGES = {'changes': []}


def _gen_related_change_info(number, rev, parents, status='NEW'):
  # Doc
  # https://gerrit-review.googlesource.com/Documentation/rest-api-changes.html#related-change-and-commit-info
  return {
    'commit': {
      'commit': rev,
      'parents': [
        {'commit': p} for p in parents
      ],
    },
    'project': mocks.PROJECT_NAME,
    '_change_number': number,
    '_revision_number': rev,
    '_current_revision_number': 3,
    'status': status,
  }


_UNSPECIFIED_ARG = object()


def _make_response(code, to_json=_UNSPECIFIED_ARG, raw=_UNSPECIFIED_ARG):
  r = requests.Response()
  assert (raw is _UNSPECIFIED_ARG) != (to_json is _UNSPECIFIED_ARG), (
      'exactly 1 of raw and to_json must be given')
  if raw is _UNSPECIFIED_ARG:
    r._content = gerrit_util.Gerrit._JSON_PREFIX +  json.dumps(to_json)
  else:
    r._content = raw
  r.status_code = code
  return r


class GerritTestCase(unittest.TestCase):
  def setUp(self):
    self.config = test_utils.make_config('''
        config_groups {
          gerrit {
            url: "https://%s"
            projects: {
              name: "%s"
              ref_regexp: "refs/heads/master"
            }
          }
        }
    ''' % (mocks.HOSTNAME, mocks.PROJECT_NAME))
    self.gerrit = gerrit_util.Gerrit(
        self.config, creds=gerrit_util.Credentials(auth=('user', 'token')))
    self.mock_request = mock.patch.object(requests.Session, 'request').start()

  def tearDown(self):
    mock.patch.stopall()

  @mock.patch('infra_libs.instrumented_requests.instrumentation_hook')
  def test_request_empty_response(self, instrumentation_hook_mock):
    self.mock_request.return_value = _make_response(200, raw='')
    response = self.gerrit._request(
        gerrit_util._ApiNames.ADD_COMMENT,
        'POST',
        mocks.HOSTNAME,
        '/changes/123/revisions/deadbeef/set_review',
        params={'fake': 'yeah'},
        body={'message': 'hi!'},
    )
    self.assertEqual(response.status_code, 200)
    self.assertEqual(response.text, '')
    self.assertIsNone(response.json)
    self.mock_request.assert_called_once_with(
        url=('https://x-review.example.com/'
             'a/changes/123/revisions/deadbeef/set_review'),
        hooks=mock.ANY,
        headers={
          'Authorization': 'Basic dXNlcjp0b2tlbg==',
          'Content-Type': 'application/json;charset=UTF-8',
          'Accept-encoding': 'gzip',
          'Accept': 'application/json'},
        params={'fake': 'yeah'},
        timeout=(3.05, 20.0),
        data='{"message": "hi!"}',
        method='POST',
    )
    instrumentation_hook_mock.assert_called_once_with('gerrit/add_comment')

  def test_request_valid_json(self):
    self.mock_request.return_value = _make_response(
        204, {'this': 'is', 'json': 1})
    response = self.gerrit._request(
        gerrit_util._ApiNames.GET_CHANGE, 'GET', mocks.HOSTNAME, '/path')
    self.assertEqual(response.status_code, 204)
    self.assertEqual(response.json, {'this': 'is', 'json': 1})

  def test_request_with_bad_response(self):
    self.mock_request.return_value = _make_response(
        503, raw='missing Gerrit json prefix')
    response = self.gerrit._request(
          gerrit_util._ApiNames.GET_CHANGE, 'GET', mocks.HOSTNAME, '/path')
    self.assertEqual(response.status_code, 503)
    self.assertEqual(response.text, 'missing Gerrit json prefix')
    self.assertIsNone(response.json)

  def test_error_without_json(self):
    response = gerrit_util._Response(status_code=500, json=None, text='oops')
    err = gerrit_util.Error(response)
    self.assertEqual(err.text, 'RAW `oops`')

  def test_error_with_json(self):
    response = gerrit_util._Response(
        status_code=204, json={'js': 'on'}, text=')]}{"js":"on"}')
    err = gerrit_util.Error(response)
    self.assertEqual(err.text, "JSON `{'js': 'on'}`")

  def test_error_generic_5xx(self):
    response = gerrit_util._Response(status_code=502, json=None, text='''
      <!DOCTYPE html> <html lang=en>
      <meta charset=utf-8>
      yada yada yada
      <title>Error 502 (Bad Gateway)!!1</title> <style> *{
      yada yada yada
      </style>
      <a href=//www.google.com/><span id=logo aria-label=Google></span></a>
      <p><b>502.</b>
      <ins>That’s an error.</ins> <p> <ins>That’s all we know.</ins>
    ''')
    err = gerrit_util.Error(response)
    self.assertEqual(err.text, '<Generic 502 error>')

  def test_get_change_details(self):
    change = gerrit_util.IdentifiedChange(mocks.HOSTNAME, 345678)
    self.mock_request.return_value = _make_response(200, TEST_RAW_CHANGE_INFO)
    result, error = self.gerrit._get_change_details(change)
    self.assertIsNone(error)
    self.assertEquals(result, gerrit_util.ChangeInfo.from_raw(
        mocks.HOSTNAME, TEST_RAW_CHANGE_INFO))

  def test_get_change_details_caching_basic(self):
    self.mock_request.return_value = _make_response(200, TEST_RAW_CHANGE_INFO)
    change = gerrit_util.IdentifiedChange(mocks.HOSTNAME, 345678)
    result1, error = self.gerrit.get_change_details_cached(change)
    self.assertIsNone(error)
    result2, error = self.gerrit.get_change_details_cached(change)
    self.assertIsNone(error)
    self.assertEquals(result1, result2)
    self.assertEqual(self.mock_request.call_count, 1)

  def test_get_change_details_ignore_cache(self):
    self.mock_request.return_value = _make_response(200, TEST_RAW_CHANGE_INFO)
    change = gerrit_util.IdentifiedChange(mocks.HOSTNAME, 345678)
    # RPC + set cache
    self.gerrit.get_change_details_ignore_cache(change)
    # RPC + re-sets cache.
    self.gerrit.get_change_details_ignore_cache(change)
    # returns cached value.
    self.gerrit.get_change_details_cached(change)
    self.assertEqual(self.mock_request.call_count, 2)

  def test_get_change_details_purge_cache(self):
    self.mock_request.side_effect = [
      _make_response(200, TEST_RAW_CHANGE_INFO),
      _make_response(500, raw='oops-500'),
      _make_response(501, raw='oops-501'),
    ]
    change = gerrit_util.IdentifiedChange(mocks.HOSTNAME, 345678)
    # RPC + set cache
    self.gerrit.get_change_details_cached(change)
    # RPC fails, but cache must be reset anyway.
    _, err500 = self.gerrit.get_change_details_purge_cache(change)
    # Must return error 501.
    _, err501 = self.gerrit.get_change_details_cached(change)
    self.assertEqual(self.mock_request.call_count, 3)
    self.assertIn('oops-500', str(err500))
    self.assertIn('oops-501', str(err501))

  @mock.patch('infra_internal.services.cq.zulu.now', autospec=True)
  def test_get_change_details_caching_age(self, mock_now):
    change = gerrit_util.IdentifiedChange(mocks.HOSTNAME, 345678)
    self.mock_request.return_value = _make_response(200, TEST_RAW_CHANGE_INFO)
    cached_at = datetime.datetime.utcnow()

    mock_now.return_value = cached_at
    self.gerrit.get_change_details_cached(change)
    # Can use cache.
    mock_now.return_value = cached_at + datetime.timedelta(seconds=1)
    self.gerrit.get_change_details_cached(
        change, max_cache_age=datetime.timedelta(seconds=2))
    self.assertEqual(self.mock_request.call_count, 1)
    # Can't use cache, it's too old.
    mock_now.return_value = cached_at + datetime.timedelta(seconds=5)
    self.gerrit.get_change_details_cached(
        change, max_cache_age=datetime.timedelta(seconds=2))
    self.assertEqual(self.mock_request.call_count, 2)
    # But cache got updated, so next call usees cache.
    self.gerrit.get_change_details_cached(
        change, max_cache_age=datetime.timedelta(seconds=2))
    self.assertEqual(self.mock_request.call_count, 2)

  def test_get_change_details_updated_timestamp(self):
    def raw(version, what=None):
      tstamp = mocks.gen_dt_after(version * 3600)
      r = (what or TEST_RAW_CHANGE_INFO).copy()
      r['updated'] = gerrit_util.format_time(tstamp)
      return r

    def part(version):
      return gerrit_util.PartialChangeInfo.from_raw(
          mocks.HOSTNAME, raw(version, TEST_RAW_PARTIAL_CHANGE))

    def details(version):
      return gerrit_util.ChangeInfo.from_raw(mocks.HOSTNAME, raw(version))

    self.mock_request.return_value = _make_response(200, raw(1))

    ic = gerrit_util.IdentifiedChange(mocks.HOSTNAME, details(1).number)
    # sets cache.
    det1, _ = self.gerrit.get_change_details_cached(ic)
    self.assertEqual(det1, details(1))
    self.assertEqual(self.mock_request.call_count, 1)

    # No new calls.
    det1_same, _ = self.gerrit.get_change_details_cached(ic)
    self.assertIs(det1_same, det1)
    det1_same, _ = self.gerrit.get_change_details_cached(part(1))
    self.assertIs(det1_same, det1)
    self.assertEqual(self.mock_request.call_count, 1)

    # Pretend Gerrit index just gave CQ version=2.
    from_index = part(2)
    # while Gerrit proper has moved to version=3.
    self.mock_request.return_value = _make_response(200, raw(3))
    det3, _ = self.gerrit.get_change_details_cached(from_index)
    self.assertEqual(det3, details(3))
    self.assertEqual(self.mock_request.call_count, 2)

  def test_get_change_details_merge_cl(self):
    details = copy.deepcopy(TEST_RAW_CHANGE_INFO)
    cur = details['revisions'][details['current_revision']]
    cur['commit']['parents'] = (
      {'commit': 'first-parent-belongs-to-branch', 'subject': 'already merged'},
      {'commit': 'some-other-commit', 'subject': 'whatever'},
    )
    cur['files'] = {}  # This is what Gerrit actually returns for merged commit.

    files = {
      '/COMMIT':
        {'status': 'A', 'lines_inserted': 315, 'size_delta': 100, 'size': 100},
      '/MERGE_LIST':
        {'status': 'A', 'lines_inserted': 82, 'size_delta': 5426, 'size': 5426},
      'Makefile':
        {'lines_inserted': 1, 'lines_deleted': 1, 'size_delta': 0, 'size': 60},
      'zoned.cpp':
        {'lines_inserted': 9, 'lines_deleted': 0, 'size_delta': 9, 'size': 148},
      'Documentation/filesystems/overlayfs.txt':
        {'lines_inserted': 1, 'lines_deleted': 1, 'size_delta': -5, 'size': 18},
    }

    fake_responses = {
      'https://x-review.example.com/a/changes/345678/detail':
        _make_response(200, details),
      ('https://x-review.example.com/a/changes/316340/revisions' +
       '/rev3/files?parent=1'):
        _make_response(200, files),
    }
    self.mock_request.side_effect = lambda **kw: fake_responses.pop(kw['url'])
    ci, error = self.gerrit._get_change_details(
        gerrit_util.IdentifiedChange(mocks.HOSTNAME, 345678))
    self.assertIsNone(error)
    self.assertEqual(ci.filenames, (
      'Documentation/filesystems/overlayfs.txt',
      'Makefile',
      'zoned.cpp',
    ))

  def test_add_comment(self):
    # Response body is ignored by CQ.
    self.mock_request.return_value = _make_response(200, {})
    _, error = self.gerrit.add_comment(
        gerrit_util.PinnedChange(mocks.HOSTNAME, 123456, 'deadbeef'),
        'Test message.', tag='cq',
        to=[101, 102])
    self.assertIsNone(error)

  def test_add_labels(self):
    # Response body is ignored by CQ.
    self.mock_request.return_value = _make_response(200, {})
    _, error = self.gerrit.add_labels(
        gerrit_util.PinnedChange(mocks.HOSTNAME, 123456, 'deadbeef'),
        {'Legacy-Commit-Queue': 1})
    self.assertIsNone(error)

  def test_add_labels_on_behalf_of(self):
    # Response body is ignored by CQ.
    self.mock_request.return_value = _make_response(200, {})
    _, error = self.gerrit.add_labels(
        gerrit_util.PinnedChange(mocks.HOSTNAME, 123456, 'deadbeef'),
        {'Commit-Queue': 0},
        on_behalf_of=101)
    self.assertIsNone(error)

  def test_submit_revision(self):
    self.mock_request.return_value = _make_response(200, {})
    result, error = self.gerrit.submit_revision(
        gerrit_util.PinnedChange(mocks.HOSTNAME, 123456, 'deadbeef'))
    self.assertIsNone(error)
    self.assertIsNone(result)

  def test_submit_revision_failure(self):
    self.mock_request.return_value = _make_response(
        409, raw='non-jsonified reasons')
    result, error = self.gerrit.submit_revision(
        gerrit_util.PinnedChange(mocks.HOSTNAME, 123456, 'deadbeef'))
    self.assertIsNone(result)
    self.assertIsNotNone(error)
    self.assertIsInstance(error.error_object, gerrit_util.Error)

  def test_get_dependencies_propagate_error(self):
    ci = gerrit_util.ChangeInfo.from_raw(mocks.HOSTNAME, TEST_RAW_CHANGE_INFO)
    self.assertEqual(ci.number, 316340)

    fake_responses = {
      'https://x-review.example.com/a/changes/316340/revisions/rev3/related':
        _make_response(500, raw='oops'),
    }
    self.mock_request.side_effect = lambda **kw: fake_responses.pop(kw['url'])
    # pylint: disable=unbalanced-tuple-unpacking
    _, error = self.gerrit._get_dependencies(ci)
    self.assertIsNotNone(error)
    self.assertIn('RPC Gerrit.GET_RELATED_CHANGES', str(error))

  def test_get_dependencies_403_is_outofscope(self):
    def item(num, description='T', status='NEW'):
      fake = copy.deepcopy(TEST_RAW_CHANGE_INFO)
      fake['_number'] = num
      fake['status'] = status
      fake['revisions'][fake['current_revision']]['commit']['message'] = (
          description)
      return fake

    ci4 = gerrit_util.ChangeInfo.from_raw(
        mocks.HOSTNAME, item(4, 'T\n\nCq-Depend: 403'))
    fake_responses = {
      'https://x-review.example.com/a/changes/4/revisions/rev3/related':
        _make_response(200, {'changes': []}),

      'https://x-review.example.com/a/changes/403/detail':
        _make_response(403, raw='ACCESS DENIED'),
    }
    self.mock_request.side_effect = lambda **kw: fake_responses.pop(kw['url'])
    # pylint: disable=unbalanced-tuple-unpacking
    result, error = self.gerrit._get_dependencies(ci4)
    self.assertIsNone(error)
    self.assertEqual(result, [
      gerrit_util.Dependency(mocks.HOSTNAME, 403, outofscope=True),
    ])
    self.assertEqual(fake_responses, {})

  def test_get_dependencies_404_is_outofscope(self):
    ci = gerrit_util.ChangeInfo.from_raw(mocks.HOSTNAME, TEST_RAW_CHANGE_INFO)
    fake_responses = {
      'https://x-review.example.com/a/changes/316340/revisions/rev3/related':
        _make_response(200, {'changes': [
          _gen_related_change_info(316340, 'rev3', parents=['PARENT']),
          _gen_related_change_info(111222, 'PARENT', parents=['GRAND']),
        ]}),
      'https://x-review.example.com/a/changes/111222/detail':
        _make_response(404, raw=''),
    }
    self.mock_request.side_effect = lambda **kw: fake_responses.pop(kw['url'])
    # pylint: disable=unbalanced-tuple-unpacking
    result, error = self.gerrit._get_dependencies(ci)
    self.assertIsNone(error)
    self.assertEqual(result, [
      gerrit_util.Dependency(mocks.HOSTNAME, 111222, outofscope=True,
                             hard_requirement=True),
    ])
    self.assertEqual(fake_responses, {})

  def test_get_dependencies_merged_are_ignored_and_excluded(self):
    def item(num, description='T', status='NEW'):
      fake = copy.deepcopy(TEST_RAW_CHANGE_INFO)
      fake['_number'] = num
      fake['status'] = status
      fake['revisions'][fake['current_revision']]['commit']['message'] = (
          description)
      return fake

    ci4 = gerrit_util.ChangeInfo.from_raw(
        mocks.HOSTNAME, item(4, 'T\n\nCq-Depend: 5'))
    ci5 = gerrit_util.ChangeInfo.from_raw(
        mocks.HOSTNAME, item(5, 'T\n\nCq-Depend: ignored:6', 'MERGED'))
    fake_responses = {
      'https://x-review.example.com/a/changes/4/revisions/rev3/related':
        _make_response(200, {'changes': []}),
      'https://x-review.example.com/a/changes/5/detail':
        _make_response(200, infra_types.thaw(ci5.raw_data)),
    }
    self.mock_request.side_effect = lambda **kw: fake_responses.pop(kw['url'])
    # pylint: disable=unbalanced-tuple-unpacking
    result, error = self.gerrit._get_dependencies(ci4)
    self.assertIsNone(error)
    self.assertEqual(result, [])

  def test_get_dependencies(self):
    assert mocks.HOSTNAME.startswith('x-review')
    Y_HOST = mocks.HOSTNAME.replace('x-review', 'y-review')
    config = test_utils.make_config('''
        config_groups {
          gerrit {
            url: "https://%s"
            projects: { name: "%s" }
          }
          gerrit {
            url: "https://%s"
            projects: { name: "%s" }
          }
        }
    ''' % (mocks.HOSTNAME, mocks.PROJECT_NAME, Y_HOST, mocks.PROJECT_NAME))
    self.gerrit = gerrit_util.Gerrit(
        config, creds=gerrit_util.Credentials(auth=('user', 'token')))

    def ci_item(num, desc='T', hostname=mocks.HOSTNAME):
      raw = copy.deepcopy(TEST_RAW_CHANGE_INFO)
      raw['_number'] = num
      raw['revisions'][raw['current_revision']]['commit']['message'] = desc
      return gerrit_util.ChangeInfo.from_raw(hostname, raw)

    ci4 = ci_item(10, 'T\n\nCq-Depend: y:22')
    ci21 = ci_item(21, Y_HOST)
    ci22 = ci_item(22, Y_HOST)
    related_21_22 = [
      _gen_related_change_info(22, 'rev3', parents=['PARENT']),
      _gen_related_change_info(21, 'PARENT', parents=['20-was-merged']),
    ]
    fake_responses = {
      'https://x-review.example.com/a/changes/10/revisions/rev3/related':
        _make_response(200, NO_RELATED_CHANGES),

      'https://y-review.example.com/a/changes/22/detail':
        _make_response(200, infra_types.thaw(ci22.raw_data)),
      'https://y-review.example.com/a/changes/22/revisions/rev3/related':
        _make_response(200, {'changes': related_21_22}),

      'https://y-review.example.com/a/changes/21/detail':
        _make_response(200, infra_types.thaw(ci21.raw_data)),
      'https://y-review.example.com/a/changes/21/revisions/rev3/related':
        _make_response(200, {'changes': related_21_22}),
    }
    self.mock_request.side_effect = lambda **kw: fake_responses.pop(kw['url'])
    # pylint: disable=unbalanced-tuple-unpacking
    result, error = self.gerrit._get_dependencies(ci4)
    self.assertIsNone(error)
    self.assertEqual([r.number for r in result], [22, 21])
    self.assertEqual({}, fake_responses)

  def test_get_dependencies_outofscope(self):
    assert mocks.HOSTNAME.startswith('x-review')
    Y_HOST = mocks.HOSTNAME.replace('x-review', 'y-review')
    config = test_utils.make_config('''
        config_groups {
          gerrit {
            url: "https://%s"
            projects: { name: "%s" }
          }
          gerrit {
            url: "https://%s"
            projects: { name: "WILL NOT MATCH" }
          }
        }
    ''' % (mocks.HOSTNAME, mocks.PROJECT_NAME, Y_HOST))
    self.gerrit = gerrit_util.Gerrit(
        config, creds=gerrit_util.Credentials(auth=('user', 'token')))

    def ci_item(num, desc='T', hostname=mocks.HOSTNAME):
      raw = copy.deepcopy(TEST_RAW_CHANGE_INFO)
      raw['_number'] = num
      raw['revisions'][raw['current_revision']]['commit']['message'] = desc
      return gerrit_util.ChangeInfo.from_raw(hostname, raw)

    ci4 = ci_item(10, 'T\n\nCq-Depend: y:22')
    ci22 = ci_item(22, Y_HOST)
    fake_responses = {
      'https://x-review.example.com/a/changes/10/revisions/rev3/related':
        _make_response(200, NO_RELATED_CHANGES),

      'https://y-review.example.com/a/changes/22/detail':
        _make_response(200, infra_types.thaw(ci22.raw_data)),
    }
    self.mock_request.side_effect = lambda **kw: fake_responses.pop(kw['url'])
    # pylint: disable=unbalanced-tuple-unpacking
    result, error = self.gerrit._get_dependencies(ci4)
    self.assertIsNone(error)
    self.assertEqual([r.number for r in result], [22])
    self.assertTrue(result[0].outofscope)
    self.assertEqual({}, fake_responses)

  def test_get_candidates_basic(self):
    def item(fake, num):
      fake = fake.copy()
      fake['_number'] = num
      return fake

    fake_responses = {
      'https://x-review.example.com/a/changes/':
        _make_response(200, [item(TEST_RAW_PARTIAL_CHANGE, 456)]),
      'https://x-review.example.com/a/changes/456/detail':
        _make_response(200, item(TEST_RAW_CHANGE_INFO, 456)),
      'https://x-review.example.com/a/changes/456/revisions/rev3/related':
        _make_response(200, {'changes': []}),
    }
    self.mock_request.side_effect = lambda **kw: fake_responses.pop(kw['url'])
    # pylint: disable=unbalanced-tuple-unpacking
    result, error = self.gerrit.get_candidates()
    self.assertIsNone(error)
    self.assertEqual(len(result), 1)
    self.assertEqual(result[0].config_group, self.config.config_groups[0])
    self.assertEqual(result[0].number, 456)
    self.assertEqual(result[0].dependencies, ())

  def test_get_candidates_filter_no_longer_useful(self):
    def item(fake, num, pop_labels=False, status='NEW'):
      fake = fake.copy()
      fake['_number'] = num
      fake['status'] = status
      if pop_labels:
        del fake['labels']
      return fake

    fake_responses = {
      'https://x-review.example.com/a/changes/': _make_response(
          200, [item(TEST_RAW_PARTIAL_CHANGE, i) for i in (1, 2, 3)]),

      'https://x-review.example.com/a/changes/1/detail':
        _make_response(200, item(TEST_RAW_CHANGE_INFO, 1, pop_labels=True)),
      'https://x-review.example.com/a/changes/2/detail':
        _make_response(200, item(TEST_RAW_CHANGE_INFO, 2, status='NEW')),
      'https://x-review.example.com/a/changes/3/detail':
        _make_response(200, item(TEST_RAW_CHANGE_INFO, 3, status='MERGED')),

      'https://x-review.example.com/a/changes/1/revisions/rev3/related':
        _make_response(200, NO_RELATED_CHANGES),
      'https://x-review.example.com/a/changes/2/revisions/rev3/related':
        _make_response(200, NO_RELATED_CHANGES),
      'https://x-review.example.com/a/changes/3/revisions/rev3/related':
        _make_response(200, NO_RELATED_CHANGES),
    }
    self.mock_request.side_effect = lambda **kw: fake_responses.pop(kw['url'])
    # pylint: disable=unbalanced-tuple-unpacking
    result, error = self.gerrit.get_candidates()
    self.assertIsNone(error)
    self.assertEqual([r.number for r in result], [2])

  @mock.patch.object(gerrit_util._ProjectQuerySpec, 'MIN_REPLACE_BY_PREFIX', 2)
  def test_get_candidates_many_projects_check_queries(self):
    config = test_utils.make_config('''
        config_groups {
          gerrit {
            url: "https://x-review.example.com"
            # These will be aggegated as "parent" prefix.
            projects: { name: "parent/1" }
            projects: { name: "parent/2" }
            projects: { name: "parent/3" }
          }
          gerrit {
            url: "https://y-review.example.com"
            # These will be combined into 1 query.
            projects: { name: "y1" }
            projects: { name: "y2" }
          }
          gerrit {
            url: "https://z-review.example.com"
            projects: { name: "one" }
          }
        }
    ''')
    gerrit = gerrit_util.Gerrit(
        config, creds=gerrit_util.Credentials(auth=('user', 'token')))
    url_to_query = {}
    def record(**kw):
      url_to_query[kw['url']] = kw['params']['q']
      return _make_response(200, [])
    self.mock_request.side_effect = record
    # pylint: disable=unbalanced-tuple-unpacking
    result, error = gerrit.get_candidates()
    self.assertIsNone(error)
    self.assertEquals(result, [])
    self.assertEquals(url_to_query, {
      'https://x-review.example.com/a/changes/':
        ('-age:1week label:Commit-Queue>0 '
         'limit:10000 status:NEW projects:"parent"'),
      'https://y-review.example.com/a/changes/':
        ('-age:1week label:Commit-Queue>0 '
         'limit:10000 status:NEW (project:"y1" OR project:"y2")'),
      'https://z-review.example.com/a/changes/':
        ('-age:1week label:Commit-Queue>0 '
         'limit:10000 status:NEW project:"one"'),
    })

  def test_get_candidates_many_projects(self):
    config = test_utils.make_config('''
        config_groups {
          gerrit {
            url: "https://x-review.example.com"
            projects: { name: "proj1" }
            projects: { name: "proj2" }
            projects: { name: "proj3" }
          }
        }
    ''')
    gerrit = gerrit_util.Gerrit(
        config, creds=gerrit_util.Credentials(auth=('user', 'token')))

    def item(fake, project, num):
      fake = fake.copy()
      fake['_number'] = num
      fake['project'] = project
      fake['branch'] = 'master'
      return fake

    fake_responses = {
      'https://x-review.example.com/a/changes/': [
        item(TEST_RAW_CHANGE_INFO, 'proj1', 111),
        item(TEST_RAW_CHANGE_INFO, 'proj2', 22),
      ],

      'https://x-review.example.com/a/changes/111/detail':
        item(TEST_RAW_CHANGE_INFO, 'proj1', 111),
      'https://x-review.example.com/a/changes/22/detail':
        item(TEST_RAW_CHANGE_INFO, 'proj2', 22),

      'https://x-review.example.com/a/changes/111/revisions/rev3/related':
        NO_RELATED_CHANGES,
      'https://x-review.example.com/a/changes/22/revisions/rev3/related':
        NO_RELATED_CHANGES,
    }
    self.mock_request.side_effect = lambda **kw: _make_response(
        200, fake_responses.pop(kw['url']))

    # pylint: disable=unbalanced-tuple-unpacking
    result, error = gerrit.get_candidates()
    self.assertIsNone(error)
    self.assertEquals(
        sorted((r.number, r.change_info.project) for r in result),
        [(22, 'proj2'), (111, 'proj1')])

  def test_get_candidates_many_hosts(self):
    config = test_utils.make_config('''
        config_groups {
          gerrit {
            url: "https://rev1-review.example.com"
            projects: { name: "rev1" }
          }
          gerrit {
            url: "https://rev2-review.example.com"
            projects: { name: "rev2" }
          }
        }
    ''')
    gerrit = gerrit_util.Gerrit(
        config, creds=gerrit_util.Credentials(auth=('user', 'token')))

    def item(fake, project, num):
      fake = fake.copy()
      fake['_number'] = num
      fake['project'] = project
      fake['branch'] = 'master'
      return fake

    def fake_response(**kw):
      if kw['url'] == 'https://rev1-review.example.com/a/changes/111/detail':
        raw = item(TEST_RAW_CHANGE_INFO, 'rev1', 111)
      elif kw['url'] == 'https://rev2-review.example.com/a/changes/22/detail':
        raw = item(TEST_RAW_CHANGE_INFO, 'rev2', 22)
      elif kw['url'] == 'https://rev1-review.example.com/a/changes/':
        raw = [item(TEST_RAW_PARTIAL_CHANGE, 'rev1', 111)]
      elif kw['url'] == 'https://rev2-review.example.com/a/changes/':
        raw = [item(TEST_RAW_PARTIAL_CHANGE, 'rev2', 22)]
      elif kw['url'].endswith('related'):
        raw = NO_RELATED_CHANGES
      return _make_response(200, raw)
    self.mock_request.side_effect = fake_response

    # pylint: disable=unbalanced-tuple-unpacking
    result, error = gerrit.get_candidates()
    self.assertIsNone(error)
    self.assertEquals(
        sorted(
            (r.number, r.change_info.project, r.change_info.hostname)
            for r in result
        ), [
          (22, 'rev2', 'rev2-review.example.com'),
          (111, 'rev1', 'rev1-review.example.com')
        ]
    )

  def test_get_candidates_many_projects_error(self):
    config = test_utils.make_config('''
        config_groups {
          gerrit {
            url: "https://x-review.example.com"
            projects: { name: "rev1" }
            projects: { name: "rev2" }
            projects: { name: "rev3" }
          }
        }
    ''')
    gerrit = gerrit_util.Gerrit(
        config, creds=gerrit_util.Credentials(auth=('user', 'token')))

    def raise_if_second(**kw):
      if 'project:rev2' in kw['params']['q']:
        raise Exception('oops')
      return []

    self.mock_request.side_effect = raise_if_second
    # pylint: disable=unbalanced-tuple-unpacking
    _, error = gerrit.get_candidates()
    self.assertIsNotNone(error)

  @mock.patch.object(gerrit_util._ProjectQuerySpec, 'MIN_REPLACE_BY_PREFIX', 3)
  def test_get_candidates_project_filtered(self):
    config = test_utils.make_config('''
        config_groups {
          gerrit {
            url: "https://x-review.example.com"
            projects: { name: "proj/1" }
            projects: { name: "proj/2" }
          }
        }
    ''')
    gerrit = gerrit_util.Gerrit(
        config, creds=gerrit_util.Credentials(auth=('user', 'token')))

    def item(fake, project, num):
      fake = fake.copy()
      fake['_number'] = num
      fake['project'] = project
      return fake

    fake_response_data = {
      'https://x-review.example.com/a/changes/': [
        item(TEST_RAW_PARTIAL_CHANGE, 'proj/1', 100),
        item(TEST_RAW_PARTIAL_CHANGE, 'proj/3', 300),
      ],

      'https://x-review.example.com/a/changes/100/detail':
          item(TEST_RAW_CHANGE_INFO, 'proj/1', 100),
      'https://x-review.example.com/a/changes/100/revisions/rev3/related':
          NO_RELATED_CHANGES,
    }
    self.mock_request.side_effect = lambda **kw: _make_response(
        200, fake_response_data.pop(kw['url']))

    # pylint: disable=unbalanced-tuple-unpacking
    result, error = gerrit.get_candidates()
    self.assertIsNone(error)
    self.assertEqual([cqed.number for cqed in result], [100])

  def test_get_candidates_ref_filtered(self):
    config = test_utils.make_config('''
        config_groups {
          gerrit {
            url: "https://x-review.example.com"
            projects: {
              name: "%s"
              ref_regexp: "refs/heads/master"
            }
          }
        }
        config_groups {
          gerrit {
            url: "https://x-review.example.com"
            projects: {
              name: "%s"
              ref_regexp: "refs/foo/[^/]+"
            }
          }
        }
    ''' % (mocks.PROJECT_NAME, mocks.PROJECT_NAME))
    gerrit = gerrit_util.Gerrit(
        config, creds=gerrit_util.Credentials(auth=('user', 'token')))

    def item(fake, branch, num):
      fake = fake.copy()
      fake['_number'] = num
      fake['branch'] = branch
      return fake

    fake_response_data = {
      'https://x-review.example.com/a/changes/': [
        item(TEST_RAW_PARTIAL_CHANGE, 'master', 100),
        item(TEST_RAW_PARTIAL_CHANGE, 'refs/foo/blah', 101),
        item(TEST_RAW_PARTIAL_CHANGE, 'refs/not/matched', 999),
      ],

      'https://x-review.example.com/a/changes/100/detail':
          item(TEST_RAW_CHANGE_INFO, 'master', 100),
      'https://x-review.example.com/a/changes/101/detail':
          item(TEST_RAW_CHANGE_INFO, 'refs/foo/blah', 101),

      # This shouldn't be necessary, but provide it anyway
      # such that bad ref regexp filtering is detected.
      'https://x-review.example.com/a/changes/999/detail':
          item(TEST_RAW_CHANGE_INFO, 'refs/not/matched', 999),

      'https://x-review.example.com/a/changes/100/revisions/rev3/related':
          NO_RELATED_CHANGES,
      'https://x-review.example.com/a/changes/101/revisions/rev3/related':
          NO_RELATED_CHANGES,
    }
    self.mock_request.side_effect = lambda **kw: _make_response(
        200, fake_response_data.pop(kw['url']))

    # pylint: disable=unbalanced-tuple-unpacking
    result, error = gerrit.get_candidates()
    self.assertIsNone(error)
    self.assertEquals(
        sorted((r.number, r.change_info.target_ref, r.config_group)
               for r in result),
        [(100, 'refs/heads/master', config.config_groups[0]),
         (101, 'refs/foo/blah', config.config_groups[1])])

  def test_get_candidates_only_open_changes(self):
    no_longer_open = TEST_RAW_CHANGE_INFO.copy()
    no_longer_open['status'] = 'MERGED'
    fake_response_data = {
      'https://x-review.example.com/a/changes/': [
        TEST_RAW_PARTIAL_CHANGE,
      ],
      'https://x-review.example.com/a/changes/100/detail': no_longer_open,
    }
    self.mock_request.side_effect = lambda **kw: _make_response(
        200, fake_response_data.pop(kw['url']))
    # pylint: disable=unbalanced-tuple-unpacking
    result, error = self.gerrit.get_candidates()
    self.assertIsNone(error)
    self.assertEqual(result, [])

  def test_get_candidates_is_empty(self):
    self.mock_request.side_effect = [_make_response(200, [])]
    # pylint: disable=unbalanced-tuple-unpacking
    result, error = self.gerrit.get_candidates()
    self.assertIsNone(error)
    self.assertEqual(result, [])

  @mock.patch('infra_internal.services.cq.gerrit_util._CONCURRENT_WORKERS', 1)
  def test_get_candidates_with_errors(self):
    def gen(num, tmpl):
      raw = tmpl.copy()
      raw['_number'] = num
      return raw

    fake_responses = {
      'https://x-review.example.com/a/changes/': _make_response(200, [
          gen(i, TEST_RAW_PARTIAL_CHANGE) for i in [1, 2, 3, 4]]),
      'https://x-review.example.com/a/changes/1/detail':
          _make_response(500, 'oops'),
      'https://x-review.example.com/a/changes/2/detail':
          _make_response(200, gen(2, TEST_RAW_CHANGE_INFO)),
      'https://x-review.example.com/a/changes/3/detail':
          _make_response(404, ''),  # Change doesn't exist.
      'https://x-review.example.com/a/changes/4/detail':
          Exception('network flake'),
      'https://x-review.example.com/a/changes/2/revisions/rev3/related':
          _make_response(200, NO_RELATED_CHANGES),
    }
    def request_fake(**kw):
      v = fake_responses.pop(kw['url'])
      if isinstance(v, Exception):
        raise v
      return v
    self.mock_request.side_effect = request_fake

    # pylint: disable=unbalanced-tuple-unpacking
    result, error = self.gerrit.get_candidates()
    self.assertIsNone(error)
    self.assertEqual(len(result), 1)

  @mock.patch('infra_internal.services.cq.alerts.SendAlert',
              autospec=True, return_value=None)
  @mock.patch.object(gerrit_util.Gerrit, 'TOO_MANY_PENDING_CHANGES', 3)
  def test_get_candidates_alert_too_many(self, mock_alert):
    def gen(num, tmpl):
      raw = tmpl.copy()
      raw['_number'] = num
      return raw

    fake_response_data = {
      'https://x-review.example.com/a/changes/':
          [gen(i+1, TEST_RAW_PARTIAL_CHANGE) for i in xrange(5)],
    }
    for i in xrange(5):
      url = 'https://x-review.example.com/a/changes/%d/detail' % (i+1)
      fake_response_data[url] = gen(i+1, TEST_RAW_CHANGE_INFO)
      url = ('https://x-review.example.com/a/changes/%d/'
             'revisions/rev3/related' % (i+1))
      fake_response_data[url] = NO_RELATED_CHANGES

    self.mock_request.side_effect = lambda **kw: _make_response(
        200, fake_response_data.pop(kw['url']))

    # pylint: disable=unbalanced-tuple-unpacking
    result, error = self.gerrit.get_candidates()
    self.assertIsNone(error)
    self.assertEquals(len(result), 5)
    self.assertEqual(mock_alert.called, 1)

  def test_do_one_query_caches_results(self):
    fake_responses = {
      'https://x-review.example.com/a/changes/':
        _make_response(200, [TEST_RAW_PARTIAL_CHANGE]),
    }
    self.mock_request.side_effect = lambda **kw: fake_responses.pop(kw['url'])
    spec = ('x-review.example.com', gerrit_util._ProjectQuerySpec(
        or_projects=(mocks.PROJECT_NAME,)))
    now = zulu.now()
    with mock.patch.object(zulu, 'now', return_value=now):
      # pylint: disable=unbalanced-tuple-unpacking
      results, err = self.gerrit._do_one_query(spec)
    self.assertIsNone(err)
    exp = (
      gerrit_util.PartialChangeInfo.from_raw(
          'x-review.example.com', TEST_RAW_PARTIAL_CHANGE),
    )
    self.assertEqual(results, exp)
    self.assertEqual(self.gerrit._prior_candidates, {
      spec: gerrit_util._CandidateQueryResults(
          queried_at=now,
          full_scanned_at=now,
          results=exp,
      )
    })

  @mock.patch('infra_internal.services.cq.alerts.SendAlert',
              autospec=True, return_value=None)
  def test_do_one_query_alert_on_more_changes(self, mock_alert):
    query_result = [TEST_RAW_PARTIAL_CHANGE.copy()]
    # Ugly gerrit way to tell clients that last returned ChangeInfo isn't
    # actually last.
    query_result[-1]['_more_changes'] = True
    fake_responses = {
      'https://x-review.example.com/a/changes/':
          _make_response(200, query_result),
    }
    self.mock_request.side_effect = lambda **kw: fake_responses.pop(kw['url'])
    spec = ('x-review.example.com', gerrit_util._ProjectQuerySpec(
        or_projects=(mocks.PROJECT_NAME,)))
    # pylint: disable=unbalanced-tuple-unpacking
    results, err = self.gerrit._do_one_query(spec)
    # Call must still succeed returning whatever was fetched.
    self.assertIsNone(err)
    self.assertEqual(len(results), 1)
    # But also send alert.
    self.assertEqual(mock_alert.called, 1)

  @mock.patch('infra_internal.services.cq.alerts.SendAlert',
              autospec=True, return_value=None)
  def test_do_one_query_merge_on_more_changes_with_prior(self, mock_alert):

    def part_item_raw(number, after_sec):
      raw = TEST_RAW_PARTIAL_CHANGE.copy()
      raw['_number'] = number
      raw['updated'] = gerrit_util.format_time(mocks.gen_dt_after(after_sec))
      return raw

    def part_item(number, after_sec):
      return gerrit_util.PartialChangeInfo.from_raw(
          'x-review.example.com', part_item_raw(number, after_sec))

    spec = ('x-review.example.com', gerrit_util._ProjectQuerySpec(
        or_projects=(mocks.PROJECT_NAME,)))
    self.gerrit._prior_candidates[spec] = gerrit_util._CandidateQueryResults(
        queried_at=mocks.gen_dt_after(2000),
        full_scanned_at=mocks.gen_dt_after(2000),
        results=(part_item(6, 1990), part_item(5, 1950)),
    )

    query_result = [part_item_raw(7, 2990), part_item_raw(5, 2110)]
    # Ugly gerrit way to tell clients that last returned ChangeInfo isn't
    # actually last.
    query_result[-1]['_more_changes'] = True
    fake_responses = {
      'https://x-review.example.com/a/changes/':
          _make_response(200, query_result),
    }
    self.mock_request.side_effect = lambda **kw: fake_responses[kw['url']]
    # pylint: disable=unbalanced-tuple-unpacking
    results, err = self.gerrit._do_one_query(spec)
    self.assertIsNone(err)
    self.assertEqual(results, (
      part_item(7, 2990),
      part_item(5, 2110),
      part_item(6, 1990), # from prior results
    ))
    self.assertEqual(mock_alert.called, 0)

  def test_get_related_cache(self):
    change = gerrit_util.PinnedChange('x-review.example.com', 37, 'commit37')
    self.mock_request.side_effect = [
        _make_response(200, {'changes': [
          _gen_related_change_info(37, 'commit37', parents=['commit19']),
        ]}),
    ]
    # pylint: disable=unbalanced-tuple-unpacking
    result, error = self.gerrit._get_related(change)
    self.assertIsNone(error)
    result2, error = self.gerrit._get_related(change)
    self.assertIsNone(error)
    self.assertIs(result, result2)


class TestCache(unittest.TestCase):
  def setUp(self):
    self._cache = gerrit_util._Cache(max_age=datetime.timedelta(seconds=10))

  def test_basic(self):
    self.assertIsNone(self._cache.get('k1'))

    self._cache.add('k1', 'v1')
    item = self._cache.get('k1')
    self.assertEqual(item.key, 'k1')
    self.assertEqual(item.value, 'v1')

    self._cache.add('k1', 'v2')
    item = self._cache.get('k1')
    self.assertEqual(item.key, 'k1')
    self.assertEqual(item.value, 'v2')

  def test_purge(self):
    self._cache.add('k1', 'v1')
    self._cache.purge('k1')
    self.assertIsNone(self._cache.get('k1'))

  @mock.patch('infra_internal.services.cq.zulu.now', autospec=True)
  def test_cant_add_future_cached_at(self, now_mock):
    now = datetime.datetime.utcnow()
    self._cache = gerrit_util._Cache(max_age=datetime.timedelta(seconds=10))
    now_mock.return_value = now
    self._cache.add('k1', 'v1', cached_at=now + datetime.timedelta(hours=10))
    item = self._cache.get('k1')
    self.assertEqual(item.key, 'k1')
    self.assertEqual(item.value, 'v1')
    self.assertEqual(item.cached_at, now)

  @mock.patch('infra_internal.services.cq.zulu.now', autospec=True)
  def test_caches_newest_only(self, now_mock):
    now = datetime.datetime.utcnow()
    self._cache = gerrit_util._Cache(max_age=datetime.timedelta(seconds=10))
    now_mock.return_value = now
    self._cache.add('k1', 'v-2', cached_at=now - datetime.timedelta(seconds=2))
    self.assertEqual(self._cache.get('k1').value, 'v-2')

    self._cache.add('k1', 'v-3', cached_at=now - datetime.timedelta(seconds=3))
    self.assertEqual(self._cache.get('k1').value, 'v-2')

    self._cache.add('k1', 'v-1', cached_at=now - datetime.timedelta(seconds=1))
    self.assertEqual(self._cache.get('k1').value, 'v-1')

  @mock.patch('infra_internal.services.cq.zulu.now', autospec=True)
  def test_pruning(self, now_mock):
    start = datetime.datetime.utcnow()
    self._cache = gerrit_util._Cache(max_age=datetime.timedelta(seconds=10))
    now_mock.return_value = start
    for i in xrange(10):
      self._cache.add('k%2d' % i, 'rev1-%2i' %i)
    self.assertEqual(len(self._cache._map), 10)

    now_mock.return_value = start + datetime.timedelta(seconds=20)
    i = 10
    for i in [1, 4, 7, 10, 13]:
      self._cache.add('k%2d' % i, 'rev2-%2i' %i)
    # This should have done pruning of old items.
    self.assertEqual(len(self._cache._map), 5)
    # ... but shouldn't remove newer versions.
    for i in [1, 4, 7, 10, 13]:
      self.assertEqual(self._cache.get('k%2d' % i).value, 'rev2-%2i' %i)


class ProjectsParitioningTest(unittest.TestCase):
  def test_one_project(self):
    self.assertEqual(
        gerrit_util._ProjectQuerySpec.partition_projects({'one'}),
        [gerrit_util._ProjectQuerySpec(or_projects=('one',))])

  @mock.patch.object(gerrit_util._ProjectQuerySpec, 'MAX_PROJECTS_PER_QUERY', 3)
  def test_below_max_per_query(self):
    self.assertEqual(
        gerrit_util._ProjectQuerySpec.partition_projects({'a', 'c', 'b'}),
        [gerrit_util._ProjectQuerySpec(or_projects=('a', 'b', 'c'))])

  @mock.patch.object(gerrit_util._ProjectQuerySpec, 'MAX_PROJECTS_PER_QUERY', 2)
  def test_above_max_per_query(self):
    self.assertEqual(
        gerrit_util._ProjectQuerySpec.partition_projects({'a', 'c', 'b'}),
        [gerrit_util._ProjectQuerySpec(or_projects=('a', 'b')),
         gerrit_util._ProjectQuerySpec(or_projects=('c',))])

  @mock.patch.object(gerrit_util._ProjectQuerySpec, 'MAX_PROJECTS_PER_QUERY', 3)
  def test_equalize_query_lengths(self):
    self.assertEqual(
        gerrit_util._ProjectQuerySpec.partition_projects({'a', 'c', 'd', 'b'}),
        # Split 2, 2 instead of 3, 1.
        [gerrit_util._ProjectQuerySpec(or_projects=('a', 'b')),
         gerrit_util._ProjectQuerySpec(or_projects=('c', 'd'))])

  @mock.patch.object(gerrit_util._ProjectQuerySpec, 'MIN_REPLACE_BY_PREFIX', 3)
  def test_below_prefix_replacement(self):
    self.assertEqual(
        gerrit_util._ProjectQuerySpec.partition_projects(
            {'a/1', 'd', 'a/2', 'b'}),
        [gerrit_util._ProjectQuerySpec(or_projects=('a/1', 'a/2', 'b', 'd'))])

  @mock.patch.object(gerrit_util._ProjectQuerySpec, 'MIN_REPLACE_BY_PREFIX', 3)
  def test_above_prefix_replacement(self):
    self.assertEqual(
        gerrit_util._ProjectQuerySpec.partition_projects(
            {'a/1', 'd', 'a/3', 'e', 'a/2', 'a/4'}),
        [gerrit_util._ProjectQuerySpec(common_prefix='a'),
         gerrit_util._ProjectQuerySpec(or_projects=('d', 'e'))])

  def test_hard_limit_enforcement(self):
    partition = gerrit_util._ProjectQuerySpec.partition_projects(
        map(str, xrange(200)))
    max_terms = max(len(spec.or_projects or ()) for spec in partition)
    # Non-project part of the query  + projects should amount to less than 100
    # terms due to Gerrit limitations.
    self.assertLess(max_terms, 90)  # ~10 are already used for non-project terms

  @mock.patch.object(gerrit_util._ProjectQuerySpec, 'MIN_REPLACE_BY_PREFIX', 3)
  @mock.patch.object(gerrit_util._ProjectQuerySpec, 'MAX_PROJECTS_PER_QUERY', 1)
  def test_partition_from_config(self):
    cfg = test_utils.make_config('''
      config_groups {
        gerrit {
          url: "https://x-review.example.com"
          projects { name: "x/1" }
          projects { name: "x/2" }
          projects { name: "x/3" }
          projects { name: "x/4" }
        }
        gerrit {
          url: "https://y-review.example.com"
          projects { name: "y/1" }
          projects { name: "y/2" }
        }
      }
    ''')
    self.assertEqual(
        gerrit_util._ProjectQuerySpec.partition_from_config(cfg),
        [
          ('x-review.example.com',
           gerrit_util._ProjectQuerySpec(common_prefix='x')),
          ('y-review.example.com',
           gerrit_util._ProjectQuerySpec(or_projects=('y/1',))),
          ('y-review.example.com',
           gerrit_util._ProjectQuerySpec(or_projects=('y/2',))),
        ])
