# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime

from google.appengine.ext import ndb

from findit_v2.model.compile_failure import CompileFailure
from findit_v2.model.compile_failure import CompileFailureAnalysis
from findit_v2.model.compile_failure import CompileFailureGroup
from findit_v2.model.luci_build import LuciFailedBuild
from findit_v2.services.failure_type import StepTypeEnum
from waterfall.test import wf_testcase


class CompileFailureTest(wf_testcase.WaterfallTestCase):

  def setUp(self):
    super(CompileFailureTest, self).setUp()
    self.build_id = 9876543210
    self.failed_targets = [
        ('target1.o', 'CXX'),
        ('target2.o', 'ACTION'),
    ]
    build = LuciFailedBuild.Create(
        'chromium', 'ci', 'Linux Builder', self.build_id, 12345,
        'chromium.googlesource.com', 'chromium/src', 'refs/heads/master',
        'git_hash', 65450, datetime(2019, 3, 28), datetime(2019, 3, 28, 0, 1),
        datetime(2019, 3, 28, 1), StepTypeEnum.COMPILE, 'findit_variables')
    build.put()

    self.target_entities = []
    for failed_target, rule in self.failed_targets:
      target = CompileFailure.Create(build.key, 'compile', failed_target, rule)
      target.put()
      self.target_entities.append(target)

  def testCompileFailure(self):
    build_key = ndb.Key('LuciFailedBuild', self.build_id)
    failures_in_build = CompileFailure.query(ancestor=build_key).fetch()
    self.assertEqual(2, len(failures_in_build))
    self.assertItemsEqual(['target1.o', 'target2.o'],
                          [f.name for f in failures_in_build])

  def testCompileFailureGroup(self):

    CompileFailureGroup.Create('chromium', 'ci', self.build_id,
                               'chromium.googlesource.com', 'chromium/src',
                               'refs/heads/master', 'last_pass_git_hash', 65432,
                               'first_failure_git_hash', 65450,
                               [te.key for te in self.target_entities]).put()

    group = CompileFailureGroup.get_by_id(self.build_id)
    self.assertItemsEqual(['target1.o', 'target2.o'], group.failed_targets)

  def testCompileFailureAnalysis(self):
    CompileFailureAnalysis.Create(
        'chromium', 'ci', 'Linux Builder', self.build_id,
        'chromium.googlesource.com', 'chromium/src', 'refs/heads/master',
        'last_pass_git_hash', 65432, 'first_failure_git_hash', 65450,
        'findit_variables', [te.key for te in self.target_entities]).put()

    analysis = CompileFailureAnalysis.get_by_id(self.build_id)
    self.assertIsNotNone(analysis)
