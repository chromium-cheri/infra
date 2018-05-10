# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Testable functions for Luci_check."""

import base64
import json
import os
import requests
import zlib

from google.protobuf import text_format

import infra.tools.luci_check.project_pb2 as proj


GET_MASTER_URL = (
    'https://ci.chromium.org/prpc/milo.Buildbot/GetCompressedMasterJSON')


class Checker(object):
  def __init__(self, console_def_url, masters):
    self.console_def_url = console_def_url
    self.masters = masters
    self.master_data = {}

  @staticmethod
  def get_master(name):  # pragma: no cover
    print 'Loading %s from Milo' % name
    headers = {
      'Accept': 'application/json',
      'Content-Type': 'application/json',
    }
    data = json.dumps({
        'name': name,
        'noEmulation': True,
        'excludeDeprecated': False,
    })
    r = requests.post(GET_MASTER_URL, data=data, headers=headers)
    if r.status_code == 401:
      return False
    o = json.loads(r.content[4:])
    data = zlib.decompress(o['data'].decode('base64'), zlib.MAX_WBITS | 16)
    return json.loads(data)


  def get_console_def(self):  # pragma: no cover
    r = requests.get(self.console_def_url + '?format=TEXT')
    return text_format.Parse(base64.b64decode(r.text), proj.Project())

  def check(self):
    for name, _ in self.masters:
      data = self.get_master(name)
      self.master_data[name] = data

    console_def = self.get_console_def()
    for console in console_def.consoles:
      print 'Processing %s...' % console.id,
      master = self.master_data.get(console.id)
      if not master:
        print 'Not found'
        continue

      luci_cfg_builders = set(
          builder.name[0].split('/')[2] for builder in console.builders)
      buildbot_builders = set(master['builders'].keys())
      plus = buildbot_builders - luci_cfg_builders

      # Add in all the new builders.
      for builder in plus:
        new_builder = console.builders.add()
        new_builder.name.append('buildbot/%s/%s' % (console.id, builder))

      # Check to see if the luci equivilent builders are there.
      if 'tryserver' not in console.id:
        for builder in console.builders:
          if (len(builder.name) != 2
              and not builder.name[0].startswith('buildbucket')):
            name = builder.name[0].split('/')[2]
            builder.name.append('buildbucket/luci.chromium.ci/%s' % name)

      # Remove buildbot varient if deleted.
      if len(builder.name) == 2 and builder.name[0].startswith('buildbot'):
        name = builder.name[0].split('/')[2]
        if name not in master['builders']:
          del builder.name[0]
      print 'Ok'

    # TODO(hinoka): This should probably go in results json, or a separate
    #               logdog stream.
    print '============='
    print 'luci-milo.cfg'
    print '============='
    print text_format.MessageToString(console_def, as_utf8=True)
    print '================='
    print 'end luci-milo.cfg'
    print '================='
