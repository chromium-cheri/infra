# Copyright (c) 2012 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import webapp2

class MainAction(webapp2.RequestHandler):

  def get(self):
    self.redirect('https://ci.chromium.org/p/chromium/g/main/console')

application = webapp2.WSGIApplication([('/', MainAction)])
