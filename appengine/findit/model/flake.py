# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb

from protorpc import messages


class ProjectName(messages.Enum):
  """Enumerates the names of different projects."""
  CHROMIUM = 100
  ANGLE = 200


def ProjectNameFromCqName(cq_name):
  """Gets the enum flake type for a string."""
  if ''

class Flake(ndb.Model):
  """Parent model which different flake occurrences are grouped under."""

  # Used in conjunction to identify the test.
  step_name = ndb.StringProperty(indexed=True, required=True)
  test_name = ndb.StringProperty(indexed=True, required=True)
  project_name = ndb.StringProperty(indexed=True, required=True)


  @staticmethod
  def GetId(step_name, test_name):
    return '{}/{}'.format(step_name, test_name)

  @staticmethod
  def Get(step_name, test_name):
    """Get a flake for step/test if it exists."""
    flake_key = ndb.Key(Flake, Flake.GetId(step_name, test_name))
    return flake_key.get()

  @staticmethod
  def Create(step_name, test_name, flake_issue=None, cq_name=None):
    """Create a flake for step/test and any other kwargs."""
    flake_id = Flake.GetId(step_name, test_name)
    return Flake(step_name=step_name, test_name=test_name,
                 flake_issue=flake_issue, cq_name=cq_name, id=flake_id)