# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

import httplib
import webapp2

_ROBOTS_TXT = '''\
User-agent: *
# Start by disallowing everything.
Disallow: /
# Some specific things are okay, though.
Allow: /$
Allow: /hosting
Allow: /p/*/adminIntro
# Allow files needed to render the new UI
Allow:  /prpc/*
Allow:  /static/*
Allow:  /deployed_node_modules/*
# Query strings are hard. We only allow ?id=N, no other parameters.
Allow: /p/*/issues/detail?id=*
Allow: /p/*/issues/detail_ezt?id=*
Disallow: /p/*/issues/detail?id=*&*
Disallow: /p/*/issues/detail?*&id=*
# 10 second crawl delay for bots that honor it.
Crawl-delay: 10'''


class Robots(webapp2.RequestHandler):
  def get(self):
    self.response.content_type = 'text/plain'
    self.response.status = httplib.OK
    self.response.write(_ROBOTS_TXT)
