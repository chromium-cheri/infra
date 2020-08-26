# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Main program for Monorail.

Monorail is an issue tracking tool that is based on the code.google.com
issue tracker, but it has been ported to Google AppEngine and Google Cloud SQL.
"""
from __future__ import print_function
from __future__ import division
from __future__ import absolute_import

import logging
import webapp2
import threading

from components import endpoints_webapp2

import gae_ts_mon

import registerpages
from framework import sorting
from services import api_svc_v1
from services import service_manager


services = service_manager.set_up_services()
sorting.InitializeArtValues(services)
registry = registerpages.ServletRegistry()
app_routes = registry.Register(services)
from framework import redis_utils

def _RedisTest(redis_client):
    for i in range(1, 2500):
        try:
            redis_client.set('test%d' % i, i)
        except:
            logging.exception('Redis verification write %d failed', i)
        try:
            redis_client.get('test%d' % i)
        except:
            logging.exception('Redis verification read %d failed', i)

class RedisVerifyHandler(webapp2.RequestHandler):
  def get(self):

    logging.info('Beginning to test Redis.')
    redis_client = redis_utils.CreateRedisClient()

    logging.info('Redis client initialized.')
    connection_verified = redis_utils.VerifyRedisConnection(redis_client)
    logging.info('Redis connection verified: %s', connection_verified)
    # Go ahead and try to read/write anyway even if ping failed.
    threads = []
    for _i in range(1, 4):
      t = threading.Thread(target=_RedisTest, args=(redis_client,))
      t.start()
      threads.append(t)
    for thread in threads:
      thread.join()


route = webapp2.Route('/verifyRedis', handler=RedisVerifyHandler, methods=['GET'])
app_routes.append(route)
app = webapp2.WSGIApplication(
    app_routes, config={'services': services})
gae_ts_mon.initialize(app)

endpoints = endpoints_webapp2.api_server(
    [api_svc_v1.MonorailApi, api_svc_v1.ClientConfigApi])
