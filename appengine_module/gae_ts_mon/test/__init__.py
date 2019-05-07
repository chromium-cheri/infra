# MARUEL TESTING DO NOT SUBMIT.
#from test_support import test_env
#test_env.setup_test_env()
# For 'from components import ...' and 'from test_support import ...'.

import os
import sys

# Preload depot_tools.
from infra.path_hacks.common import depot_tools

ROOT_DIR = os.path.normpath(
    os.path.join(
        os.path.dirname(os.path.abspath(__file__)),
        '..', '..', '..', 'luci'))

#sys.path.insert(0, ROOT_DIR)
#sys.path.insert(0, os.path.join(ROOT_DIR, 'appengine', 'third_party_local'))
sys.path.insert(0, os.path.join(ROOT_DIR, 'appengine', 'components'))

#from tool_support import gae_sdk_utils
#gae_sdk_utils.setup_gae_env()
#gae_sdk_utils.setup_env(None, 'foo', 'v1a', None)

#from components import utils
#utils.fix_protobuf_package()
