# Copyright 2021 The LUCI Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Test chrome-golo repo DHCP configs using dhcpd binaries via docker."""

import collections
import json

DEPS = [
    'depot_tools/bot_update',
    'depot_tools/gclient',
    'depot_tools/tryserver',
    'infra/docker',
    'recipe_engine/buildbucket',
    'recipe_engine/cipd',
    'recipe_engine/file',
    'recipe_engine/path',
    'recipe_engine/platform',
    'recipe_engine/properties',
    'recipe_engine/raw_io',
    'recipe_engine/step',
]

_ZONE_HOST_MAP_FILE = 'services/dhcpd/zone_host_map.json'

_ZONE_HOST_MAP_TESTDATA = {
    'b-lab': ['ns1-a', 'ns1-b'],
    'golo': ['ns1', 'ns1-g', 'ns2', 'ns2-g'],
    'iad97-golo': ['ns1-h', 'ns2-h'],
    'official-golo': ['ns1-o', 'ns2-o']
}


def _GetDhcpOsVersions(api, zone_host_map):
  os_versions = {host: '' for hosts in zone_host_map.values() for host in hosts}

  packages_dir = api.path['cleanup'].join('packages')
  ensure_file = api.cipd.EnsureFile()
  ensure_file.add_package('infra/shivas/${platform}', 'prod')
  api.cipd.ensure(packages_dir, ensure_file)

  shivas = packages_dir.join('shivas')
  for host_type in ['host', 'vm']:
    try:
      step_result = api.step(
          'get ufs %s data' % host_type, [
              shivas, 'get', host_type, '-json', '-namespace', 'browser',
              '-noemit'
          ],
          stdout=api.raw_io.output(),
          stderr=api.raw_io.output())
    except api.step.StepFailure:
      raise api.step.InfraFailure('Error calling shivas.')
    assert step_result.stdout != ''
    assert step_result.stderr == ''
    try:
      data = json.loads(step_result.stdout)
    except ValueError:
      raise api.step.InfraFailure('Error parsing JSON from shivas.')
    for entry in data:
      name = entry['name']
      if name in os_versions:
        # chromeBrowserMachineLse key only exists for hosts but not vms.
        os = entry.get('chromeBrowserMachineLse', entry)['osVersion']['value']
        os_versions[name] = os.split(' ')[-1]
  return os_versions


def RunSteps(api):
  dhcp_map = collections.defaultdict(dict)
  images_needed = set()
  zones_to_test = set()

  assert api.platform.is_linux, 'Unsupported platform, only Linux is supported.'
  api.docker.ensure_installed()

  api.gclient.set_config('chrome_golo')
  api.bot_update.ensure_checkout()
  api.gclient.runhooks()

  api.docker.login(server='gcr.io', project='chromium-container-registry')

  patch_root = api.gclient.get_gerrit_patch_root()
  assert patch_root, ('local path is not configured for %s' %
                      api.m.tryserver.gerrit_change_repo_url)

  zone_host_map = api.file.read_json(
      'read %s' % _ZONE_HOST_MAP_FILE,
      api.path['checkout'].join(_ZONE_HOST_MAP_FILE),
      test_data=_ZONE_HOST_MAP_TESTDATA)
  host_os_map = _GetDhcpOsVersions(api, zone_host_map)
  for zone, hosts in zone_host_map.iteritems():
    dhcp_map[zone] = {}
    for host in hosts:
      os_version = host_os_map[host]
      dhcp_map[zone].setdefault(os_version, []).append(host)

  dhcp_dirs = ['%s/dhcpd' % d for d in ['configs', 'services']]
  for f in api.m.tryserver.get_files_affected_by_patch(patch_root):
    for zone in zone_host_map:
      if any(['%s/%s/' % (d, zone) in f for d in dhcp_dirs]):
        zones_to_test.add(zone)
        images_needed.update(dhcp_map[zone])

  for os_version in sorted(images_needed):
    image = 'labs_docker:dhcp_%s' % os_version
    try:
      api.docker.pull(image)
    except api.step.StepFailure:
      raise api.step.InfraFailure(
          'Image %s does not exist in the container registry.' % image)

  for zone in sorted(zones_to_test):
    for os_version in sorted(dhcp_map[zone]):
      image = 'labs_docker:dhcp_%s' % os_version
      api.docker.run(
          image='labs_docker:dhcp_%s' % os_version,
          step_name='DHCP config test for %s on %s hosts: %s' %
          (zone, os_version, ', '.join(dhcp_map[zone][os_version])),
          cmd_args=[zone],
          dir_mapping=[(api.path['checkout'], '/src')])


def GenTests(api):
  TEST_INVALID_JSON = (
      "ayo just checking in on the project yall how's it going so far i know "
      "its been a while since like 2016 right , so yeah just wanted to know "
      "how is development so far")
  TEST_UFS_OUTPUT = api.raw_io.stream_output(
      json.dumps([{
          'name': 'ns1',
          'osVersion': {
              'value': 'Linux Ubuntu 18.04'
          }
      }]))

  def changed_files():
    zones = ['b-lab', 'golo', 'iad97-golo']
    changed_files = ['services/dhcpd/%s/foo' % z for z in zones]
    t = api.override_step_data(
        'git diff to analyze patch',
        stdout=api.raw_io.output('\n'.join(changed_files)))
    for f in changed_files:
      t += api.path.exists(api.path['checkout'].join('chrome_golo', f))
    return t

  yield api.test(
      'chrome_golo_dhcp',
      api.properties(),
      api.buildbucket.try_build(),
      changed_files(),
      api.override_step_data('get ufs host data', TEST_UFS_OUTPUT),
      api.override_step_data('get ufs vm data', TEST_UFS_OUTPUT),
  )

  yield api.test(
      'chrome_golo_dhcp_image_does_not_exist',
      api.properties(),
      api.buildbucket.try_build(),
      changed_files(),
      api.override_step_data('get ufs host data', TEST_UFS_OUTPUT),
      api.override_step_data('get ufs vm data', TEST_UFS_OUTPUT),
      api.override_step_data('docker pull labs_docker:dhcp_18.04', retcode=1),
  )

  yield api.test(
      'chrome_golo_shivas_exec_error',
      api.properties(),
      api.buildbucket.try_build(),
      api.override_step_data('get ufs host data', retcode=1),
  )

  yield api.test(
      'chrome_golo_shivas_json_parse_error',
      api.properties(),
      api.buildbucket.try_build(),
      api.override_step_data('get ufs host data',
                             api.raw_io.stream_output(TEST_INVALID_JSON)),
  )
