# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""This module is to save structured pipeline inputs and outputs."""

import json
import logging

from libs.structured_object import StructuredObject


class BuildKey(StructuredObject):
  """Key to a build, an analysis or a try job."""
  master_name = unicode
  builder_name = unicode
  build_number = int


class CLKey(StructuredObject):
  """Key to a CL."""
  repo_name = unicode
  revision = unicode


class CreateRevertCLPipelineInput(StructuredObject):
  """Input for CreateRevertCLPipeline."""
  cl_key = CLKey
  build_id = unicode


class SubmitRevertCLPipelineInput(StructuredObject):
  """Input for SubmitRevertCLPipeline."""
  cl_key = CLKey
  revert_status = int


class SendNotificationToIrcPipelineInput(StructuredObject):
  """Input for SendNotificationToIrcPipeline."""
  cl_key = CLKey
  revert_status = int
  submitted = bool


class SendNotificationForCulpritPipelineInput(StructuredObject):
  cl_key = CLKey
  force_notify = bool
  revert_status = int


class RevertAndNotifyCulpritPipelineInput(StructuredObject):
  """Input for RevertAndNotifyCompileCulpritPipeline and
     RevertAndNotifyTestCulpritPipeline."""
  build_key = BuildKey
  culprits = dict  # A dict of CL_Key objects.
  heuristic_cls = list  # A list of CL_Key objects.

  @classmethod
  def FromDict(cls, data):
    instance = super(RevertAndNotifyCulpritPipelineInput, cls).FromDict(data)
    for key, value in instance.culprits.iteritems():
      try:
        cl_key = CLKey.FromDict(value)
      except Exception:
        logging.error(
            '%s cannot be converted to CLKey object.' % json.dumps(value))
        return None
      instance.culprits[key] = cl_key

    for i in xrange(len(instance.heuristic_cls)):
      value = instance.heuristic_cls[i]
      try:
        cl_key = CLKey.FromDict(value)
      except Exception:
        logging.error(
            '%s cannot be converted to CLKey object.' % json.dumps(value))
        return None
      instance.heuristic_cls[i] = cl_key

    return instance