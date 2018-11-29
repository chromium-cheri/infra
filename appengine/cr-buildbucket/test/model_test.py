# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime

from testing_utils import testing

from proto import common_pb2
import model
import v2


class BuildTest(testing.AppengineTestCase):

  def test_regenerate_lease_key(self):
    build = model.Build(bucket_id='chromium/try')
    build.put()
    orig_lease_key = 0
    build.regenerate_lease_key()
    self.assertNotEqual(build.lease_key, orig_lease_key)

  def test_put_with_bad_tags(self):
    build = model.Build(bucket_id='chromium/try', tags=['x'])
    with self.assertRaises(AssertionError):
      build.put()

  def test_create_build_id_generates_monotonically_decreasing_ids(self):
    now = datetime.datetime(2015, 2, 24)
    ids = []
    for i in xrange(1000):
      now += datetime.timedelta(seconds=i)
      ids.extend(model.create_build_ids(now, 5))
    self.assertEqual(ids, sorted(ids, reverse=True))

  def test_build_id_range(self):
    time_low = datetime.datetime(2015, 1, 1)
    time_high = time_low + datetime.timedelta(seconds=10)
    id_low, id_high = model.build_id_range(time_low, time_high)
    unit = model._TIME_RESOLUTION

    ones = (1 << model._BUILD_ID_SUFFIX_LEN) - 1
    for suffix in (0, ones):

      def in_range(t):
        build_id = model._id_time_segment(t) | suffix
        return id_low <= build_id < id_high

      self.assertFalse(in_range(time_low - unit))
      self.assertTrue(in_range(time_low))
      self.assertTrue(in_range(time_low + unit))

      self.assertTrue(in_range(time_high - unit))
      self.assertFalse(in_range(time_high))
      self.assertFalse(in_range(time_high + unit))


class BuildDetailProtoStorageTest(testing.AppengineTestCase):

  output_commit = model.BuildDetailProtoStorage(
      'OutputCommit', common_pb2.GitilesCommit
  )

  def test_get_none(self):
    self.assertIsNone(self.output_commit.get_async(1).get_result())

  def test_put_get(self):
    commit = common_pb2.GitilesCommit(id='deadbeef')
    self.output_commit.put_async(1, commit).get_result()
    self.assertEqual(self.output_commit.get_async(1).get_result(), commit)

  def test_put_none(self):
    self.output_commit.put_async(1, common_pb2.GitilesCommit()).get_result()
    self.output_commit.put_async(1, None).get_result()
    self.assertIsNone(self.output_commit.get_async(1).get_result())

  def test_get_multi_async(self):
    self.output_commit.put_async(
        1,
        common_pb2.GitilesCommit(id='1'),
    ).get_result()

    self.output_commit.put_async(
        2,
        common_pb2.GitilesCommit(id='2'),
    ).get_result()

    expected = [
        common_pb2.GitilesCommit(id='1'),
        common_pb2.GitilesCommit(id='2'),
        None,
    ]
    actual = [
        f.get_result() for f in self.output_commit.get_multi_async([1, 2, 3])
    ]
    self.assertEqual(actual, expected)
