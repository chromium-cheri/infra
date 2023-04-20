import flask

import redirect


redirect_app = flask.Flask(__name__)
@redirect_app.route('/p/<project_name>/issues/detail')
def issue_detail(project_name):
  if project_name == 'chromium':
    return flask.redirect('https://google.com/')
  flask.abort(404)


app = flask.Flask(__name__)
app.wsgi_app = redirect.RedirectMiddleware(app.wsgi_app, redirect_app.wsgi_app)

@app.route('/', defaults={'path': ''})
@app.route('/<path:path>')
def main(path):
  return 'Hello world from main app'

app.run()
