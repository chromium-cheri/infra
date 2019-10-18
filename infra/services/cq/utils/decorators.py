# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import functools
import logging
import time


# Copied from
# https://chromium.googlesource.com/infra/infra/+/3133699fe9c21e9b1b2ea9a3f1412ca80075a756/infra/libs/decorators/decorators.py
class exponential_retry(object):
  """Decorator which retries the function if an exception is encountered."""

  def __init__(self, tries=5, delay=1.0):
    self.tries = max(1, tries)
    self.delay = max(0, delay)

  def __call__(self, f):
    @functools.wraps(f)
    def wrapper(*args, **kwargs):  # pragma: no cover
      retry_delay = self.delay
      for i in xrange(self.tries):
        try:
          return f(*args, **kwargs)
        except Exception:
          if (i+1) >= self.tries:
            raise
          logging.exception('Exception encountered, retrying in %.1f second(s)',
                            retry_delay)
          time.sleep(retry_delay)
          retry_delay *= 2
    return wrapper


# Copied from
# https://chromium.googlesource.com/infra/luci/recipes-py/+/a42dce4e0b0db8bd6b7688030e723197919306db/recipe_engine/internal/class_util.py
def cached_property(getter):
  """A very basic @property-style decorator for read-only cached properties.
  The result of the first successful call to `getter` will be cached on `self`
  with the key _cached_property_{getter.__name__}.
  """
  key = '_cached_property_%s' % (getter.__name__,)
  @property
  def _inner(self):
    if not hasattr(self, key):
      # object.__setattr__ is needed to cheat attr.s' freeze. This is the
      # documented way to work around the lack of fine-grained immutability.
      object.__setattr__(self, key, getter(self))
    return getattr(self, key)
  return _inner
