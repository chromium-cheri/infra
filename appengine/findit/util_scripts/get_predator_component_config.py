#!/usr/bin/env python
# Copyright (c) 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Prepare the component classifier config in Predator config page from
COMPONENT in OWNERS files and previous predator mappings.

Existing mapping files are saved in chromium-owners storage.
"""

from collections import defaultdict
import json
import urllib2


OWNERS_MAPPING_URL = \
  'https://storage.googleapis.com/chromium-owners/component_map.json'
PREDATOR_MAPPING_URL = \
  'https://storage.googleapis.com/chromium-owners/predator_config_v0.json'


def GetComponentClassifierConfig(owner_mapping_url=OWNERS_MAPPING_URL,
                                 predator_mapping_url=PREDATOR_MAPPING_URL):
  """Get component mapping information from owners files and convert in
  Predator input format.

  The main purpose is to get the latest component/team information from
  OWNERS files and convert into predator mapping input format.

  Args:
    url: url link to the latest component_map from OWNERS files

  Returns:
    a dict of {'paht_function_component': path_function_component_team}
    path_function_component_team is a dict in the form {
      'component': component name
      'function': the function pattern
      'dirs': a list of directories maps to this component
      'team': the team owns this component}
  """
  component_dict = defaultdict(dict)
  # Mappings from OWNERS files
  owner_mappings = {}
  try:
    owner_mappings = json.load(urllib2.urlopen(owner_mapping_url))
  except Exception:
    print "Invalid URL"
    raise

  for dir_name, component in owner_mappings['dir-to-component'].items():
    if not component_dict[component].get('component', None):
      component_dict[component]['component'] = component
      component_dict[component]['dirs'] = []
      if owner_mappings['component-to-team'].get(component):
        component_dict[component]['team'] = (
            owner_mappings['component-to-team'].get(component))

    component_dict[component]['dirs'].append("src/" + dir_name)

  # Mappings manually collected for Predator in the Past
  predator_mappings = {}
  try:
    predator_mappings = json.load(urllib2.urlopen(predator_mapping_url))
  except Exception:
    print "No old mappings"
    raise

  for path_function_component in predator_mappings['path_function_component']:
    for file_component in path_function_component[2].split('\n'):
      if not component_dict[file_component].get(file_component, None):
        component_dict[file_component]['component'] = file_component
        component_dict[file_component]['dirs'] = []
        if owner_mappings['component-to-team'].get(file_component):
          component_dict[file_component]['team'] = (
              owner_mappings['component-to-team'].get(file_component))

      component_dict[file_component]['dirs'].append(path_function_component[0])
      if path_function_component[1]:
        component_dict[file_component]['function'] = path_function_component[1]

  component_classifier_config = {'component_info':
                                 component_dict.values()}
  return component_classifier_config
