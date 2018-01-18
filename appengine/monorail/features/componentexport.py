# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd
""" Tasks and handlers for maintaining the spam classifier model. These
    should be run via cron and task queue rather than manually.
"""

import cgi
import csv
import logging
import time
import webapp2
import cloudstorage
import json
from features.generate_dataset import build_component_dataset

from datetime import date
from datetime import datetime
from datetime import timedelta

from framework import servlet
from framework import urls
from google.appengine.api import taskqueue
from google.appengine.api import app_identity
from framework import gcs_helpers

class CTrainingDataExport(webapp2.RequestHandler):
  """Trigger a training data export task"""
  def get(self):
    print("In the first class")
    logging.info("Training data export requested.")
    print("Logged")
    taskqueue.add(url=urls.COMPONENT_DATA_EXPORT_TASK,
                  method='GET',
                  queue_name='componentexport')
    print("Added to task queue?")

class CTrainingDataExportTask(webapp2.RequestHandler):
  """Export any human-labeled ham or spam from the previous day. These
     records will be used by a subsequent task to create an updated model.
  """

  def get(self):
    print("In the second task")
    logging.info("Training data export initiated.")
    print("Task logged")
    bucket_name = app_identity.get_default_gcs_bucket_name()
    print("Bucket name gotten:")
    print(bucket_name)
    date_str = date.today().isoformat()
    print("Date string gotten")
    export_target_path = '/monorail-staging/component_training_data/' + date_str
    #export_target_path = '/%s/component_training_data/%s'
    #% (bucket_name, date_str)
    print("About to open cloud storage")
    with cloudstorage.open(export_target_path, mode='w',
        content_type=None, options=None, retry_params=None) as gcs_file:
      print("going to build dataset")
      build_component_dataset('173.194.104.196',
                                               'carapew',
                                               'test',
                                               gcs_file,
                                               0,
                                               time.time())
      print("Dataset built")

