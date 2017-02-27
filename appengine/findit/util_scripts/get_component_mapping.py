# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Convert directory-component mapping from OWNERS files into Predator required
format.
"""

import os
import json
import urllib
from collections import defaultdict

DEFAULT_MAPPING_URL = \
    'https://storage.googleapis.com/chromium-owners/component_map.json'
FINDIT_MAPPING_FILE = None

def GetJSONFromURL(url=DEFAULT_MAPPING_URL):
  json_result = urllib.urlopen(url)
  json_data = json.loads(json_result.read())
  return json_data

def GetJSONLocal(local_mapping_file):
  with open(local_mapping_file) as data_file:
    data = json.load(data_file)
  return data['path_function_component']

def GetComponentMapping(url=DEFAULT_MAPPING_URL,
                        findit_mapping_file=FINDIT_MAPPING_FILE):
  mappings_file = GetJSONFromURL(url)
  component_dict = defaultdict(dict)
  for dir_name, component in mappings_file['dir-to-component'].items():
    if component_dict[component].get('dir'):
      component_dict[component]['dir'].append(dir_name)
    else:
      component_dict[component]['dir'] = [dir_name]
    component_dict[component]['team'] = \
        mappings_file['component-to-team'].get(component)

  #Add Findit local file
  if findit_mapping_file and os.path.isfile(findit_mapping_file):
    findit_mappings = GetJSONLocal(findit_mapping_file)
    for path, function, component_in_findit in findit_mappings:
      if component_dict[component_in_findit].get('dir'):
        component_dict[component_in_findit]['dir'].append(path)
      else:
        component_dict[component_in_findit]['dir'] = [path]
      if function:
        component_dict[component_in_findit]['function'] = function

  component_list = []
  for component, value in component_dict.items():
    component_list.append({
        'component': component,
        'dir': value['dir'],
        'team': value['team'],
        'function': value.get('function')})

  return component_list
