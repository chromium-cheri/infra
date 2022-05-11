# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd
"""This file sets up all the urls for monorail pages."""

from flask import Flask


def getApp():
  flaskapp_excessive_activity = Flask(__name__)
  flaskapp_excessive_activity.add_url_rule('/', view_func=test, methods=['GET'])
  return flaskapp_excessive_activity


def test():
  return 'this is a test'


# flask_route_excessive_active = flaskRegist.RegisterExcesiveActivity()
# for rule in flask_route_excessive_active:
#   flaskapp_excessive_activity.add_url_rule(
#       rule[0], view_func=rule[1], methods=rule[2])
