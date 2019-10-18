# Copyright (c) 2011 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Unit tests for project_utils.py."""

import base64
import os
import shutil
import unittest

import httplib2
import mock

import googleapiclient.errors
from testing_support import trial_dir

from infra_internal.services.cq import alerts
from infra_internal.services.cq import project_utils
from infra_internal.services.cq import service_util
from infra_internal.services.cq.pb import cq_pb2
from infra_internal.services.cq.test import cmdparser_test
from infra_internal.services.cq.test import test_utils


class ShouldCommitSuicideTest(unittest.TestCase):
  def setUp(self):
    super(ShouldCommitSuicideTest, self).setUp()
    self.options = cmdparser_test.make_options(cq_project='<project>')
    self.fake_config = test_utils.basic_config(project='<project>')

  def test_normal(self):
    with mock.patch('infra_internal.services.cq.project_utils.load_config',
                    autospec=True,
                    return_value=self.fake_config):
      self.fake_config._revision = '<loaded>'
      self.assertFalse(
          project_utils.should_commit_suicide_due_to_changed_config(
              self.options, '<loaded>'))
      self.fake_config._revision = '<new>'
      self.assertTrue(project_utils.should_commit_suicide_due_to_changed_config(
          self.options, '<loaded>'))

  def test_transient(self):
    with mock.patch('infra_internal.services.cq.project_utils.load_config',
                    autospec=True,
                    side_effect=[project_utils.ProjectConfigLoadError(),
                                 IOError()]):
      self.assertFalse(
          project_utils.should_commit_suicide_due_to_changed_config(
              self.options, '<loaded>'))
      self.assertFalse(
          project_utils.should_commit_suicide_due_to_changed_config(
              self.options, '<loaded>'))

  def test_project_is_no_longer_defined(self):
    with mock.patch('infra_internal.services.cq.project_utils.load_config',
                    autospec=True, side_effect=
                        project_utils.NotSupportedProjectError('<project>')):
      self.assertTrue(project_utils.should_commit_suicide_due_to_changed_config(
          self.options, '<loaded>'))

  def test_bad_config(self):
    with mock.patch('infra_internal.services.cq.project_utils.load_config',
                    autospec=True,
                    side_effect=project_utils.InvalidProjectConfig()):
      self.assertTrue(project_utils.should_commit_suicide_due_to_changed_config(
          self.options, '<loaded>'))


class LuciProjectsTest(trial_dir.TestCase):
  def setUp(self):
    super(LuciProjectsTest, self).setUp()
    self.mock_client = mock.Mock()
    self.options = cmdparser_test.make_options(self.root_dir, 'chromium')
    self.configs = {
      'projects/chromium': {
        'content': base64.b64encode('''
          config_groups {
            gerrit {
              url: "https://chromium-review.example.com"
              projects { name: "chromium" }
            }
          }
        '''),
        'revision': 'deadbeef2',
        'url': 'https://gitiles.url/deadbeef2/commit-queue.cfg',
      },
    }
    def get_config(config_set, **_):
      ret = mock.Mock()
      v = self.configs.get(config_set)
      if isinstance(v, Exception):
        ret.execute.side_effect = [v]
      elif v is None:
        ret.execute.side_effect = [googleapiclient.errors.HttpError(
          httplib2.Response({'status': 404}),
          content='{"error":{"message":"The requested config is not found"}}')
        ]
      else:
        ret.execute.return_value = v
      return ret
    self.mock_client.get_config.side_effect = get_config
    self._with_client_ctx = service_util.with_client(
        self.mock_client, self.options.luci_config_hostname)
    self._with_client_ctx.__enter__()

  def tearDown(self):
    self._with_client_ctx.__exit__(None, None, None)
    mock.patch.stopall()
    super(LuciProjectsTest, self).tearDown()

  def test_load_not_existing(self):
    self.options.project = 'not-exists'
    with self.assertRaises(project_utils.NotSupportedProjectError):
      project_utils.load_config(self.options)

  def test_load_exists(self):
    config = project_utils.load_config(self.options)
    self.assertEqual(config.project, 'chromium')
    self.assertEqual(config.revision, 'deadbeef2')

  def test_load_luci_config_error(self):
    self.configs['projects/chromium'] = Exception('hell broke loose')
    with self.assertRaises(project_utils.ProjectConfigLoadError):
      project_utils.load_config(self.options)

    self.configs['projects/chromium'] = googleapiclient.errors.HttpError(
          httplib2.Response({'status': 500}),
          content='{"error":{"message":"retries did not help :("}}')
    with self.assertRaises(project_utils.ProjectConfigLoadError):
      project_utils.load_config(self.options)

    self.configs['projects/chromium'] = {'content': 'not really base64'}
    with self.assertRaises(project_utils.ProjectConfigLoadError):
      project_utils.load_config(self.options)

  def test_load_fetch_error_fallsback_to_cache(self):
    self.options.use_cached_config = True
    cfg1 = project_utils.load_config(self.options)
    self.configs['projects/chromium'] = Exception('hell broke loose')
    cfg2 = project_utils.load_config(self.options)
    self.assertEqual(cfg2.revision, cfg1.revision)
    self.assertEqual(cfg2._project_proto, cfg1._project_proto)

    shutil.rmtree(self.options.work_dir)  # delete cached files.
    with self.assertRaises(project_utils.ProjectConfigLoadError):
      project_utils.load_config(self.options)

  def test_load_bad_config_sneaked_through_validation(self):
    self.configs['projects/chromium'] = {
        'content': base64.b64encode('unknown: "field"'),
        'revision': 'deadbeef'}
    with self.assertRaises(project_utils.InvalidProjectConfig):
      project_utils.load_config(self.options)


