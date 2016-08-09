# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Main program for Monorail.

Monorail is an issue tracking tool that is based on the code.google.com
issue tracker, but it has been ported to Google AppEngine and Google Cloud SQL.
"""

import sys
print "XXXXXXXXXXXXXXXXX"
# print sys.path

sys.path[0:0] = ['/repos/chromium-infra/infra/appengine/monorail/gae_ts_mon/protobuf', '/repos/chromium-infra/infra/appengine/monorail/gae_ts_mon/protobuf', '/usr/local/lib/python2.7/dist-packages/google', '/repos/chromium-infra/build/third_party/site-packages', '/usr/local/buildtools/current/sitecustomize', '/repos/chromium-infra/google_appengine', '/usr/local/google/home/rmistry/google_appengine', '/usr/local/lib/python2.7/dist-packages', '/usr/local/lib/python2.7/dist-packages/pytz-2015.4-py2.7.egg', '/usr/lib/python2.7/dist-packages', '/usr/lib/python2.7', '/usr/lib/python2.7/plat-x86_64-linux-gnu', '/usr/lib/python2.7/lib-tk', '/usr/lib/python2.7/lib-old', '/usr/lib/python2.7/lib-dynload', '/usr/lib/python2.7/dist-packages/PILcompat', '/usr/lib/python2.7/dist-packages/gtk-2.0', '/usr/lib/pymodules/python2.7', '/usr/lib/python2.7/dist-packages/ubuntu-sso-client', '/repos/chromium-infra/google_appengine/lib/endpoints-1.0', '/repos/chromium-infra/google_appengine/lib/protorpc-1.0', '/repos/chromium-infra/google_appengine/lib/webapp2-2.3', '/usr/local/lib/python2.7/dist-packages/google', '/repos/chromium-infra/build/third_party/site-packages', '/repos/chromium-infra/google_appengine/lib/blah/google']

print sys.path


import google
# from google.protobuf import descriptor as _descriptor

import endpoints
import logging
import webapp2

import gae_ts_mon

import registerpages
from framework import sorting
from services import api_svc_v1
from services import service_manager


services = service_manager.set_up_services()
sorting.InitializeArtValues(services)
registry = registerpages.ServletRegistry()
app_routes = registry.Register(services)
app = webapp2.WSGIApplication(
    app_routes, config={'services': services})
gae_ts_mon.initialize(app)

endpoints = endpoints.api_server(
    [api_svc_v1.MonorailApi, api_svc_v1.ClientConfigApi])
