# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb

from findit_v2.model.gitiles_commit import Culprit


class AtomFailure(ndb.Model):
  """Base Class for an atom failure.

  Atom failure means failures that cannot be further divided.
  - In compile failure atom failure is a failed compile target.
  - In test failure atom failure is a failed test.

  Atom failures in the same build have the same parent.
  """

  # Full step name.
  step_ui_name = ndb.StringProperty()

  # Name of the atom failure.
  # For compile failures, this is the failed target name.
  # For test failures, this is the failed test name.
  name = ndb.StringProperty(required=True)

  # Id of the build in which this atom failure occurred the first time in
  # a sequence of consecutive failed builds.
  # For example, if a test passed in build 100, and failed in builds 101 - 105,
  # then for atom failures of builds 101 - 105, their first_failed_build_id
  # will all be id of build 101.
  # First_failed_build_id can also be used to find the analysis on the
  # failure: analysis only runs for the first time failures, so using the
  # first_failed_build_id can get to the analysis.
  first_failed_build_id = ndb.StringProperty()

  # Id of the first build forming the group.
  # Whether or how to group failures defer from project to project.
  # So this value could be empty.
  failure_group_build_id = ndb.StringProperty()

  # Key to the culprit commit found by rerun based analysis.
  # There should be only one culprit for each failure.
  culprit_commit_key = ndb.KeyProperty(Culprit)
  # Key to the suspected commit found by heuristic analysis.
  # There could be multiple suspects found for each failure.
  suspect_commit_key = ndb.KeyProperty(Culprit, repeated=True)

  @classmethod
  def Create(cls, failed_build_key, step_ui_name, name):  # pragma:no cover
    return cls(step_ui_name=step_ui_name, parent=failed_build_key, name=name)
