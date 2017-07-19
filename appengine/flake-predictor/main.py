import webapp2

from handlers import swarming_request

handlers = [
    (r'/', swarming_request.SwarmRequest),
]

app = webapp2.WSGIApplication(handlers, debug=True)
