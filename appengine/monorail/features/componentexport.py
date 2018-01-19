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
from features import generate_dataset

from datetime import date
from datetime import datetime
from datetime import timedelta

from framework import servlet
from framework import urls
from google.appengine.api import taskqueue
from google.appengine.api import app_identity
from framework import gcs_helpers

class ComponentTrainingDataExport(webapp2.RequestHandler):
  """Trigger a training data export task"""
  def get(self):
    logging.info("Training data export requested.")
    taskqueue.add(url=urls.COMPONENT_DATA_EXPORT_TASK,
                  method='GET',
                  queue_name='componentexport')
    logging.info("Added to task queue")

class ComponentTrainingDataExportTask(webapp2.RequestHandler):
  """Export any human-labeled ham or spam from the previous day. These
     records will be used by a subsequent task to create an updated model.
  """

  def get(self):
    logging.info("Training data export initiated.")
    bucket_name = app_identity.get_default_gcs_bucket_name()
    logging.info("Bucket name: %s", bucket_name)
    date_str = date.today().isoformat()

    #export_target_path = 'gs://%s.appspot.com/component_training_data/%s'%
    #(bucket_name, date_str)
    logging.info("Opening cloud storage")
    gcs_file = cloudstorage.open(
        '/monorail-staging.appspot.com/component_training_data/'
        + date_str + '.csv',
        content_type='text/csv', mode='w')

    logging.info("GCS file opened")

    gcs_file = generate_dataset.build_component_dataset('173.194.104.196',
                                                        'carapew',
                                                        'test',
                                                        gcs_file,
                                                        0,
                                                        time.time())

    gcs_file.close()
