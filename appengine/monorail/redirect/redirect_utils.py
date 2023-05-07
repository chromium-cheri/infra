# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Utils for redirect."""

PROJECT_REDIRECT_MAP = {}


def GetRedirectURL(project_name):
  return PROJECT_REDIRECT_MAP.get(project_name, None)

def GetIntParam(request, query_param_name, default_value=None):
  value = request.values.get(query_param_name)
  if value is None or value == '':
    return default_value
  try:
    return int(value)
  except (TypeError, ValueError):
    # Pass to monorail for error handling.
    return None
  