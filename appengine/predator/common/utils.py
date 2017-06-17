# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import functools


def Cache(func):
  """Decorator to cache the result of a function or method.

  Note that this will cache the first value returned and always return that
  value subsequently. As such this is only suitable for functions/methods that
  are expected to return the same value every time.

  Args:
    func (callable): The function/method to be decorated.
  Returns:
    A new callable which is the same as ``func`` but that caches its return
    value.
  """
  cache = []

  @functools.wraps(func)
  def CachedFunc(*args, **kwargs):
    if not cache:
      ret = func(*args, **kwargs)
      cache.append(ret)
    return cache[0]

  return CachedFunc
