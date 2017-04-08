# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Update component classifier config."""


## TODO: update _ConfigureDictIsValid to fit new component_classifier config.
## Add TEST

from collections import defaultdict
import json

from google.appengine.api import users

from gae_libs.handlers.base_handler import BaseHandler, Permission
from gae_libs.http.http_client_appengine import HttpClientAppengine
from model.crash.crash_config import _SortConfig
from model.crash.crash_config import _ConfigurationDictIsValid
from model.crash.crash_config import CrashConfig as CrashConfigModel

# CloudStorage of latest component/team informatio in OWNERS files.
# (Automatically updated by cron job).
OWNERS_MAPPING_URL = \
  'https://storage.googleapis.com/chromium-owners/component_map.json'
# List of mappings not covered by OWNERS files (e.g. file path -> component).
# These mappings are manually collected and upload to cloud storage.
PREDATOR_MAPPING_URL = \
  'https://storage.googleapis.com/chromium-owners/predator_config_v0.json'


class CrashConfigUpdateComponentClassifierConfig(BaseHandler):
  PERMISSION_LEVEL = Permission.ADMIN

  def HandleGet(self):
    settings = CrashConfigModel.Get()

    data = {
        'fracas': settings.fracas,
        'cracas': settings.cracas,
        'component_classifier': settings.component_classifier,
        'project_classifier': settings.project_classifier,
    }
    return {'template': 'crash/crash_config.html', 'data': data}

  def HandlePost(self):
    data = self.request.params.get('data')
    new_config_dict = json.loads(data)
    # Update component_classifier with latest component/team information.
    new_config_dict['component_classifier'] = (
        self.GetComponentClassifierConfig())

    if not _ConfigurationDictIsValid(new_config_dict):
      return self.CreateError(
          'New configuration settings are not properly formatted.', 400)
    # Sort config dict in place.
    _SortConfig(new_config_dict)

    crash_config = CrashConfigModel.Get()
    crash_config.ClearCache()
    crash_config.Update(
        users.get_current_user(), users.IsCurrentUserAdmin(), **new_config_dict)
    return self.HandleGet()

  def GetComponentClassifierConfig(self, owner_mapping_url=OWNERS_MAPPING_URL,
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
      A dict of {'component_info': data}, where data is a list of dict in the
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

        component_dict[file_component]['dirs'].append(
            path_function_component[0])
        if path_function_component[1]:
          component_dict[file_component]['function'] = (
              path_function_component[1])

    component_classifier_config = {'component_info':
                                   component_dict.values(),
                                   'top_n': 4}
    return component_classifier_config
