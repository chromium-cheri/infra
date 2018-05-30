# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from gae_libs.testcase import TestCase
from model.flake.detection.flake import Flake
from model.flake.detection.flake import Project
from model.flake.detection.flake import ProjectFromCqName


class FlakeTest(TestCase):

  # Tests the mapping between cq names and projects.
  def testCqNameToProject(self):
    self.assertEqual(Project.CHROMIUM,
                     ProjectFromCqName('chromium/chromium/src'))
    self.assertEqual(Project.ANGLE, ProjectFromCqName('chromium/angle/angle'))

  # Tests the |GetId| method works properly.
  def testGetId(self):
    project = Project.CHROMIUM
    step_name = 'step'
    test_name = 'test'
    self.assertEqual('CHROMIUM/step/test',
                     Flake.GetId(project, step_name, test_name))

  # Tests the |Get| method works properly.
  def testGet(self):
    project = Project.CHROMIUM
    step_name = 'step'
    test_name = 'test'
    flake_id = 'CHROMIUM/step/test'

    flake = Flake(
        project=project, step_name=step_name, test_name=test_name, id=flake_id)
    flake.put()
    self.assertEqual(flake, Flake.Get(project, step_name, test_name))

  # Tests the |Create| method works properly.
  def testCreate(self):
    project = Project.CHROMIUM
    step_name = 'step'
    test_name = 'test'

    flake = Flake.Create(project, step_name, test_name)
    flake.put()

    flakes = Flake.query(Flake.step_name == step_name,
                         Flake.test_name == test_name).fetch()
    self.assertEqual(1, len(flakes))
    self.assertEqual(flake, flakes[0])
