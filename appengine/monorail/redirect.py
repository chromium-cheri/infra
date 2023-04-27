# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Redirect Middleware for Monorail.

Run the redirect app before get traffic into main monorail app.
"""

import flask

class RedirectMiddleware(object):

  def __init__(self, main_app, redirect_app):
    self._main_app = main_app
    self._redirect_app = redirect_app

  def __call__(self, environ, start_response):
    # Run the redirect app first.
    response = flask.Response.from_app(self._redirect_app, environ)
    if response.status_code == 404:
      # If it returns 404, run the main app.
      return self._main_app(environ, start_response)
    # Otherwise, return the response from the redirect app.
    app_iter, status, headers = response.get_wsgi_response(environ)
    start_response(status, headers)
    return app_iter


def GenerateRedirectApp():
  redirect_app = flask.Flask(__name__)

  @redirect_app.before_request
  def PreCheckHandler(): # pylint: disable=unused-argument
    # Should not redirect away from monorail if param set.
    r = flask.request
    no_redirect = r.args.get('no_tracker_redirect', 0, type=int)
    if no_redirect == 1:
      flask.abort(404)

  @redirect_app.route('/p/<string:project_name>/issues/')
  @redirect_app.route('/p/<string:project_name>/issues/list/')
  def issue_list(): # pylint: disable=unused-argument
    # TODO(yuxuanch): Add project redirect logic
    flask.abort(404)

  @redirect_app.route('/p/<string:project_name>/issues/detail')
  def issue_detail(): # pylint: disable=unused-argument
    # TODO(yuxuanch): Add issue redirect logic
    flask.abort(404)

  @redirect_app.route('/p/<string:project_name>/issues/entry')
  @redirect_app.route('/p/<string:project_name>/issues/entry_new')
  def issue_create(): # pylint: disable=unused-argument
    # TODO(yuxuanch): Add create new issue redirect logic
    flask.abort(404)

  return redirect_app
