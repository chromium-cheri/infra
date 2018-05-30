# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb
from google.appengine.ext.ndb import msgprop

from protorpc import messages


class Project(messages.Enum):
  """Enumerates different projects."""
  CHROMIUM = 1
  ANGLE = 2


def ProjectFromCqName(cq_name):
  """Gets the project given a cq name."""
  if cq_name == 'chromium/chromium/src':
    return Project.CHROMIUM
  elif cq_name == 'chromium/angle/angle':
    return Project.ANGLE
  else:
    assert False, 'Unsupported cq name: %s' % cq_name


class Flake(ndb.Model):
  """Parent flake model which different flake occurrences are grouped under."""

  # Used in conjunction to identify a flaky test.
  project = msgprop.EnumProperty(Project, indexed=True, required=True)
  step_name = ndb.StringProperty(indexed=True, required=True)
  test_name = ndb.StringProperty(indexed=True, required=True)

  @staticmethod
  def GetId(project, step_name, test_name):
    return '%s/%s/%s' % (project, step_name, test_name)

  @staticmethod
  def Get(project, step_name, test_name):
    """Gets a flake for step/test if it exists."""
    flake_key = ndb.Key(Flake, Flake.GetId(project, step_name, test_name))
    return flake_key.get()

  @staticmethod
  def Create(project, step_name, test_name):
    """Creates a Flake for a flaky test."""
    flake_id = Flake.GetId(project, step_name, test_name)
    return Flake(
        project=project, step_name=step_name, test_name=test_name, id=flake_id)
