#!/usr/bin/env python
"""
"""

import argparse
import errno
import json
import logging
import os
import sys
import requests

monorail_dir = os.path.dirname(os.path.abspath(__file__ + '/..'))
third_party_path = os.path.join(monorail_dir, 'third_party')
if third_party_path not in sys.path:
  sys.path.insert(0, third_party_path)

from google.oauth2 import id_token
from google.auth.transport import requests as google_requests

# id_token.fetch_id_token looks inside GOOGLE_APPLICATION_CREDENTIALS to fetch
# service account credentials.
os.environ['GOOGLE_APPLICATION_CREDENTIALS'] = 'service-account-key.json'

import httplib2
from oauth2client.client import GoogleCredentials

def make_test(service, method, json_body, args):
    """
    python v3_test_call.py monorail.v3.Issues GetIssue '{"name": "projects/monorail/issues/404"}'
    """

    request = google_requests.Request()
    target_audience = 'https://api-dot-monorail-prod.appspot.com/'
    token = id_token.fetch_id_token(request, target_audience)
    #logging.info('id token %r' % token)

    headers = {
        'Authorization': 'Bearer %s' % token,
        'Content-Type': 'application/json',
        'Accept': 'application/json',
    }

    base = 'https://api-dot-monorail-dev.appspot.com/prpc'
    url = "%s/%s/%s" % (base, service, method)


    body = json.loads(json_body)
    resp = requests.post(url, json=body, headers=headers)
    logging.info(resp)

    request = google_requests.Request()
    id_info = id_token.verify_oauth2_token(token, request)
    logging.info('id_info %s' % id_info)

    credentials = GoogleCredentials.from_stream(args.service_account)
    logging.info('chicken')
    logging.info('Will request as user %r', credentials.service_account_email)
    logging.info('Will request as user %r', credentials.client_id)



if __name__ == '__main__':
  parser = argparse.ArgumentParser(description='Process some integers.')
  parser.add_argument('service', help='pRPC service name.')
  parser.add_argument('method', help='pRPC method name.')
  parser.add_argument('json_body', help='pRPC HTTP body in valid JSON.')
  parser.add_argument(
      '--service-account', help='Service account credentials JSON file name.')
  args = parser.parse_args()
  log_level = logging.INFO
  logging.basicConfig(format='%(levelname)s: %(message)s', level=log_level)

  make_test(args.service, args.method, args.json_body, args)
