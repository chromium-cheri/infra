# Copyright (c) 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import webapp2


class BaseHandler(webapp2.RequestHandler):
  """Provide a cached Jinja environment to each request."""

  def __init__(self, *args, **kwargs):
    webapp2.RequestHandler.__init__(self, *args, **kwargs)

  @staticmethod
  def jinja2_factory(app):
    template_dir = os.path.abspath(
        os.path.join(os.path.dirname(__file__), 'templates'))
    config = {'template_path': template_dir}
    jinja = jinja2.Jinja2(app, config=config)
    return jinja

  @webapp2.cached_property
  def jinja2(self):
    # Returns a Jinja2 renderer cached in the app registry.
    return jinja2.get_jinja2(app=self.app, factory=BaseHandler.jinja2_factory)

  def render_response(self, _template, **context):
    # Renders a template and writes the result to the response.
    rv = self.jinja2.render_template(_template, **context)
    self.response.write(rv)


class UserPage(BaseHandler):
  def get(self):
    context = {'title': 'User Page' }
    self.render_response('user.html', **context)


class MainPage(BaseHandler):
  def get(self):
    # TODO: redirect to signed in user... what if not signed in?
    self.redirect('/hinoka@chromium.org')


class BadgePage(BaseHandler):
  def get(self):
    context = {'title': 'Badge Details' }
    self.render_response('badge.html', **context)

class Update(BaseHandler)
  """Update badge data.

  The expected format is:
  [
    {
      "badge_name": <str>,
      "level_1": <int>,     # Optional
      "level_2": <int>,     # Optional
      "level_3": <int>,     # Optional
      "ascending": <bool>,  # Optional
      "title": <str>,       # Optional
      "description": <str>, # Optional
      "icon": <str>,        # URI, Optional
      "data": {
        {
          "email": <str>,
          "value": <int>,
        }
      }
    }
  ]
  """
  def post(self):
    data = self.request.POST.getone('data')
    if not data:
      self.response.set_status(400)
      self.response.write('no data given')
      return
    o = json.loads(data)
    for badge in o:
      process_badge(badge)

  @staticmethod
  def update_badge_entity(badge):
    name = badge['name']
    level_1 = badge.get('level_1', None)
    level_2 = badge.get('level_2', None)
    level_3 = badge.get('level_3', None)
    ascending = badge.get('ascending', None)
    title = badge.get('title', None)
    description = badge.get('description', None)
    icon = badge.get('icon', None)
    b = Badge.get_by_id(id=name)
    if not b:
      b = Badge(id=name, badge_name=name)
    if level_1 is not None:
      b.level_1 = level_1
    if level_2 is not None:
      b.level_2 = level_2
    if level_3 is not None:
      b.level_3 = level_3
    if ascending is not None:
      b.ascending = ascending
    if title is not None:
      b.title = title
    if description is not None:
      b.description = description
    if b.icon is not None:
      b.icon = icon
    b.put()
    return b

  @staticmethod
  def update_user_data(badge, b):
    data = badge.get('data', [])
    for item in data:
      email = data['email']
      value = int(data['value'])  # JSON might turn it into a float.
      uid = '%s:%s' % (badge_name, email)
      d = UserData(id=uid).get()
      if not d.visible:
        continue
      d = UserData(
          badge_name=b.badge_name, email=email, value=value,
          visible=True, id=uid)
      d.put()

  @staticmethod
  def update_badge(badge):
    b = update_badge_entity(badge)
    update_user_data(badge, b)

app = webapp2.WSGIApplication([
    (r'/([a-z0-9]+@[.a-z]+)', UserPage),
    (r'/b/([a-z0-9]+)', BadgePage),
    (r'/admin/update', Update),
    ('/', MainPage),
])


