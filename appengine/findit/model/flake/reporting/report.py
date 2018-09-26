# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb

from model.flake.flake import Flake


class FlakinessReport(ndb.Model):
  """A weekly report on flakiness occurrences"""

  run_time = ndb.DateTimeProperty(auto_now_add=True)
  week_number = ndb.IntegerProperty(required=True)
  year = ndb.IntegerProperty(required=True)

  occurrence_count = ndb.IntegerProperty()
  test_count = ndb.IntegerProperty()
  cl_count = ndb.IntegerProperty()

  @staticmethod
  def _MakeId(week_number, year):
    # Compose a string like '2018-W02' to use as id for the report.
    return '%d-W%02d' % (year, week_number)

  @classmethod
  def Create(cls, week_number, year):
    return cls(
        id=cls._MakeId(week_number, year), week_number=week_number, year=year)

  @classmethod
  def Get(cls, week_number, year):
    return ndb.Key(cls, cls._MakeId(week_number, year)).get()


class ComponentFlakinessReport(ndb.Model):
  """Entry for a given component"""

  occurrence_count = ndb.IntegerProperty()
  test_count = ndb.IntegerProperty()
  cl_count = ndb.IntegerProperty()

  @classmethod
  def Create(cls, report_key, component):
    return cls(parent=report_key, id=component)

  @classmethod
  def Get(cls, report_key, component):
    key = ndb.Key(report_key.kind(), report_key.id(), cls, component)
    return key.get()


class ComponentTestFlakinessReport(ndb.Model):
  """Report entry for a given component/test combination"""
  # These are part of the id, but added as single field for ease of access,
  # querying.
  component = ndb.StringProperty(required=True)
  test = ndb.StringProperty()

  occurrence_count = ndb.IntegerProperty()
  cl_count = ndb.IntegerProperty()

  @staticmethod
  def _MakeId(component, test):
    return '%s-%s' % (component, test)

  @classmethod
  def Create(cls, report_key, component, test):
    new = cls(parent=report_key, id=cls._MakeId(component, test))
    new.component = component
    new.test = test
    return new

  @classmethod
  def Get(cls, report_key, component, test):
    key = ndb.Key(report_key.kind(), report_key.id(), cls,
                  cls._MakeId(component, test))
    return key.get()
