# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import pytest

from chromeperf.engine import workflow_template

def testParseEmpty():
  workflow_template.parse_template('')  # no exception


def testParseBadInputRaises():
  with pytest.raises(workflow_template.InvalidTemplate):
    workflow_template.parse_template('bad junk input!!')


def testParseSimple():
  template = workflow_template.parse_template(
      '''
      id: 1
      name: "example name"
      description: "Example description."
      # etc.
      ''')  # no exception

  assert template.id == 1
  assert template.name == 'example name'
  assert template.description == 'Example description.'

