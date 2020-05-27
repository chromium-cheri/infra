# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os
import pickle

import config


class _Cache:
  def __init__(self):
    self._cache = {}
    if not os.path.isdir(config.cache_dir):
      os.makedirs(config.cache_dir)

  def _get_from_disk(self, name, default):
    cache = os.path.join(config.cache_dir, name)
    if not os.path.isfile(cache):
      return default
    with open(cache, 'rb') as f:
      return pickle.load(f)

  def get(self, name, default=None):
    if name not in self._cache:
      self._cache[name] = self._get_from_disk(name, default)
    return self._cache[name]

  def _write_to_disk(self, name, value):
    cache = os.path.join(config.cache_dir, name)
    with open(cache, 'wb') as f:
      pickle.dump(value, f)

  def set(self, name, value):
    self._cache[name] = value
    self._write_to_disk(name, value)


Cache = _Cache()
