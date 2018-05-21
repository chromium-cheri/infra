# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from gae_libs.testcase import TestCase

from model.isolated_target import IsolatedTarget


class IsolatedTargetTest(TestCase):

  def setUp(self):
    super(IsolatedTargetTest, self).setUp()
    for pos in range(100):
      entry = IsolatedTarget.Create(
          'chromium', 'ci', 'chromium.linux', 'Linux Builder',
          'chromium.googlesource.com', 'chromium/src', 'refs/heads/master',
          'ci.chromium.org/b/80000123%d0909' % pos, 'browser_tests',
          'abcdef%dabcdef' % pos, 55000 + pos * 13)
      entry.put()

  def testFindIsolate(self):
    before = IsolatedTarget.FindIsolateBeforeCommitPosition(
        'chromium', 'ci', 'Linux Builder', 'chromium.googlesource.com',
        'chromium/src', 'refs/heads/master', 'browser_tests', 55650)
    self.assertEqual(before[0], IsolatedTarget.Get('abcdef49abcdef'))
    at = IsolatedTarget.FindIsolateAtOrAfterCommitPosition(
        'chromium', 'ci', 'Linux Builder', 'chromium.googlesource.com',
        'chromium/src', 'refs/heads/master', 'browser_tests', 55650)
    self.assertEqual(at[0], IsolatedTarget.Get('abcdef50abcdef'))
    after = IsolatedTarget.FindIsolateAtOrAfterCommitPosition(
        'chromium', 'ci', 'Linux Builder', 'chromium.googlesource.com',
        'chromium/src', 'refs/heads/master', 'browser_tests', 55655)
    self.assertEqual(after[0], IsolatedTarget.Get('abcdef51abcdef'))

  def testFindIsolateBuildbot(self):
    before = IsolatedTarget.FindIsolateBeforeCommitPositionBuildbot(
        'chromium.linux', 'Linux Builder', 'chromium.googlesource.com',
        'chromium/src', 'refs/heads/master', 'browser_tests', 55650)
    self.assertEqual(before[0], IsolatedTarget.Get('abcdef49abcdef'))
    at = IsolatedTarget.FindIsolateAtOrAfterCommitPositionBuildbot(
        'chromium.linux', 'Linux Builder', 'chromium.googlesource.com',
        'chromium/src', 'refs/heads/master', 'browser_tests', 55650)
    self.assertEqual(at[0], IsolatedTarget.Get('abcdef50abcdef'))
    after = IsolatedTarget.FindIsolateAtOrAfterCommitPositionBuildbot(
        'chromium.linux', 'Linux Builder', 'chromium.googlesource.com',
        'chromium/src', 'refs/heads/master', 'browser_tests', 55655)
    self.assertEqual(after[0], IsolatedTarget.Get('abcdef51abcdef'))