class CacheLuciProjectsTest(trial_dir.TestCase):
  def setUp(self):
    super(CacheLuciProjectsTest, self).setUp()
    self._inner = mock.Mock(lambda a: None)
    self._send_email_mock = mock.patch(
        'infra_internal.services.cq.alerts._SendEmail', autospec=True).start()
    self._raiser_calls = 0
    self._squarer_calls = 0

  def tearDown(self):
    mock.patch.stopall()
    super(CacheLuciProjectsTest, self).setUp()

  class Err(Exception):
    pass

  def _raiser(self, a, **_kwargs):
    self._raiser_calls += 1
    raise self.Err(str(a))

  def _squarer(self, a, **_kwargs):
    self._squarer_calls += 1
    return a * a

  @property
  def _last_sent_email_title(self):
    self.assertTrue(self._send_email_mock.called)
    args, _kwargs = self._send_email_mock.call_args
    return args[0]

  def testNormalOperation(self):
    cacher = project_utils._config_cacher(
        self.root_dir,
        recent_seconds=0,  # Don't use cache except on failure.
        stale_warning_seconds=1e10)
    self.assertEqual(cacher(self._squarer)(3), 9)
    self.assertEqual(self._squarer_calls, 1)

    # Cache exists now, so it'll be used next time cached function fails.
    self.assertEqual(cacher(self._raiser)(3), 9)
    self.assertEqual(self._raiser_calls, 1)
    self.assertFalse(self._send_email_mock.called)

    cacher = project_utils._config_cacher(
        self.root_dir,
        recent_seconds=0,  # Don't use cache except on failure.
        stale_warning_seconds=0)  # Warn on any use after failure.
    self.assertEqual(cacher(self._raiser)(3), 9)
    self.assertEqual(self._raiser_calls, 2)
    self.assertTrue(self._send_email_mock.called)
    self.assertEqual(
        'Failed to retrieve CQ config from luci-config, '
        'but loaded from old cache.',
        self._last_sent_email_title
    )

  def testUseRecent(self):
    cacher = project_utils._config_cacher(self.root_dir, recent_seconds=1)
    # Cache is empty.
    self.assertEqual(cacher(self._squarer)(3), 9)
    self.assertEqual(self._squarer_calls, 1)
    # Cache is now recent, no new calls are made.
    self.assertEqual(cacher(self._squarer)(3), 9)
    self.assertEqual(self._squarer_calls, 1)
    # "expire" cache.
    cacher = project_utils._config_cacher(self.root_dir, recent_seconds=0)
    self.assertEqual(cacher(self._squarer)(3), 9)
    self.assertEqual(self._squarer_calls, 2)

  def testFailure(self):
    cacher = project_utils._config_cacher(self.root_dir)
    # No cache to failover to.
    with self.assertRaises(self.Err):
      cacher(self._raiser)(3)
    self.assertEqual(self._raiser_calls, 1)
    self.assertTrue(self._send_email_mock.called)
    self.assertEqual(
        'Failed to retrieve CQ config from luci-config. Cache failed too.',
        self._last_sent_email_title
    )

  def testMkCacheDir(self):
    # CACHE_DIR doesn't exist at creation, but can be created.
    cacher = project_utils._config_cacher(
        os.path.join(self.root_dir, 'not-existing-yet'))
    self.assertEqual(cacher(self._squarer)(3), 9)
    self.assertFalse(self._send_email_mock.called)

  def testFailMkCacheDir(self):
    # CACHE_DIR doesn't exist at creation and can't be created.
    def _raiseOSError(*_, **__):
      raise OSError(13, 'no permission')
    with mock.patch('os.makedirs', _raiseOSError):
      cacher = project_utils._config_cacher(
          os.path.join(self.root_dir, 'not-existing-yet'))
      self.assertEqual(cacher(self._squarer)(3), 9)
      self.assertTrue(self._send_email_mock.called)
      self.assertEqual(
          'Failed to cache luci-config result, but continuing anyway.',
        self._last_sent_email_title
      )

  def testNoArgsMixing(self):
    cacher = project_utils._config_cacher(self.root_dir)
    self.assertEqual(cacher(self._squarer)(2), 4)
    self.assertEqual(self._squarer_calls, 1)
    # Running with different args or kwargs should not use cache from above.
    with self.assertRaises(self.Err):
      cacher(self._raiser)(3)
    self.assertEqual(cacher(self._squarer)(2, but='different'), 4)
    self.assertEqual(self._squarer_calls, 2)
    # Make sure initial value is still cached.
    self.assertEqual(cacher(self._squarer)(2), 4)
    self.assertEqual(self._squarer_calls, 2)  # no new calls.


