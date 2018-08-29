# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb


class TestLocation(ndb.Model):
  """Represents a mapping between a test name and the path to its directory.
  """

  test_name = ndb.StringProperty(required=True)
  test_path = ndb.StringProperty(required=True)

  @classmethod
  def Get(cls, test_name):
    return cls.query(cls.test_name == test_name).fetch(limit=1)

  @classmethod
  def Create(cls, test_name, test_path):
    return cls(test_name=test_name, test_path=test_path)
