# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Util logics for miscellaneous uses.

It has logic to:
  * Compare 2 dict if they are equal excluding certain keys.
"""


def DictsAreEqual(dict_1, dict_2, exclude_keys=None):
  if dict_1 == dict_2:
    return True

  if dict_1 is None or dict_2 is None:
    return False

  if exclude_keys is None:
    exclude_keys = []

  for key, value in dict_1.iteritems():
    if key not in exclude_keys and (key not in dict_2 or dict_2[key] != value):
      return False

  for key, value in dict_2.iteritems():
    if key not in exclude_keys and (key not in dict_1 or dict_1[key] != value):
      return False

  return True
