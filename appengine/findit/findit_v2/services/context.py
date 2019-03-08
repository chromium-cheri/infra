# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from libs.structured_object import StructuredObject


class Context(StructuredObject):
  """This class defines the context within which an analysis is run.

  Currently, its main goal is to scope the analysis/data for a specific project
  so that Findit can be more general to support multiple projects.
  """

  luci_project_name = basestring

  gitiles_host = basestring

  gitiles_project = basestring

  gitiles_ref = basestring

  gitiles_id = basestring
