import os
import sys
import webapp2

from common import request_entity
from findit import findit
from google.appengine.ext import ndb

class SwarmRequest(webapp2.RequestHandler):
    def get(self):
        self.response.headers['Content-Type'] = 'text/plain'
        self.response.write('flake-predictor app\n\n')

        self.response.write('Making ndb request entity\n\n')

        master = 'chromium.linux'
        builder = 'Android Tests'
        build_num = 43488
        step = 'unit_tests on Android'
        test = 'ChromeExpectCTReporterTest.BadCORSPreflightResponseOrigin'

        new = request_entity.Request.create_request(
            master, builder, build_num, step, test)

        self.response.write('Sending Findit Request\n\n')

        response = findit.FindItAPI().flakeSwarmingTaskRequest(new)

        self.response.write(response['completed'])
        self.response.write(response['task_id'])
