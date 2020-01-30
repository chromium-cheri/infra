# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

from __future__ import print_function
from __future__ import division
from __future__ import absolute_import

import logging
from api import resource_name_converter as rnc
from api.v1.api_proto import feature_objects_pb2


def ConvertHotlist(hotlist):
  """Convert a protorpc Hotlist into a protoc Hotlist."""
  hotlist_resource_name = rnc.ConvertHotlistName(hotlist)
  owner_resource_name = rnc.ConvertUserNames([hotlist.owner_id])[0]
  editor_resource_names = rnc.ConvertUserNames(hotlist.editor_ids)
  default_columns  = [issue_objects_pb2.IssueListColumn(column=col)
                      for col in hotlist.default_col_spec.split()]
  api_hotlist = features_objects_pb2.Hotlist(
      name=hotlist_resource_name,
      display_name=hotlist.name,
      owner=owner_resource_name,
      editors=editor_resource_names,
      summary=hotlist.summary,
      description=hotlist.description,
      default_columns=default_columns)
  if not hotlist.is_private:
    api_hotlist.hotlist_privacy = features_objects_pb2.HotlistPrivacy.PUBLIC
  return converted_hotlist
