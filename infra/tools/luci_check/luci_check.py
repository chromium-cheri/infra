# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Testable functions for Luci_check."""

import base64
import math
import cStringIO
import contextlib
import datetime
import json
import os
import requests
import sys
import zlib
from collections import Counter
from multiprocessing.pool import ThreadPool

from google.protobuf import text_format

from infra.tools.luci_check import protoutil

import infra.tools.luci_check.project_config_pb2 as buildbucket_cfg
import infra.tools.luci_check.project_pb2 as milo_cfg
import infra.tools.luci_check.config_pb2 as scheduler_cfg
import infra.tools.luci_check.bots_pb2 as bots_cfg


GET_MASTER_URL = (
    'https://ci.chromium.org/prpc/milo.Buildbot/GetCompressedMasterJSON')

GET_BUILDER_URL = (
    'https://ci.chromium.org/prpc/milo.Buildbot/GetBuildbotBuildsJSON')

BUILDBUCKET_CONFIGS = {
  'chromium': ('https://chromium.googlesource.com/chromium/src/+/master/'
               'infra/config/global/cr-buildbucket.cfg'),
#  'webrtc': ('https://webrtc.googlesource.com/src/+/infra/config/'
#             'cr-buildbucket.cfg')
}

SCHEDULER_CONFIGS = {
  'chromium': ('https://chromium.googlesource.com/chromium/src/+/master/'
               'infra/config/global/luci-scheduler.cfg'),
#  'webrtc': ('https://webrtc.googlesource.com/src/+/infra/config/'
#             'luci-scheduler.cfg')
}

SCHEDULER_GIT_TEMPLATE = """
job {
  id: "%(name)s"
  acl_sets: "default"
  buildbucket: {
    server: "cr-buildbucket.appspot.com"
    bucket: "luci.chromium.ci"
    builder: "%(name)s"
  }
}
"""

SCHEDULER_TRIGGER_TEMPLATE = """
job {
  id: "%(name)s"
  # Triggered by "%(trigger)s"
  acl_sets: "triggered-by-parent-builders"
  buildbucket: {
    server: "cr-buildbucket.appspot.com"
    bucket: "luci.chromium.ci"
    builder: "%(name)s"
  }
}
"""

BOT_GROUP_TEMPLATE = """
bot_group {
  %(top_comment)sdimensions: "builder:%(buildername)s"
%(bot_ids)s
  owners: "luci-eng@google.com"
  auth {
    require_luci_machine_token: true
    ip_whitelist: "chromium-swarm-bots"
  }
  system_service_account: "bots-chrome@chromium-swarm.iam.gserviceaccount.com"
  dimensions: "pool:%(bucket)s"
}
"""

BOT_CFG_MAGIC_START = (
    '# To make changes to any bot groups below, '
    'please move it above this line.')
BOT_CFG_MAGIC_END = '# End luci-check managed section.'


