# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.protobuf import text_format


from chromeperf.engine import workflow_template_pb2


class InvalidTemplate(Exception):
  pass


def parse_template(textproto: str) -> workflow_template_pb2.WorkflowTemplate:
  """Parse a workflow template definition (in textproto format)."""
  result = workflow_template_pb2.WorkflowTemplate()
  try:
    text_format.Parse(textproto, result)
  except text_format.ParseError as e:
    raise InvalidTemplate('Unparseable textproto: ' + str(e))
  return result

