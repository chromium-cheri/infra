# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Unit tests for fixing chroot paths."""

import os

from chromite.lib import cros_test_lib
from lib import path_handler


class TestingTempCwd:
  """Temporary change current directory."""

  def __init__(self, new_cwd: str = "/tmp"):
    assert os.path.isabs(
        new_cwd), f"Must be used with absolute paths, got: {new_cwd}"
    self.origin_cwd = os.getcwd()
    self.new_cwd = new_cwd

  def __enter__(self) -> "TestingTempCwd":
    os.chdir(self.new_cwd)
    return self

  def __exit__(self, tp, value, traceback) -> None:
    os.chdir(self.origin_cwd)

  def get(self) -> str:
    return self.new_cwd


class MovePathTest(cros_test_lib.TestCase):
  """Tests |path_handler.MovePath| function."""

  def testRaisesErrorWhenPathDoesNotMatchFromDir(self):
    with self.assertRaises(ValueError) as e:
      path_handler.MovePath("some/path", "/from/dir", "/to/dir")
    self.assertStartsWith(str(e.exception), "Path is not in dir")

  def testMovesAbsolutePath(self):
    moved_path = path_handler.MovePath("/from/dir/some/path", "/from/dir",
                                       "/to/dir")
    self.assertEqual(moved_path, "/to/dir/some/path")

  def testMovesRelativePath(self):
    with TestingTempCwd() as temp_cwd:
      moved_path = path_handler.MovePath("from/dir/some/path", "from/dir",
                                         "to/dir")
      self.assertEqual(moved_path,
                       os.path.join(temp_cwd.get(), "to/dir/some/path"))
