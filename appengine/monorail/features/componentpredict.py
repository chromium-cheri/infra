# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

""" Set of functions for detaling with spam reports.
"""

import collections
import httplib2
import json
import logging
import re
import settings
import sys

from collections import defaultdict
from features import filterrules_helpers
from framework import sql
from infra_libs import ts_mon
from services import ml_helpers
from framework import jsonfeed

from features import generate_dataset

#from google.cloud.storage import blob, bucket, client

from apiclient.discovery import build
from oauth2client.client import GoogleCredentials
from apiclient.errors import Error as ApiClientError
from oauth2client.client import Error as Oauth2ClientError


class ComponentPredict(jsonfeed.JsonFeed):

  '''
  def __init__(self):

    self.ml_engine = None
    try:
      credentials = GoogleCredentials.get_application_default()
      self.ml_engine = build('ml', 'v1',
                             http=httplib2.Http(),
                             credentials=credentials)
    except (Oauth2ClientError, ApiClientError):
      logging.error("Error setting up ML Engine API: %s" % sys.exc_info()[0])
  '''


  def _predict(self, instance):
    try:
      credentials = GoogleCredentials.get_application_default()
      ml_engine = build('ml', 'v1',
                        http=httplib2.Http(),
                        credentials=credentials)

      model_name = 'projects/%s/models/%s' % (
        settings.classifier_project_id, settings.component_model_name)
      body = {'instances': [{"inputs": instance["word_hashes"]}]}
      request = ml_engine.projects().predict(name=model_name, body=body)
      response = request.execute()
      logging.info('ML Engine API response: %r' % response)

      #Will update this later to use cloudstorage
      #model_request = ml_engine.projects().models().get(name=model_name)
      #model_response = model_request.execute()

      #version_name = model_response['defaultVersion']['name']

      #model_full_name = 'component_trainer_' + re.search("v_(\d+)",
      #                                           version_name).group(1)

      #prediction_dict = response['predictions'][0]
      #scores = prediction_dict['scores']
      #client_obj = client.Client(project=settings.classifer_project_id)
      #bucket_name = '%s-mlengine' % settings.classifier_project_id
      #bucket_obj = bucket.Bucket(client_obj, bucket_name)

      #bucket_obj.blob = blob.Blob('%s/component_index.json'
      #                          % model_full_name, bucket_obj)
      #component_index = bucket_obj.blob.download_as_string()
      #component_index_dict = json.loads(component_index)

      #highest = scores.index(max(scores))

      #component_id = component_index_dict[str(highest)]

      component_id = 20705704
      return json.dumps({'components': [self.get_component(component_id)]})

    except (Oauth2ClientError, ApiClientError):
      logging.error("Error setting up ML Engine API: %s" % sys.exc_info()[0])

  def get_component(self, component_id):
    con = sql.MonorailConnection()

    component_table = sql.SQLTableManager('ComponentDef')

    component_name = component_table.SelectValue(
        con,
        col='path',
        where=[('id = %s',[str(component_id)])])

    return component_name


  def HandleRequest(self, text):

    clean_text = generate_dataset.clean_text(text)

    instance = ml_helpers.GenerateFeaturesRaw([clean_text],
                                              settings.component_feature_hashes)

    return self._predict(instance)

