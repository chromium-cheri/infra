# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""This file is installed as part of Chromium's Python packaging.

It will be installed into: //lib/python2.7/usercustomize.py

It customizes the installed Python environment to:
  - Use the included "cacert.pem" certificate authority bundle, which will be
    included at: //lib/python2.7/cacert.pem

See:
https://chromium.googlesource.com/infra/infra/+/master/doc/packaging/python.md
"""

import os
import site
import ssl
import sys

# Path to bundled "cacert" list.
CACERT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "cacert.pem")

def attach_cacert_bundle():
  def hack_set_default_verify_paths(self):
    self.load_verify_locations(cafile=CACERT)
  ssl.SSLContext.set_default_verify_paths = hack_set_default_verify_paths
attach_cacert_bundle()

# Add system Python paths to the end of "sys.path".
def add_system_paths():
  def get_system_sitedirs():
    vers = sys.version[:3]
    prefixes = None
    pkg_collections = ['site-packages']
    if sys.platform == 'linux':
      for prefix in ('/usr/lib', '/usr/local/lib'):
        for pkg_collection in ('site-packages', 'dist-packages'):
          yield os.path.join(prefix, 'python' + vers, pkg_collection)

  for sitedir in get_system_sitedirs():
    if os.path.isdir(sitedir):
      site.addsitedir(sitedir)
add_system_paths()
