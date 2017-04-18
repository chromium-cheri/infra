# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import contextlib
import datetime
import logging
import os
import shutil


PKG_DIR = os.path.abspath(os.path.dirname(__file__))
RESOURCES_DIR = os.path.join(PKG_DIR, 'resources')


LOGGER = logging.getLogger('wheelbuild')


def ensure_directory(*parts):
  name = os.path.join(*parts)
  if not os.path.exists(name):
    os.makedirs(name)
  return name


def removeall(path):
  if os.path.isfile(path):
    os.remove(path)
  else:
    shutil.rmtree(path)


def resource_path(name):
  return os.path.join(RESOURCES_DIR, name)


def resource_install(name, dest_dir):
  dest = os.path.join(dest_dir, name)
  shutil.copyfile(resource_path(name), dest)
  return dest


class Timer(object):

  def __init__(self):
    self._start_time = datetime.datetime.now()
    self._end_time = None

  def stop(self):
    if not self._end_time:
      self._end_time = datetime.datetime.now()

  @property
  def delta(self):
    assert self._end_time, 'Timer is still running!'
    return self._end_time - self._start_time

  @classmethod
  @contextlib.contextmanager
  def run(cls):
    t = cls()
    try:
      yield t
    finally:
      t.stop()
