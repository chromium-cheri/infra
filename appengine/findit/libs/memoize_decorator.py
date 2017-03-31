# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Provides decorators for memoizing functions with memcache."""

import cPickle as pickle
import logging

from google.appengine.api import memcache


_ESCAPED_NONE = 'Thi$$tringRepre$ent$None'


def _escape_None(val):
  # Replace None with a constant that can be stored in memcache.
  if val is None:
    return _ESCAPED_NONE
  return val


def _unescape_None(val):
  # Reverse the above function.
  if val == _ESCAPED_NONE:
    return None
  return val


def memoized(ttl=5*60, namespace='memoize-default'):
  """Decorator to memoize a function.

  The result of the function must be pickle-able to less than 1MB. Also,
  the arguments to the decorated function must be serializable. If either
  condition is unmet, this decorator will transparently execute the function
  without memoizing it.

  Args:
    ttl(int): How many seconds to cache the result for each invocation for,
              defaults to 5 minutes.
    namespace(str): Optional string to use as a namespace in memcache.
  """
  def memoize(func):
    def func_wrapper(*args, **kwargs):
      # Args and kwargs must be serializable, since the key to memcache works
      # best as a string. (In python if the string is over 250 bytes it is
      # automatically hashed.)
      try:
        key = pickle.dumps({
            'func_name': func.__name__,
            'args': args,
            'kwargs': kwargs,
        })
      except TypeError, e:
        # If we can't serialize, we can't memoize
        logging.warning(
            'Failed to memoize %s due to non-serializable (kw)args.' %
            func.__name__)
        return func(*args, **kwargs)
      stored_val = memcache.get(key, namespace=namespace)
      if stored_val is None:
        return_val = func(*args, **kwargs)
        try:
          memcache.add(key, _escape_None(return_val), time=ttl,
                       namespace=namespace)
        except Exception, e:
          # If the return value is non pickle-able or some memcache exception.
          logging.warning(
              'Failed to memoize %s due to %s' % (func.__name__, e.message))
        finally:
          return return_val  # pylint: disable=lost-exception
      else:
        logging.warning(
            'Returning cached result to  %s as it was run with the same '
            'arguments less than %d seconds ago' % (func.__name__, ttl))
        return _unescape_None(stored_val)
    return func_wrapper
  return memoize
