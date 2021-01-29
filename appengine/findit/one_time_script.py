import sys
sys.path.insert(
    0, "/usr/local/google/home/pasthana/google-cloud-sdk/lib/googlecloudsdk")
sys.path.insert(
    0, "/usr/local/google/home/pasthana/google-cloud-sdk/platform/google_appengine")

#remove stray google module from sys path
if 'google' in sys.modules:
  del sys.modules['google']

#confirm that local sdk is imported properly
try:
  import dev_appserver
  dev_appserver.fix_sys_path()
except ImportError:
  print('Please make sure the App Engine SDK is in your PYTHONPATH.')
  raise

from model.wf_config import FinditConfig
from google.appengine.ext.remote_api import remote_api_stub

remote_api_stub.ConfigureRemoteApiForOAuth('findit-for-me.appspot.com',
                                           '/_ah/remote_api')
dry_run = True
latest_version = 384
for version in range(1, latest_version + 1):
  config = FinditConfig.Get(version)
  code_coverage_settings = config.code_coverage_settings
  if 'whitelisted_builders' in code_coverage_settings:
    code_coverage_settings['allowed_builders'] = code_coverage_settings[
        'whitelisted_builders']
    config.code_coverage_settings = code_coverage_settings
    if not dry_run:
      config.put()
