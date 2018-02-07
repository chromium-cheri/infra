# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""This module is for actions on identified culprits for test failure.

It provides functions to:
  * Determine culprits that Findit should auto-revert.
"""

from services.parameters import ListOfCLKeys

def GetCulpritsShouldBeAutoReverted(parameters):
  """Gets culprits that should be auto reverted.

  Currently only auto_revert culprits which are also suspects from heuristic.
  """
  culprits = parameters.culprits
  heuristic_cls = parameters.heuristic_cls
  can_revert_culprits = ListOfCLKeys()
  for culprit in culprits.values():
    if culprit in heuristic_cls:
      can_revert_culprits.append(culprit)

  return can_revert_culprits