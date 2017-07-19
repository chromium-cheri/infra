import logging
import os
import sys
import webapp2

from handlers import swarming_request
from common import request_entity
from findit import findit
from google.appengine.ext import ndb

class MainPage(webapp2.RequestHandler):
    def get(self):
        self.response.headers['Content-Type'] = 'text/plain'
        self.response.write('flake-predictor app')

        logging.error('Making ndb request entity')

        master = 'chromium.linux'
        builder = 'Android Tests'
        build_num = 43488
        step = 'unit_tests on Android'
        test = 'ChromeExpectCTReporterTest.BadCORSPreflightResponseOrigin'

        new = request_entity.Request.create_request(
            master, builder, build_num, step, test)

        logging.error('Sending Findit Request')

        response = findit.FindItAPI().triggerFlakeSwarmingTask(new)

        logging.error(response.completed)
        logging.error(response.task_id)

handlers = [
    (r'/', MainPage),
    (r'/swarming_request', swarming_request.ManageSwarmingRequests),
]

app = webapp2.WSGIApplication(handlers, debug=True)
