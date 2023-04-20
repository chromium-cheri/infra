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
