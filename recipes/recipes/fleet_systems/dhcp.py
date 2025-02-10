# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Test chrome-golo repo DHCP configs using dhcpd binaries via docker."""

from recipe_engine import post_process

PYTHON_VERSION_COMPATIBILITY = "PY3"

DEPS = [
    'depot_tools/bot_update',
    'depot_tools/gclient',
    'depot_tools/tryserver',
    'infra/docker',
    'recipe_engine/buildbucket',
    'recipe_engine/file',
    'recipe_engine/json',
    'recipe_engine/path',
    'recipe_engine/platform',
    'recipe_engine/properties',
    'recipe_engine/raw_io',
    'recipe_engine/step',
]

_IMAGE_TEMPLATE = 'fleet_systems/dhcp/%s:latest'

# These image versions align with the docker image repository here:
# https://console.cloud.google.com/gcr/images/chops-public-images-prod/GLOBAL/fleet_systems/dhcp
#
# The images are generated from configs here:
# https://chromium.googlesource.com/infra/infra/+/main/build/images/daily/fleet_systems/dhcp
#
# Use string here as these are not actually float but version strings.
_IMAGE_VERSIONS = ['14.04', '18.04', '20.04', '24.04']

_TEST_INVALID_IMAGE_VERSION = '100.04'
_TEST_ZONE = 'test_zone'
_TEST_ZONE_NO_OSES = 'test_zone_no_oses'
_TEST_ZONE_NOT_IN_ZONE_OS_MAP = 'missing_test_zone'
_ZONE_OS_MAP_FILE = 'services/dhcpd/zone_os_map.json'
_ZONE_OS_MAP_TESTDATA = {
    _TEST_ZONE: [_IMAGE_VERSIONS[-1]],
    _TEST_ZONE_NO_OSES: [],
}


def _GetZonesToTest(api, zone_os_map):
  """Iterate over files in the CL to determine which zones need testing."""
  dhcp_dirs = ['%s/dhcpd' % d for d in ['configs', 'services']]
  patch_root = api.gclient.get_gerrit_patch_root()
  zones_to_test = set()

  assert patch_root, ('local path is not configured for %s' %
                      api.m.tryserver.gerrit_change_repo_url)
  for f in api.m.tryserver.get_files_affected_by_patch(patch_root):
    for zone in zone_os_map:
      if any(['%s/%s/' % (d, zone) in f for d in dhcp_dirs]):
        zones_to_test.add(zone)
  return zones_to_test


def _PullDockerImages(api, oses_by_zone):
  """Pull docker images needed for testing."""
  api.docker.login(server='gcr.io', project='chops-public-images-prod')

  # Flatten the lists of oses.
  os_versions = set()
  for oses in oses_by_zone.values():
    os_versions.update(oses)

  for os_version in sorted(os_versions):
    image = _IMAGE_TEMPLATE % os_version
    try:
      api.docker.pull(image)
    except api.step.StepFailure:
      raise api.step.InfraFailure(
          'Image %s does not exist in the container registry.' % image)


def RunSteps(api):
  oses_by_zone = {}

  assert api.platform.is_linux, 'Unsupported platform, only Linux is supported.'
  api.docker.ensure_installed()

  api.gclient.set_config('chrome_golo')
  api.bot_update.ensure_checkout()
  api.gclient.runhooks()

  # Read a file in the repo that defines zones and their dhcp servers.
  zone_os_map = api.file.read_json(
      'read %s' % _ZONE_OS_MAP_FILE,
      api.path.checkout_dir / _ZONE_OS_MAP_FILE,
      test_data=_ZONE_OS_MAP_TESTDATA)

  zones_to_test = _GetZonesToTest(api, zone_os_map)
  if not zones_to_test:
    api.step.empty('CL does not contain DHCP changes')
    return

  for zone in zones_to_test:
    if zone not in zone_os_map:
      raise api.step.InfraFailure(
          f'Zone {zone} is not defined in zone_os_map.json file: '
          f'chrome-golo/{_ZONE_OS_MAP_FILE}')
    oses_by_zone[zone] = zone_os_map[zone]

  _PullDockerImages(api, oses_by_zone)

  # Test each zone/os combination as necessary.
  for zone, oses in sorted(oses_by_zone.items()):
    for os in sorted(oses):
      api.docker.run(
          image=_IMAGE_TEMPLATE % os,
          step_name='DHCP config test for %s on %s' % (zone, os),
          cmd_args=[zone],
          dir_mapping=[(api.path.checkout_dir, '/src')])


def GenTests(api):

  def changed_files(test_zone=_TEST_ZONE):
    test_file = f'services/dhcpd/{test_zone}/foo'
    t = api.override_step_data(
        'git diff to analyze patch', stdout=api.raw_io.output(test_file))
    t += api.path.exists(
        api.path.checkout_dir.joinpath('chrome_golo', test_file))
    return t

  yield api.test(
      'chrome_golo_dhcp',
      api.properties(),
      api.buildbucket.try_build(),
      changed_files(),
  )

  yield api.test(
      'chrome_golo_dhcp_no_dhcp_files_changed',
      api.properties(),
      api.buildbucket.try_build(),
      changed_files('not_a_dhcp_change'),
      api.post_process(post_process.StatusSuccess),
      api.post_process(post_process.DropExpectation),
  )

  yield api.test(
      'chrome_golo_dhcp_no_matching_image_for_zone',
      api.properties(),
      api.buildbucket.try_build(),
      changed_files(_TEST_ZONE_NO_OSES),
      api.override_step_data(
          'docker pull %s' % _IMAGE_TEMPLATE % _IMAGE_VERSIONS[-1], retcode=1),
      api.post_process(post_process.StatusSuccess),
      api.post_process(post_process.DropExpectation),
  )

  yield api.test(
      'chrome_golo_dhcp_zone_not_in_zone_os_map',
      api.properties(),
      api.buildbucket.try_build(),
      changed_files(_TEST_ZONE_NOT_IN_ZONE_OS_MAP),
      #api.expect_status('INFRA_FAILURE'),
      api.post_process(post_process.StatusException),
      api.post_process(post_process.DropExpectation),
  )
