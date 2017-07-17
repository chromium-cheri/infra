# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import webapp2

from google.appengine.ext import ndb

from model.flake import FlakeType, Issue


class Erase(webapp2.RequestHandler):
  def get(self):
    ndb.delete_multi(Issue.query().fetch(250, keys_only=True))
    ndb.delete_multi(FlakeType.query().fetch(250, keys_only=True))
