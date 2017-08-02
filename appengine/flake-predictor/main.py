import webapp2

from dataflow.fetch_initial_data import FetchInitialDataHandler

class MainPage(webapp2.RequestHandler):
    def get(self):
        self.response.headers['Content-Type'] = 'text/plain'
        self.response.write('flake-predictor app')

app = webapp2.WSGIApplication([
    ('/', MainPage),
    ('/trigger_pipeline', FetchInitialDataHandler)
], debug=True)
