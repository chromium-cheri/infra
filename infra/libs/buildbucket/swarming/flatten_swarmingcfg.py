# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Code to flatten a swarming config, specifically the buildbucket builders.

There are several features in the proto that can be used to reduce code
verbosity:
  * builder defaults
  * builder mixins
  * recipe properties (instead of properties_j)

This code exercises those features and produces a flattened config proto.
"""

import collections
import json

## Public API.


def read_properties(recipe):
  """Parses build properties from the recipe message.

  Expects the message to be valid.
  """
  result = dict(p.split(':', 1) for p in recipe.properties)
  for p in recipe.properties_j:
    k, v = p.split(':', 1)
    parsed = json.loads(v)
    result[k] = parsed
  return result


def parse_dimension(string):
  """Parses a dimension string to a tuple (key, value, expiration_secs)."""
  key, value = string.split(':', 1)
  expiration_secs = 0
  try:
    expiration_secs = int(key)
  except ValueError:
    pass
  else:
    key, value = value.split(':', 1)
  return key, value, expiration_secs


def parse_dimensions(strings):
  """Parses dimension strings to a dict {key: {(value, expiration_secs)}}."""
  out = collections.defaultdict(set)
  for s in strings:
    key, value, expiration_secs = parse_dimension(s)
    out[key].add((value, expiration_secs))
  return out


def format_dimension(key, value, expiration_secs):
  """Formats a dimension to a string. Opposite of parse_dimension."""
  if expiration_secs:
    return '%d:%s:%s' % (expiration_secs, key, value)
  return '%s:%s' % (key, value)


def format_dimensions(dictionary):
  """Formats a dictionary of dimensions to a list of strings.

  Opposite of parse_dimensions.
  """
  out = []
  for key, entries in dictionary.iteritems():
    for value, expiration_secs in entries:
      out.append(format_dimension(key, value, expiration_secs))
  out.sort()
  return out
