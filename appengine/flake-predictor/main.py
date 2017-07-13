import webapp2

from google.appengine.api import app_identity

class MainPage(webapp2.RequestHandler):
    def get(self):
        self.response.headers['Content-Type'] = 'text/plain'
        self.response.write('flake-predictor app')


app = webapp2.WSGIApplication([
    ('/', MainPage),
], debug=True)
