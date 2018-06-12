# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Identifies mismatches between main waterfall luci builders and Findit swarming pool."""
import base64
import csv
import gzip
import io
import json
import os
import pickle
import sys
import urllib
import urllib2

import scrape_chromium_tests

_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
sys.path.insert(1, _FINDIT_DIR)
_APPENGINE_SDK_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir, os.path.pardir,
    os.path.pardir, os.path.pardir, 'google_appengine')
sys.path.insert(1, _APPENGINE_SDK_DIR)
_FIRST_PARTY_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir, 'first_party')
sys.path.insert(1, _FIRST_PARTY_DIR)
_THIRD_PARTY_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir, 'third_party')
sys.path.insert(1, _THIRD_PARTY_DIR)
from common.swarmbucket import swarmbucket
from gae_libs.http import http_client_appengine
from infra_api_clients.swarming import swarming_util
from local_libs import remote_api
from model.wf_config import FinditConfig

NOT_AVAILABLE = 'N/A'

DIMENSIONS_WHITELIST = ['os', 'cpu']
_MILO_RESPONSE_PREFIX = ')]}\'\n'
_MILO_MASTER_ENDPOINT = ('https://luci-milo.appspot.com/prpc/milo.Buildbot/'
                         'GetCompressedMasterJSON')


def _ProcessMiloData(data):
  if not data.startswith(_MILO_RESPONSE_PREFIX):
    return None
  data = data[len(_MILO_RESPONSE_PREFIX):]

  try:
    response_data = json.loads(data)
  except Exception:
    return None

  try:
    decoded_data = base64.b64decode(response_data.get('data'))
  except Exception:
    return None

  try:
    with io.BytesIO(decoded_data) as compressed_file:
      with gzip.GzipFile(fileobj=compressed_file) as decompressed_file:
        data_json = decompressed_file.read()
  except Exception:
    return None

  return json.loads(data_json)


def _GetBuilderList(master_name):
  try:
    headers = {
        'Accept': 'application/json',
        'Content-Type': 'application/json',
    }
    values = {'name': master_name}
    data = urllib.urlencode(values)
    req = urllib2.Request(_MILO_MASTER_ENDPOINT, None, headers)
    f = urllib2.urlopen(req, json.dumps(values), timeout=60)
  except Exception as e:
    print('WARNING: Unable to reach builbot to retrieve trybot ' 'information')
    raise e

  data = _ProcessMiloData(f.read())
  return [bot for bot in data.get('builders', {}).keys()]


def _FilterDimensions(dimensions):
  result = []
  for d in dimensions:
    k, _ = d.split(':', 1)
    if k in DIMENSIONS_WHITELIST:
      result.append(d)
  return sorted(result)

def _DimensionsInFinditPool(dimensions_list):
  dimensions_dict = dict(d.split(':', 1) for d in dimensions_list)
  dimensions_dict['pool'] = 'luci.chromium.findit'
  counts = swarming_util.GetBotCounts('chromium-swarm.appspot.com',
                                      dimensions_dict, http_client_appengine.HttpClientAppengine())
  return counts.count


if __name__ == '__main__':
  remote_api.EnableRemoteApi(app_id='findit-for-me')

  steps_for_masters_rules = FinditConfig.Get().steps_for_masters_rules
  main_waterfall_cache = {}
  dimensioned_builders = {}
  try:
    main_waterfall_cache = pickle.load(open('mwc.pickle'))
    print 'Loaded successfully, delete or rename mwc.pickle to get milo data from scratch'
  except:
    pass
  try:
    dimensioned_builders = pickle.load(open('builders.pickle'))
    print 'Loaded successfully, delete or rename builders.pickle to get buildbucket data from scratch'
  except:
    pass
  dimensions_to_builders = {}
  builder_configs = {}

  supported_masters = steps_for_masters_rules.get('supported_masters',
                                                  {}).keys()
  for master in supported_masters:
    print 'Master: %s' % master


    if master not in main_waterfall_cache:
      try:
        main_waterfall_builders = _GetBuilderList(master)
      except Exception:
        print 'Data could not be retrieved for master %s. Skipping.' % master
        print
        main_waterfall_cache[master] = NOT_AVAILABLE
        continue

      # Cache the results for later when checking for deprecated trybots.
      main_waterfall_cache[master] = main_waterfall_builders
      pickle.dump(main_waterfall_cache, open('mwc.pickle', 'wb'))
    else:
      main_waterfall_builders = main_waterfall_cache[master]

    for builder_only in main_waterfall_builders:
      builder = '%s/%s' % (master, builder_only)
      if builder not in dimensioned_builders:
        all_dimensions = swarmbucket.GetDimensionsForBuilder(builder_only, http_client_appengine.HttpClientAppengine())
        dimensions = _FilterDimensions(all_dimensions)
        dimensioned_builders[builder] = dimensions
        pickle.dump(dimensioned_builders, open('builders.pickle', 'wb'))
      else:
        dimensions = dimensioned_builders[builder]
      if not dimensions:
        dimensions = 'os:None', 'cpu:None'
      dimensions_to_builders.setdefault(','.join(dimensions), []).append(builder)

  csv_writer = csv.DictWriter(open('covered_builders.csv', 'wb'), fieldnames = [
      'master', 'builder', 'os', 'cpu', 'parent', 'covered'])
  csv_writer.writeheader()
  for d, b in dimensions_to_builders.iteritems():
    covered = _DimensionsInFinditPool(d.split(','))
    dimensions_dict = dict(i.split(':', 1) for i in d.split(','))
    os = dimensions_dict['os']
    cpu = dimensions_dict['cpu']

    for builder in b:
      master, builder = builder.split('/')
      builder_configs[master] = builder_configs.get(master, scrape_chromium_tests.GetSpec(master))
      csv_writer.writerow({
          'master': master,
          'builder': builder,
          'os': os,
          'cpu': cpu,
          'covered': covered,
          'parent': builder_configs[master]['builders'].get(builder, {'parent_buildername': 'MISSING'}).get('parent_buildername', 'None'),

      })
