# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import base64
import json

import httplib2

from google.appengine.api import urlfetch
from google.appengine.ext import ndb
from googleapiclient import discovery
from oauth2client import client as oauth2client

from common.base_handler import BaseHandler
from model.base_try_job_data import BaseTryJobData

PUBSUB_SCOPES = [
    'https://www.googleapis.com/auth/pubsub',
]

# TODO(robertocn): This should be replaced with a value from datastore.
PUBSUB_VERIFICATION_TOKEN = 'https://goo.gl/yYhr29'
PUBSUB_TOPIC = 'projects/findit-for-me/topics/jobs'

def CreatePubSubClient():  # pragma: no cover.
  credentials = oauth2client.GoogleCredentials.get_application_default()
  if credentials.create_scoped_required():
    credentials = credentials.create_scoped(PUBSUB_SCOPES)
  http = httplib2.Http()
  credentials.authorize(http)
  return discovery.build('pubsub', 'v1', http=http)


def PublishMessagesToTopic(messages_data, topic):  # pragma: no cover.
  messages = []
  for message_data in messages_data:
    messages.append({'data': base64.b64encode(message_data)})
  return CreatePubSubClient().projects().topics().publish(
      topic=topic, body={'messages': messages}).execute()

def MakePubsubCallback():
  """Creates callback for buildbucket to notify us of status changes."""
  user_data = json.dumps({'Message-Type': 'BuildbucketStatusChange'})
  return {'topic': PUBSUB_TOPIC,
          'auth_token': PUBSUB_VERIFICATION_TOKEN,
          'user_data': user_data}

class PubsubPush(BaseHandler):
  def HandlePost(self):
    token = self.request.args.get('token', '')
    if token != PUBSUB_VERIFICATION_TOKEN:
      return 'Invalid Request', 400
    envelope = json.loads(self.request.data.decode('utf-8'))
    payload = base64.b64decode(envelope['message']['data'])

    # Expected payload format:
    # json.dumps({
    #   'build_id': '123412342130498',  # Buildbucket id
    #   'user_data': json.dumps({
    #       'Message-Type': 'BuildbucketStatusChange'}),
    #       # Plus any data from MakePubsubCallback
    #   })
    message = json.loads(payload)
    user_data = json.loads(message['user_data'])
    build_id = message['build_id']

    if user_data['Message-Type'] == 'BuildbucketStatusChange':
      # CHAN: Review this block.
      for kind in ['WfTryJobData', 'FlakeTryJobData']:
        try_job_data = ndb.Key(kind, build_id).get()
        if not try_job_data:
          continue
        if try_job_data.callback_url:
          urlfetch.fetch(try_job_data.callback_url)
          return {}
        else:  # pragma: no cover
          raise Exception('The tryjob referenced by pubsub does not have an '
                          'associated pipeline callback url.')
      return {}
    else:  # pragma: no cover
      raise Exception('Unsupported message type %s' % message['Message-Type'])

