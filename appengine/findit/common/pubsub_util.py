# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import base64
import json
import logging

import httplib2

from google.appengine.api import taskqueue
from google.appengine.ext import ndb
from googleapiclient import discovery
from oauth2client import client as oauth2client

from common import appengine_util
from common import constants
from common.base_handler import BaseHandler
from common.base_handler import Permission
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

def MakePubsubCallback():  # pragma: no cover
  """Creates callback for buildbucket to notify us of status changes."""
  user_data = json.dumps({'Message-Type': 'BuildbucketStatusChange'})
  return {'topic': PUBSUB_TOPIC,
          'auth_token': PUBSUB_VERIFICATION_TOKEN,
          'user_data': user_data}

class PubsubPush(BaseHandler):
  PERMISSION_LEVEL = Permission.ANYONE

  def HandlePost(self):
    envelope = json.loads(self.request.params.get('data'))
    token = envelope['message']['attributes']['auth_token']
    if token != PUBSUB_VERIFICATION_TOKEN:
      return {'return_code': 400}
    build_id = envelope['message']['attributes']['build_id']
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

    if user_data['Message-Type'] == 'BuildbucketStatusChange':
      for kind in ['WfTryJobData', 'FlakeTryJobData']:
        try_job_data = ndb.Key(kind, build_id).get()
        if not try_job_data:
          continue
        if try_job_data.callback_url:
          url = try_job_data.callback_url
          target = appengine_util.GetTargetNameForModule(
              constants.WATERFALL_BACKEND)
          taskqueue.add(method='GET', url=url, target=target)
          return {}
        else:
          logging.warning('The tryjob referenced by pubsub does not have an '
                          'associated pipeline callback url.')
          # We return 200 because we don't want pubsub to retry the push.
          return {}
      logging.warning('The build is not known by findit.')
      # We return 200 because we don't want pubsub to retry the push.
      return {}
    else:
      # We raise an exception instead of accepting the push because we might be
      # an older version (than the one that sent the new message type)
      raise Exception('Unsupported message type %s' % message['Message-Type'])

