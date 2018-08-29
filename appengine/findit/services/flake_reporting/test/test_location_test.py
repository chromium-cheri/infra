# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import json
import logging
import mock
from StringIO import StringIO

import cloudstorage as gcs

from waterfall.test import wf_testcase

from model.test_location import TestLocation
from services import ci_failure
from services import swarmed_test_util
from services.flake_reporting import test_location


class TestLocationTest(wf_testcase.WaterfallTestCase):

  @mock.patch.object(swarmed_test_util, 'GetTestLocation')
  @mock.patch.object(ci_failure, 'GetStepMetadata')
  @mock.patch.object(test_location, '_GetComponentAndTeamMapping')
  def testGetComponentAndTeamNew(self, _mock_component, mock_metadata,
                                 mock_test_location):

    flake = mock.Mock()
    flake.step_name = 'some step'
    flake.test_name = 'SomeTest'
    flake.build_configuration.legacy_master_name = 'some.master'
    flake.build_configuration.luci_builder = 'Some Builder (dbg)'
    flake.build_configuration.legacy_build_number = 42

    location = mock.Mock()
    location.file = '../../some/fake/path/abc.cc'

    mock_metadata.return_value = {'swarm_task_ids': ['mock_swarm_id']}
    mock_test_location.return_value = location

    _component, _team = test_location.GetComponentAndTeamForFlakeOccurrence(
        flake)

    self.assertEqual(
        mock.call('some.master', 'Some Builder (dbg)', 42, 'some step'),
        mock_metadata.call_args)
    self.assertEqual(
        mock.call('mock_swarm_id', 'SomeTest'), mock_test_location.call_args)
    self.assertEqual('some/fake/path',
                     TestLocation.Get('SomeTest')[0].test_path)

  @mock.patch.object(swarmed_test_util, 'GetTestLocation')
  @mock.patch.object(ci_failure, 'GetStepMetadata')
  @mock.patch.object(test_location, '_GetComponentAndTeamMapping')
  def testGetComponentAndTeamExisting(self, _mock_component, mock_metadata,
                                      mock_test_location):

    flake = mock.Mock()
    flake.step_name = 'some step'
    flake.test_name = 'SomeOtherTest'
    flake.build_configuration.legacy_master_name = 'some.master'
    flake.build_configuration.luci_builder = 'Some Builder (dbg)'
    flake.build_configuration.legacy_build_number = 42

    location = mock.Mock()
    location.file = '../../some/other/fake/path/abc.cc'
    normalized_path = 'some/other/fake/path'

    TestLocation.Create(flake.test_name, normalized_path).put()

    _component, _team = test_location.GetComponentAndTeamForFlakeOccurrence(
        flake)

    self.assertIsNone(mock_metadata.call_args)
    self.assertIsNone(mock_test_location.call_args)
    self.assertEqual(normalized_path,
                     TestLocation.Get('SomeOtherTest')[0].test_path)

  @mock.patch.object(logging, 'error')
  @mock.patch.object(swarmed_test_util, 'GetTestLocation')
  @mock.patch.object(ci_failure, 'GetStepMetadata')
  @mock.patch.object(test_location, '_GetComponentAndTeamMapping')
  def testGetComponentAndTeamFailure(self, _mock_component, mock_metadata,
                                     mock_test_location, mock_error):

    flake = mock.Mock()
    flake.step_name = 'some step'
    flake.test_name = 'SomeTest'
    flake.build_configuration.legacy_master_name = 'some.master'
    flake.build_configuration.luci_builder = 'Some Builder (dbg)'
    flake.build_configuration.legacy_build_number = 42

    location = mock.Mock()
    location.file = '../../some/fake/path/abc.cc'

    mock_metadata.return_value = {'swarm_task_ids': ['mock_swarm_id']}
    mock_test_location.return_value = None

    component, team = test_location.GetComponentAndTeamForFlakeOccurrence(flake)

    self.assertEqual('Unknown', component)
    self.assertEqual('Unknown', team)
    self.assertEqual(1, mock_error.call_count)
    self.assertEqual(
        mock.call('some.master', 'Some Builder (dbg)', 42, 'some step'),
        mock_metadata.call_args)
    self.assertEqual(
        mock.call('mock_swarm_id', 'SomeTest'), mock_test_location.call_args)
    self.assertEqual(0, len(TestLocation.Get('SomeTest')))

  @mock.patch.object(gcs, 'open')
  def testGetMapping(self, mock_gcs):
    dummy_mapping = {
        'dir-to-component': {
            'some/fake/path': 'Fake > Component',
            'some/other/fake/path': 'Teamless > Component'
        },
        'component-to-team': {
            'Fake > Component': 'fake@team.org'
        }
    }
    mock_gcs.return_value = StringIO(json.dumps(dummy_mapping))
    mapping = test_location._GetComponentAndTeamMapping()
    self.assertEqual(dummy_mapping, mapping)
    _another_copy = test_location._GetComponentAndTeamMapping()
    # Caching should make it so that we only call gcs once.
    self.assertEqual(1, mock_gcs.call_count)

    component, team = test_location._GetComponentAndTeamForPath(
        '../some/fake/path/abc.c')
    self.assertEqual(component, 'Fake > Component')
    self.assertEqual(team, 'fake@team.org')

    component, team = test_location._GetComponentAndTeamForPath(
        '../some/other/fake/path/x.mm')
    self.assertEqual(component, 'Teamless > Component')
    self.assertEqual(team, 'Unknown')

    component, team = test_location._GetComponentAndTeamForPath(
        '../some/unknown/fake/path/d.cc')
    self.assertEqual(component, 'Unknown')
    self.assertEqual(team, 'Unknown')
