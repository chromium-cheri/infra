import sys
sys.path.insert(
    0, "/usr/local/google/home/pasthana/google-cloud-sdk/lib/googlecloudsdk")
sys.path.insert(
    0,
    "/usr/local/google/home/pasthana/google-cloud-sdk/platform/google_appengine"
)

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

import addzerotopostsubmit
import addzerotofile
import addzerotosummary

addzerotopostsubmit.main()
addzerotofile.main()
addzerotosummary.main()