class Checker(object):
  def __init__(self, console_def_url, masters, output_json, output_dir, bots):
    self.console_def_url = console_def_url
    self.masters = masters
    self.master_data = {}
    self.output_json = output_json
    self.output_dir = output_dir
    self.out_files = {}
    self.buildbucket_cfg = {}
    self.scheduler_cfg = {}
    self.builder_cache = {}
    self.bots_file = bots
    self.bots_text, self.bots_cfg, self.managed = self.parse_bots_cfg(bots)
    self.needed_dims = {}  # Key: bucket/builder, value: [dimensions]
    # Key: master/builder, value: avg build time, in seconds.
    self.average_build_time = {}

  @staticmethod
  def parse_bots_cfg(bots_cfg_file):
    if not bots_cfg_file:
      return None, None, None
    with open(bots_cfg_file) as f:
      text = f.read()
    cfg = text_format.Parse(text, bots_cfg.BotsCfg())
    s = text.split(BOT_CFG_MAGIC_START)
    managed_text = ''
    if len(s) == 2:
      managed_text = s[1]
    managed = text_format.Parse(managed_text, bots_cfg.BotsCfg())
    return text, cfg, managed


  @contextlib.contextmanager
  def output(self, name):
    if self.output_json or self.output_dir:
      f = cStringIO.StringIO()
    else:
      f = sys.stdout
      print '=' * len(name)
      print name
      print '=' * len(name)
    yield f
    if self.output_json:
      self.out_files[name] = f.getvalue()
    if self.output_dir:
      with open(os.path.join(self.output_dir, name), 'w') as w:
        w.write(f.getvalue())
    if not (self.output_json or self.output_dir):
      print '=' * (len(name) + 4)
      print 'end %s' % name
      print '=' * (len(name) + 4)

  @staticmethod
  def get_prpc(url, data):
    headers = {
      'Accept': 'application/json',
      'Content-Type': 'application/json',
    }
    r = requests.post(url, data=json.dumps(data), headers=headers)
    if r.status_code != 200:
      print 'Failed to fetch %s with %s' % (url, data)
      return False
    return json.loads(r.content[4:])


  def get_master(self, name):  # pragma: no cover
    print 'Loading %s from Milo' % name
    data = {
        'name': name,
        'noEmulation': True,
        'excludeDeprecated': False,
    }
    o = self.get_prpc(GET_MASTER_URL, data)
    if not o:
      return []
    data = zlib.decompress(o['data'].decode('base64'), zlib.MAX_WBITS | 16)
    return json.loads(data)

  def get_extra_info(self, mastername, build):
    extra = {'os': 'unknown - %s' % build['slave'], 'machine_type': 'unknown'}
    master = self.master_data[mastername]
    if build['slave'] not in master['slaves']:
      return extra
    host = master['slaves'][build['slave']]['host']
    if host:
      hosts = host.split('\n')
      for i in range(len(hosts)):
        if 'os family' in hosts[i]:
          extra['os'] = hosts[i].replace('os family: ', '')
        if 'processor count' in hosts[i]:
          extra['machine_type'] = (
              'n1-standard-%s' % hosts[i].replace('processor count: ', ''))
        if 'Swarming dimensions:' in hosts[i]:
          hosts = '\n'.join(hosts[i+1:])
          break
      try:
        dims = json.loads(hosts)
      except Exception:
        return extra
      extra['os'] = dims['dimensions']['os'][-1]
      extra['machine_type'] = dims['dimensions']['machine_type'][0]
    elif build['slave'].startswith('slave'):
      # Probably GCE, we'll just assume Linux for now,
      # Unless "win" is in the builder name.
      extra['os'] = 'Ubuntu-14.04'
      extra['machine_type'] = 'n1-standard-8'
      if 'win' in build['builderName'].lower():
        extra['os'] = 'Win'
    return extra

  def get_avg_build_time(self, master, builder):
    key = '%s/%s' % (master, builder)
    if key in self.average_build_time:
      return self.average_build_time[key]
    builds = self.get_builder(master, builder)
    if not builds:
      return 0
    times = [b['times'][1] - b['times'][0] for b in builds if b['times'][1]]
    return sum(times) / len(times)

  def get_pool_size(self, master, builder):
    avg_build_time = self.get_avg_build_time(master, builder)
    mdata = self.master_data[master]
    score = 0
    for slave in mdata['slaves'].keys():
      divisor = 0
      if slave not in mdata['builders'][builder]['slaves']:
        continue
      for name, data in mdata['builders'].iteritems():
        if slave in data['slaves']:
          divisor += self.get_avg_build_time(master, name)
      if divisor:
        score += avg_build_time / divisor
      else:
        score += 1.0
    return math.ceil(score)

  def get_builder(self, master, builder):
    key = '%s/%s' % (master, builder)
    if key in self.builder_cache:
      return self.builder_cache[key]
    limit = 100
    # These bots are big, reduce the limit
    if builder in [
        'Android CFI',
        'Chromium Mac 10.13',
        'KitKat Phone Tester (rel)',
        'Linux CFI',
        'Marshmallow Phone Tester (rel)',
        'Out of Process Profiling Linux',
        'Out of Process Profiling Mac',
        'mac-views-rel',
        'linux_chromium_cfi_rel_ng',
        'linux-chromeos-dbg',
        'ios-simulator',
        'ios-simulator-full-configs',
    ] or master in ['chromium.memory']:
      limit = 50
    if builder in ['Linux Xenial']:
      limit = 25
    data = {
      'master': master,
      'builder': builder,
      'limit': limit,
    }
    print 'fetching build data for %s' % key
    o = self.get_prpc(GET_BUILDER_URL, data)
    if not o:
      return []
    builds = [json.loads(build['data'].decode('base64')) for build in o['builds']]
    self.builder_cache[key] = builds
    return builds

  def get_builder_info(self, master, builder):
    builds = self.get_builder(master, builder)
    if builds:
      build = builds[0]
      build.update(self.get_extra_info(master, build))
      return build
    return False

  @staticmethod
  def get_buildbucket(url):
    r = requests.get(url + '?format=TEXT')
    print 'fetching %s' % url
    content = base64.b64decode(r.text).decode('utf-8')
    return (content, text_format.Parse(
        protoutil.parse_multiline(content), buildbucket_cfg.BuildbucketCfg()))

  @staticmethod
  def get_buildbucket_managed(text, project):
    # Get all managed builders inside a particular project.
    lines = text.split('\n')
    start, end = None, None
    for i, line in enumerate(lines):
      if start and 'End luci-check managed section':
        end = i
        break
      if bucket in line and 'luci-check' in line:
        start = i
    if not (start or end):
      return None

    new_lines = '\n'.join(lines[start:end])
    return text_format.Parse(
        protoutil.parse_multiline(content), buildbucket_cfg.Swarming())

  @staticmethod
  def get_scheduler(url):
    r = requests.get(url + '?format=TEXT')
    print 'fetching %s' % url
    text = base64.b64decode(r.text).decode('utf-8')
    return (text, text_format.Parse(
        protoutil.parse_multiline(text), scheduler_cfg.ProjectConfig()))

  def get_console_def(self):  # pragma: no cover
    r = requests.get(self.console_def_url + '?format=TEXT')
    return text_format.Parse(base64.b64decode(r.text), milo_cfg.Project())

  def output_luci_milo(self, console_def):
    with self.output("luci-milo.cfg") as f:
      f.write('logo_url: "%s"\n\n' % console_def.logo_url)
      for header in console_def.headers:
        f.write('headers {\n')
        f.write('  id: "%s"\n' % header.id)  # Move ID up top.
        header.id = ""
        for line in text_format.MessageToString(
            header, as_utf8=True, use_index_order=False).split('\n'):
          if line:
            f.write('  %s\n' % line)
        f.write('}\n\n')
      for console in console_def.consoles:
        f.write('consoles {\n')
        f.write('  header_id: "%s"\n' % console.header_id)
        console.header_id = ""
        for line in text_format.MessageToString(
            console, as_utf8=True).split('\n'):
          if line:
            f.write('  %s\n' % line)
        f.write('}\n\n')

  def flush_output_json(self):
    with open(self.output_json, 'w') as f:
      json.dump(self.out_files, f)

  def check(self):
    for name, url in BUILDBUCKET_CONFIGS.iteritems():
      self.buildbucket_cfg[name] = self.get_buildbucket(url)
    for name, url in SCHEDULER_CONFIGS.iteritems():
      self.scheduler_cfg[name] = self.get_scheduler(url)

    todo = []
    for name, bucket, active in self.masters:
      data = self.get_master(name)
      data['bucket'] = bucket
      data['active'] = active
      self.master_data[name] = data
      # Cache all builder lists.
      for builder in data['builders'].keys():
        todo.append((name, builder))
    pool = ThreadPool(128)
    def run(x):
      self.get_builder(x[0], x[1])
    pool.map(run, todo)

    console_def = self.get_console_def()
    original_console_def = console_def.__deepcopy__()
    # map of 'bucket': ['builder', 'builder', ...]
    project_builders = {}
    for console in console_def.consoles:
      print 'Processing %s...' % console.id,
      master = self.master_data.get(console.id)
      if not master:  # TODO(hinoka): Process the main console.
        print 'Not found'
        continue
      bucket = master['bucket']

      luci_cfg_builders = set(
          builder.name[0].split('/')[2] for builder in console.builders)
      modified = datetime.datetime.strptime(
          master['Modified'], '%Y-%m-%dT%H:%M:%S.%fZ')
      buildbot_builders = set()
      if modified > datetime.datetime.now() - datetime.timedelta(hours=1):
        # Only look at masters that have not been turned down.
        # Turned down masters have no builders.
        buildbot_builders = set(master['builders'].keys())
      plus = buildbot_builders - luci_cfg_builders

      # Fill out the full bucket builder list.
      if bucket not in project_builders:
        project_builders[bucket] = {}
      project_builders[bucket].update(
        {name: {'master': console.id} for name in buildbot_builders})

      # Add in all the new builders.
      for builder in plus:
        new_builder = console.builders.add()
        new_builder.name.append('buildbot/%s/%s' % (console.id, builder))

      # For CI, make sure that:
      # * All buildbot builders exist in luci-milo.cfg.
      # * All buildbot builders have their luci builders next to them.
      # * If a buildbot builder was deleted, remove it from luci-milo.cfg.
      if 'tryserver' not in console.id:
        for builder in console.builders:
          if (len(builder.name) != 2
              and not builder.name[0].startswith('buildbucket')):
            name = builder.name[0].split('/')[2]
            builder.name.append('buildbucket/%s/%s' % (master['bucket'], name))

          # Remove buildbot variant if the buildbot builder was deleted.
          if len(builder.name) == 2 and builder.name[0].startswith('buildbot'):
            name = builder.name[0].split('/')[2]
            if name not in master['builders']:
              del builder.name[0]

      # Now let's see if anything is missing from cr-buildbucket.cfg
      print 'Ok'

    # Let's analyze cr-buildbucket.cfg and luci-scheduler.cfg
    for project_name in BUILDBUCKET_CONFIGS.keys():
      text, config = self.buildbucket_cfg[project_name]
      cron_text, cron_config = self.scheduler_cfg[project_name]
      known_builders = []  # List of bucket/builder
      mixins = [mixin.name for mixin in config.builder_mixins]
      for bucket, builders in project_builders.iteritems():
        if not bucket.startswith('luci.%s' % project_name):
          continue  # Ignore buckets outside of project.
        for builder in builders:
          known_builders.append('%s/%s' % (bucket, builder))

      config_builders = []
      for bucket in config.buckets:
        if not bucket.name.startswith('luci.%s' % project_name):
          continue
        for builder in bucket.swarming.builders:
          fullbuilder = '%s/%s' % (bucket.name, builder.name)
          config_builders.append(fullbuilder)
          self.needed_dims[fullbuilder] = builder.dimensions

      # managed_builders = self.get_buildbucket_managed(text, project_name)
      missing_builders = set(known_builders) - set(config_builders)
      missing_builders_info = {}
      missing_mixins = set()
      print
      print 'Missing cr-buildbucket builders in %s:' % project_name
      for fullbuilder in sorted(missing_builders):
        bucket, builder = fullbuilder.split('/')
        builder_info = project_builders[bucket][builder]
        builder_mixins = []
        master = builder_info['master']
        master_json = self.master_data[master]
        if master.startswith('tryserver.%s.' % project_name):
          master_mixin = master.replace('tryserver.%s.' % project_name, '')
          master_mixin = master_mixin.replace('.', '-')
          master_mixin += '-try'
        else:
          master_mixin = master.replace('%s.' % project_name, '')
          master_mixin = master_mixin.replace('.', '-')
          master_mixin += '-ci'
        if master_mixin not in mixins:
          missing_mixins.add(master_mixin)
          master_mixin += ' (MISSING)'
        os, cores = 'unknown', 'standard'
        build = self.get_builder_info(master, builder)
        if build:
          os = build['os']
          machine = build['machine_type']
          if machine != 'unknown':
            num_cores = int(machine.split('-')[-1])
            if num_cores > 8:
              cores = '%d' % num_cores

        if bucket not in missing_builders_info:
          missing_builders_info[bucket] = {}
        missing_builders_info[bucket][builder] = {
            'mixin': master_mixin,
            'os': os,
            'cores': cores,
        }
        print 'Builder: %s. master mixin: %s. os: %s.  cores: %s' % (
            builder, master_mixin, os, cores)
      if missing_mixins:
        print 'Missing mixins: %s' % (sorted(missing_mixins))
      else:
        print 'All mixins present!'

      # Write data into new config.
      with self.output('%s-fake-crbuildbucket' % project_name) as f:
        for bucket, builders in missing_builders_info.iteritems():
          sw = buildbucket_cfg.Swarming()
          for name, info in builders.iteritems():
            builder = sw.builders.add()
            builder.name = name
            builder.mixins.append(info['mixin'])
            builder.dimensions.append('os:%s' % info['os'])
            if info['cores'] != 'standard':
              builder.dimensions.append('cores:%s' % info['cores'])
          f.write('# Section for %s' % bucket)
          f.write(text_format.MessageToString(sw, as_utf8=True))
          f.write('# End section for %s' % bucket)

      # check luci-scheduler.cfg too.
      cron_config_builders = []
      for job in cron_config.job:
        cron_config_builders.append('%s/%s' % (job.buildbucket.bucket, job.id))
      print
      print 'Missing cr-scheduler builders in %s:' % project_name
      missing_builders = set(known_builders) - set(cron_config_builders)
      jobs = {}  # Key: Main buildername.  Value (main, [(sub, job)..])
      for fullbuilder in sorted(missing_builders):
        bucket, builder = fullbuilder.split('/')
        builder_info = project_builders[bucket][builder]
        master = builder_info['master']
        if not bucket.endswith('ci'):
          continue
        trigger = 'git'
        build = self.get_builder_info(master, builder)
        if build:
          properties = {str(o[0]): o[1] for o in build['properties']}
          if 'parent_buildername' in properties:
            trigger = properties['parent_buildername']
        if trigger == 'git':
          job = SCHEDULER_GIT_TEMPLATE % {'name': builder}
          if builder not in jobs:
            jobs[builder] = [None, []]
          jobs[builder][0] = job
        else:
          job = SCHEDULER_TRIGGER_TEMPLATE % {
              'name': builder, 'trigger': trigger}
          if trigger not in jobs:
            jobs[trigger] = [None, []]
          jobs[trigger][1].append((builder, job))
        print '%s\t Triggered by %s' % (fullbuilder, trigger)

      with self.output('%s-fake-scheduler' % project_name) as f:
        for trigger, sub in sorted(jobs.iteritems()):
          if sub[0]:
            f.write(sub[0])
          else:
            f.write('# Attention: Move these up to %s' % trigger)
          for _, job in sorted(sub[1]):
            f.write(job)

      if self.bots_cfg:
        all_builders = []
        currently_managed_builders = []
        cmb_dict = {}
        needed_bots = []
        for bot_group in self.bots_cfg.bot_group:
          dims = dict(s.split(':') for s in bot_group.dimensions)
          if 'pool' not in dims or 'builder' not in dims:
            continue
          bucket = dims['pool']
          builder = dims['builder']
          all_builders.append('%s/%s' % (bucket, builder))
        for bot_group in self.managed.bot_group:
          dims = dict(s.split(':') for s in bot_group.dimensions)
          if 'pool' not in dims or 'builder' not in dims:
            continue
          bucket = dims['pool']
          builder = dims['builder']
          fullbuilder = '%s/%s' % (bucket, builder)
          currently_managed_builders.append(fullbuilder)
          cmb_dict[fullbuilder] = bot_group
        missing_builders = set(known_builders) - set(all_builders)
        unmanaged_builders = set(all_builders) - set(currently_managed_builders)
        managed_builders = set(known_builders) - set(unmanaged_builders)
        print
        print 'Managed swarming bots.cfg builders:'
        with open(self.bots_file, 'w') as f:
          stext = self.bots_text.split('\n')
          for line in stext:
            f.write('%s\n' % line)
            if BOT_CFG_MAGIC_START in line:
              break
          needed = []
          for fullbuilder in sorted(managed_builders):
            group = cmb_dict.get(fullbuilder, None)
            bucket, builder = fullbuilder.split('/')
            bot_ids = '  bot_id: "fake-%s-%s"' % (bucket, builder)
            builder_info = project_builders[bucket][builder]
            master = builder_info['master']
            master_data = self.master_data[master]
            stage = 'Inactive'
            pool_size = self.get_pool_size(master, builder)
            dims = tuple(self.needed_dims[fullbuilder])
            if dims:
              dims_text = '%d x %s' % (pool_size, ', '.join(dims))
            else:
              dims_text = '%d x Unknown' % pool_size
            if master_data['active']:
              stage = 'Active'
              print '%s needs: %s' % (fullbuilder, dims_text)
              for _ in range(len(dims)):
                needed.append(dims)
            top_comment = '# Current stage: %s, missing bots\n' % stage
            top_comment += '  # Bots: %s\n  ' % dims_text
            f.write(BOT_GROUP_TEMPLATE % {
              'top_comment': top_comment,
              'buildername': builder,
              'bucket': bucket,
              'bot_ids': bot_ids,
            })
          endi = stext.index(BOT_CFG_MAGIC_END)
          for line in stext[endi:-1]:
            f.write('%s\n' % line)
        print 'All needed:'
        for dims, count in Counter(needed).iteritems():
          print '%dx %s' % (count, ', '.join(dims))


    rc = 0
    if console_def != original_console_def:
      print 'Found diffs!'
      rc = 1
    self.output_luci_milo(console_def)  # Print new config file to output.
    if self.output_json:
      self.flush_output_json()
    return rc
