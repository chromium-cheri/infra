# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine.recipe_api import Property


DEPS = [
  'depot_tools/cipd',
  'recipe_engine/platform',
  'recipe_engine/properties',
  'recipe_engine/url',
  'third_party_packages',
]


PROPERTIES = {
    'platform_name': Property(default=None, kind=str),
    'platform_bits': Property(default=None, kind=int),
    'expect_error': Property(default=False, kind=bool),
}


PLATFORMS = (
    ('linux', 32, 'linux-386'),
    ('linux', 64, 'linux-amd64'),
    ('mac', 32, 'mac-386'),
    ('mac', 64, 'mac-amd64'),
    ('win', 32, 'windows-386'),
    ('win', 64, 'windows-amd64'),
)


COMPONENTS_JSON = {
    'version': '1.2.3',
}


def RunSteps(api, platform_name, platform_bits, expect_error):
  api.third_party_packages.dry_run = False

  was_error = False
  try:
    api.third_party_packages.package_gcloud(
        platform_name=api.properties.get('platform_name'),
        platform_bits=api.properties.get('platform_bits'))
  except Exception:
    # TODO: Use PlatformNotSupported specifically.
    was_error = True
  assert expect_error == was_error, was_error



def GenTests(api):
  gcloud = api.third_party_packages.gcloud

  for name, bits, platform in PLATFORMS:
    package_name = gcloud.PACKAGE_TEMPLATE % {'platform': platform}
    yield (
        api.test('%s_%d' % (name, bits)) +
        api.platform('linux', 32) +
        api.properties(
          platform_name=name,
          platform_bits=bits,
        ) +
        api.url.json('get components', COMPONENTS_JSON) +
        api.step_data(
            'cipd search %s version:1.2.3' % (package_name,),
            api.cipd.example_search(package_name, instances=0))
    )

  package_name = gcloud.PACKAGE_TEMPLATE % {'platform': 'linux-386'}
  yield (
      api.test('exists') +
      api.platform('linux', 32) +
      api.url.json('get components', COMPONENTS_JSON) +
      api.step_data(
          'cipd search %s version:1.2.3' % (package_name,),
          api.cipd.example_search(package_name, instances=1))
  )

  yield (
      api.test('win_fail') +
      api.platform('win', 64) +
      api.properties(expect_error=True)
  )