class ProjectConfigTest(unittest.TestCase):
  @staticmethod
  def one_group_textpb(
      url='https://chromium-review.example.com',
      repo='repo',
      ref=None):
    return '''
      config_groups {
        gerrit {
          url: "%s"
          projects: {
            name: "%s"
            %s
          }
        }
        verifiers {
          gerrit_cq_ability {committer_list: "project-xyz-committers"}
        }
      }
    ''' % (url, repo, ('ref_regexp: "%s"' % ref) if ref else '')

  def setUp(self):
    parts = {
      0: self.one_group_textpb(ref='refs/heads/master'),
      1: self.one_group_textpb(ref='refs/rels/.+'),
      2: self.one_group_textpb(ref='refs/[a-z]+/999'),
      3: self.one_group_textpb(repo='repo2'),
      4: self.one_group_textpb(url='https://example.com/gerrit'),
    }
    self.config = test_utils.make_config('\n'.join(parts[i] for i in xrange(5)))

  def test_get_config_match(self):
    self.assertEqual(self.config.config_groups[0], self.config.get_config_group(
        'https://chromium-review.example.com', 'repo',
        'refs/heads/master'))
    self.assertEqual(self.config.config_groups[1], self.config.get_config_group(
        'https://chromium-review.example.com', 'repo',
        'refs/rels/anything-but-999'))
    self.assertEqual(self.config.config_groups[2], self.config.get_config_group(
        'https://chromium-review.example.com', 'repo',
        'refs/notrels/999'))
    self.assertEqual(self.config.config_groups[3], self.config.get_config_group(
        'https://chromium-review.example.com', 'repo2',
        'refs/heads/master'))
    self.assertEqual(self.config.config_groups[4], self.config.get_config_group(
        'https://example.com/gerrit', 'repo', 'refs/heads/master'))

  def test_get_config_group_no_match(self):
    self.assertIsNone(self.config.get_config_group(
        'not-matching-url', 'anyrepo', 'anyref'))
    self.assertIsNone(self.config.get_config_group(
        'https://chromium-review.example.com', 'not-repo', 'anyref'))
    self.assertIsNone(self.config.get_config_group(
        'https://chromium-review.example.com', 'repo', 'refs/not/match'))

  def test_get_config_group_overlapping(self):
    with mock.patch('infra_internal.services.cq.alerts._SendEmail') as m:
      self.assertIsNone(self.config.get_config_group(
          'https://chromium-review.example.com', 'repo', 'refs/rels/999'))
    self.assertTrue(m.called)

  def test_get_config_group_overlapping_with_fallback(self):
    # refs/[a-z]+/999 is now in fallback mode.
    self.config.config_groups[2].fallback = cq_pb2.YES
    with mock.patch('infra_internal.services.cq.alerts._SendEmail') as m:
      group = self.config.get_config_group(
          'https://chromium-review.example.com', 'repo', 'refs/rels/999')
    self.assertEqual(self.config.config_groups[1], group)
    self.assertFalse(m.called)
