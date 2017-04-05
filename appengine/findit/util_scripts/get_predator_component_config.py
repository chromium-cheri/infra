# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Prepare the component classifier config in Predator config page from
COMPONENT in OWNERS files and previous predator mappings.

Existing mapping files are saved in chromium-owners storage.
"""
## TODO(ymzhang): Create a handler in findit/crash and move this into handler.
## rename this to get_component_classifier_config.py.

from collections import defaultdict
from gae_libs.http.http_client_appengine import HttpClientAppengine


OWNERS_MAPPING_URL = \
  'https://storage.googleapis.com/chromium-owners/component_map.json'
# List of mappings not covered by OWNERS files (e.g. file path -> component).
# These mappings are manually collected and upload to cloud storage.
PREDATOR_MAPPING_URL = \
  'https://storage.googleapis.com/chromium-owners/predator_config_v0.json'


def GetComponentClassifierConfig(owner_mapping_url=OWNERS_MAPPING_URL,
                                 predator_mapping_url=PREDATOR_MAPPING_URL):
  """Get component mapping information from owners files and convert in
  Predator input format.

  The main purpose is to get the latest component/team information from
  OWNERS files and convert into predator mapping input format.

  Args:
    owner_mapping_url: url link to the component_mapping from OWNERS files.
    predator_mapping_url: url link to component mappings from predator that
      are not covered by OWNERS files.

  Returns:
    a dict of {'component_info': data}, where data is a list of dict in the
    form {'component': component name.
          'function': the function pattern.
          'dirs': a list of directories maps to this component.
          'team': the team owns this component.}.
  """
  component_dict = defaultdict(dict)
  # Mappings from OWNERS files.
  status_code, owner_mappings = HttpClientAppengine().Get(owner_mapping_url,
                                                          {'format': 'json'})
  if status_code != 200:
    print "Invalid URL"
    raise

  for dir_name, component in owner_mappings['dir-to-component'].items():
    if not component_dict[component].get('component'):
      component_dict[component]['component'] = component
      component_dict[component]['dirs'] = []
      if owner_mappings['component-to-team'].get(component):
        component_dict[component]['team'] = (
            owner_mappings['component-to-team'].get(component))

    component_dict[component]['dirs'].append("src/" + dir_name)

  # Mappings manually collected for Predator in the Past.
  status_code, predator_mappings = HttpClientAppengine().Get(
      predator_mapping_url, {'format': 'json'})
  if status_code != 200:
    print "No old mappings"
    raise

  for path_function_component in predator_mappings['path_function_component']:
    for file_component in path_function_component[2].split('\n'):
      if not component_dict[file_component].get(file_component):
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
