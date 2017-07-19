import logging
import os
import sys
import webapp2

sys.path.insert(0, os.path.join(
  os.path.dirname(os.path.dirname(__file__)), 'third_party'))

from common import request_entity
from findit import findit
from google.appengine.ext import ndb

class ManageSwarmingRequests(webapp2.RequestHandler):
  def get(self):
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
