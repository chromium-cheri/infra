#!/usr/bin/env python
# Copyright (c) 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

## TODO(ymzhang): move the logic into Predator
"""Get the component classifier config in Predator config page from
COMPONENT in OWNERS files

COMPONENT in OWNERS files saved in chromium-owners storage.
"""

import os
import sys
import json
import urllib2
import optparse
from collections import defaultdict

_SCRIPT_DIR = os.path.join(os.path.dirname(__file__), os.path.pardir,
                           os.path.pardir)
sys.path.insert(1, _SCRIPT_DIR)

import script_util  # pylint: disable=W
script_util.SetUpSystemPaths()

from model.crash.crash_config import CrashConfig
import remote_api  # pylint: disable=W

DEFAULT_MAPPING_URL = \
    'https://storage.googleapis.com/chromium-owners/component_map.json'
# component-function mapping collected from component classifier config
# function is the function pattern needed to determine the component
COMPONENT_FUNCTION = {
    'Blink>Canvas': '(HTMLCanvasElement|LayoutCanvas)',
    'Blink>Paint>Invalidation': '.*(I|i)nvalidation'}


def write_results(filename, data):
  """Write data to the named file, or the default location."""
  with open(filename, 'w') as f:
    f.write(data)


def GetComponentClassifierConfig(url=DEFAULT_MAPPING_URL,
                                 app_id='predator-for-me-staging'):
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
      'dir': a list of directories maps to this component
      'team': the team owns this component}
  """
  component_dict = defaultdict(lambda: defaultdict(list))
  errors = []
  # component from cloud storage
  try:
    mappings_file = json.load(urllib2.urlopen(url))
    for dir_name, component in mappings_file['dir-to-component'].items():
      component_dict[component]['component'] = component
      component_dict[component]['dir'].append("src/" + dir_name)
      component_dict[component]['team'] = (
          mappings_file['component-to-team'].get(component, ""))
      component_dict[component]['function'] = (
          COMPONENT_FUNCTION.get(component, ""))
  except Exception:
    errors.append("invalid url")

  # component from current config
  try:
    remote_api.EnableRemoteApi(app_id)
    existing_predator_config = CrashConfig.Get().component_classifier
    # An example of current config
    #existing_predator_config = {
    #    "top_n": 4,
    #    "path_function_component": [
    #        [r"src/third_party/WebKit/Source/core/layout",
    #          "",
    #          "Blink>Layout"],
    #    ]
    #}
    for [path, function, component] in (
        existing_predator_config["path_function_component"]):
      component_dict[component]['dir'].append(path)
      component_dict[component]['function'] = function
  except Exception:
    errors.append("no app config")

  path_function_component_team = list(component_dict.values())
  component_classifier_config = {'path_function_component_team':
                                 path_function_component_team}
  return component_classifier_config, errors


def main(argv):
  usage = """Usage: python %prog

Examples:
  python %prog
  python %prog url_to_mapping
  python %prog -o ~/predator_component_config.json
  """
  parser = optparse.OptionParser(usage=usage)
  parser.add_option('-o', '--output_file', help='Specify file to write the '
                    'mappings to')
  options, args = parser.parse_args(argv[1:])
  if args:
    mapping_url = args[0]
  else:
    mapping_url = DEFAULT_MAPPING_URL

  component_classifier_config, errors = \
    GetComponentClassifierConfig(mapping_url)

  for e in errors:
    print e

  config_content = json.dumps(component_classifier_config, sort_keys=True,
                              indent=2)
  if options.output_file:
    write_results(options.output_file, config_content)
  else:
    print config_content

  return len(errors)

if __name__ == '__main__':
  sys.exit(main(sys.argv))
