# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Utilities for translating between entity-specifics and dtos for waterfall."""

from model.wf_suspected_cl import WfSuspectedCL
from services.parameters import CulpritKeyAndResponsibleFailuresDict


def GetWfSuspectedClKeysFromCLInfo(cl_info):
  """Get a dict of urlsafe keys object from result of GetCLInfo."""
  cl_keys = {}
  for revision, info in cl_info.iteritems():
    culprit = WfSuspectedCL.Get(info['repo_name'], info['revision'])
    if not culprit:
      continue
    cl_keys[revision] = {
        'key': culprit.key.urlsafe(),
        'failures': info.get('failures') or {}
    }
  return CulpritKeyAndResponsibleFailuresDict.FromSerializable(cl_keys)
