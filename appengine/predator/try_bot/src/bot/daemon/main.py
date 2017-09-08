# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""The main module for the try bot server."""

import base64
import json

# pylint: disable=W0403
import culprit_finder
import stackdriver_logging

import pubsub_util

SUBSCRIPTION = 'projects/predator-for-me/subscriptions/try-bot'


def main():
  messages = pubsub_util.PullMessagesFromTopic(SUBSCRIPTION, max_messages=10)
  for message in messages:
    data = json.loads(base64.b64decode(message['data']))
    stackdriver_logging.SendLog({
        'message': ('try bot starts finding culprit for '
                    'testcase %s') % data['testcase_id']}, True)

    # TODO(katesonia): Add code to find culprit here.
