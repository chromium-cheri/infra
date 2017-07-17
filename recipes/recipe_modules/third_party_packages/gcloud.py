# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


BASE_URL = 'https://dl.google.com/dl/cloudsdk/channels/rapid'
COMPONENTS_URL = BASE_URL + '/components-2.json'
DOWNLOAD_TEMPLATE = (BASE_URL +
    '/downloads/google-cloud-sdk-%(version)s-%(os)s-%(arch)s%(ext)s')
PACKAGE_TEMPLATE = 'infra/gcloud/%(platform)s'


class PlatformNotSupported(Exception):
  pass


def package(api, platform_name, platform_bits):
  workdir = api.m.path['start_dir'].join('gcloud_%s_%d' % (
      platform_name, platform_bits))
  api.m.file.ensure_directory('workdir', workdir)

  latest_version, download_url = _get_latest_version(
      api, platform_name, platform_bits)

  package_name = PACKAGE_TEMPLATE % {
      'platform': api.m.cipd.platform_suffix(
          name=platform_name,
          bits=platform_bits,
      ),
  }
  if api.does_package_exist(package_name, latest_version):
    api.m.python.succeeding_step('Synced', 'Package is up to date.')
    return

  # Download the package data.
  archive_path = workdir.join(download_url[download_url.rfind('/')+1:])
  resp = api.m.url.get_file(download_url, archive_path, step_name='download')
  resp.raise_on_error()

  # Extract the archive. Always will be named 'google-cloud-sdk'.
  base_dir = workdir.join('google-cloud-sdk')
  api.m.python(
      'extract',
      api.resource('archive_util.py'),
      [archive_path, workdir],
  )

  # Create CIPD bundle.
  api.create_package(
      package_name, workdir, base_dir, latest_version, 'copy')


def _get_latest_version(api, platform_name, platform_bits):
  # Get the latest version of "gcloud". We do this by pulling JSON from
  # the "gcloud" downloading site. The "components-2.json" contains a
  # "version" field that describes the latest "gcloud" version.
  resp = api.m.url.get_json(COMPONENTS_URL, step_name='components',
      default_test_data={'version': '1.2.3'})
  resp.raise_on_error()

  version = resp.output.get('version')
  assert version and isinstance(version, basestring), version

  url = _get_download_url(version, platform_name, platform_bits)
  api.m.step.active_result.presentation.links['gcloud %r' % (version,)] = (
      url)
  return version, url


def _get_download_url(version, platform_name, platform_bits):
  params = {
      'version': version,
  }
  if platform_name == 'linux':
    params['os'] = 'linux'
    params['ext'] = '.tar.gz'
  elif platform_name == 'mac':
    params['os'] = 'darwin'
    params['ext'] = '.tar.gz'
  elif platform_name == 'win':
    params['os'] = 'windows'
    params['ext'] = '.zip'
  else: # pragma: nocover
    raise PlatformNotSupported(
        'Platform %r is not supported' % (platform_name,))

  if platform_bits == 32:
    params['arch'] = 'x86'
  elif platform_bits == 64:
    params['arch'] = 'x86_64'
  else: # pragma: nocover
    raise PlatformNotSupported(
        'Platform bits %r is not supported' % (platform_bits,))

  return DOWNLOAD_TEMPLATE % params
