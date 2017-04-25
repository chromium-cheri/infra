# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from collections import defaultdict
from datetime import timedelta
import logging

from google.appengine.ext import ndb

from common import constants
from gae_libs.handlers.base_handler import BaseHandler
from gae_libs.handlers.base_handler import Permission
from gae_libs.http.http_client_appengine import HttpClientAppengine
from infra_api_clients.codereview import codereview_util

from libs import time_util
from model import revert_cl_status
from model.wf_config import FinditConfig
from model.wf_suspected_cl import WfSuspectedCL
from waterfall import buildbot


def _GetSupportedMasters():
  """Lists the supported main waterfall masters Findit runs analyses on."""
  return FinditConfig.Get().steps_for_masters_rules.get(
      'supported_masters', {}).keys()


def _GetBuildersOnSupportedMasters(supported_masters, http_client):
  """Returns a dict mapping main waterfall masters to corresponding builders."""
  main_waterfall_builders = {}
  for master in supported_masters:
    main_waterfall_builders[master] = buildbot.ListBuildersOnMaster(
        master, http_client)
  return main_waterfall_builders


def _GetTrybotConfig():
  """Gets the dict mapping masters to Findit trybots as stored in config."""
  return FinditConfig.Get().builders_to_trybots


def _GetCoveredBuilders(trybot_config):
  """Returns a dict mapping main waterfall builders to tryserver builders."""
  covered_builders = {}
  for master, builders in trybot_config.iteritems():
    covered_builders[master] = builders.keys()
  return covered_builders


def _GetDiffBetweenDicts(trybots_1, trybots_2):
  """Returns a dict of masters on trybots_2: builders not in trybots_2"""
  missing = defaultdict(list)
  for master, builders in trybots_1.iteritems():
    trybots_2_builders  = trybots_2.get(master, [])
    for builder in builders:
      if builder not in trybots_2_builders:
        missing[master].append(builder)
  return missing


def _GetAllTryservers(trybot_config):
  all_tryservers = set()
  for tryserver, config in trybot_config.iteritems():
    tryserver = config.get('mastername')
    all_tryservers.add(tryserver)
  return list(all_tryservers)


def _GetAllFinditBuildersOnTryservers(tryservers, http_client):
  tryserver_builders = defaultdict(list)
  for tryserver in tryservers:
    builders = buildbot.ListBuildersOnMaster(tryserver, http_client)
    for builder in builders:
      if 'variable' in builder:
        # Findit's trybots all have 'variable' in the name,
        tryserver_builders[tryserver].append(builder)
  return tryserver_builders


def _GetAllBuildersInConfig(trybot_config):
  all_config_builders = set()
  for master, builders in trybot_config.iteritems():
    waterfall_builder = builders.get('waterfall_trybot')
    flake_builder = builders.get('flake_trybot')
    if waterfall_builder:
      all_config_builders.add(waterfall_builder)
    if flake_builder:
      all_config_builders.add(flake_builder)
  return list(all_config_builders)


def _GetUnusedVariableBuilders(trybot_config, http_client):
  """Gets a dict of unused variable builders in config."""
  all_tryservers = _GetAllTryservers(trybot_config)
  all_tryserver_builders = _GetAllFinditBuildersOnTryservers(
      all_tryservers, http_client)
  all_config_builders = _GetAllBuildersInConfig(trybot_config)
  unused_variable_builders = defaultdict(list)
  
  for tryserver, builders in all_tryserver_builders:
    for builder in builders:
      if builder not in all_config_builders:
        # Found a variable builder not mentioned anywhere in config.
        unused_variable_builders[tryserver].append(builder)

  return unused_variable_builders
    

class CheckTrybotMapping(BaseHandler):
  """Checks the final outcome of suspected CLs Findit identified to revert."""

  PERMISSION_LEVEL = Permission.ADMIN

  def HandleGet(self):
    http_client = HttpClientAppengine()
    supported_masters = _GetSupportedMasters()
    main_waterfall_builders = _GetBuildersOnSupportedMasters(
        supported_masters, http_client)
    trybot_config = _GetTrybotConfig()
    covered_builders =_GetCoveredBuilders(trybot_config)
    missing_builders = _GetDiffBetweenDicts(
        main_waterfall_builders, covered_builders)
    deprecated_builders = _GetDiffBetweenDicts(
        covered_builders, main_waterfall_builders)
    unused_variable_builders = _GetUnusedVariableBuilders(
        trybot_config, http_client)

    return {
        'template': 'check_trybot_mapping.html',
        'data': {
            'missing': missing_builders,
            'deprecated': deprecated_builders,
            'unused_variable_builders': unused_variable_builders
        }
    }
