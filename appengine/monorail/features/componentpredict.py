# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

import httplib2
import json
import logging
import re
import settings
import sys

import cloudstorage

from framework import sql
from services import ml_helpers
from framework import jsonfeed

from features import generate_dataset

from apiclient.discovery import build
from oauth2client.client import GoogleCredentials
from apiclient.errors import Error as ApiClientError
from oauth2client.client import Error as Oauth2ClientError


class ComponentPredict(jsonfeed.JsonFeed):


  def _predict(self, instance):
    try:
      credentials = GoogleCredentials.get_application_default()
      ml_engine = build('ml', 'v1',
                        http=httplib2.Http(),
                        credentials=credentials)

      model_name = 'projects/%s/models/%s' % (
        settings.classifier_project_id, settings.component_model_name)

      best_score_index = self.get_prediction(instance, ml_engine, model_name)

      component_id = self.get_component_id(ml_engine,
                                           model_name,
                                           best_score_index)

      return {'components': [self.get_component(component_id)]}

    except (Oauth2ClientError, ApiClientError):
      logging.error('Error setting up ML Engine API: %s' % sys.exc_info()[0])


  def get_prediction(self, instance, ml_engine, model_name):

    body = {'instances': [{'inputs': instance['word_hashes']}]}

    request = ml_engine.projects().predict(name=model_name, body=body)
    response = request.execute()

    logging.info('ML Engine API response: %r' % response)

    prediction_dict = response['predictions'][0]
    scores = prediction_dict['scores']

    highest = scores.index(max(scores))
    return highest


  def get_component_id(self, ml_engine, model_name, score):

    bucket_name = settings.classifier_project_id + '-mlengine'

    model_request = ml_engine.projects().models().get(name=model_name)
    model_response = model_request.execute()
    version_name = model_response['defaultVersion']['name']

    model_full_name = 'component_trainer_' + re.search('v_(\d+)',
                                                       version_name).group(1)

    model_path = '/%s/%s/component_index.json' % (bucket_name,
                                                    model_full_name)

    logging.info('Model full name: %s' % model_path)

    gcs_file = cloudstorage.open(model_path, mode='r')

    logging.info('Index component mapping oppened')

    data = gcs_file.read()
    component_index = json.loads(data)

    component_id = component_index[str(score)]

    gcs_file.close()

    return component_id


  def get_component(self, component_id):

    con = sql.MonorailConnection()

    component_table = sql.SQLTableManager('ComponentDef')

    component_name = component_table.SelectValue(
        con,
        col='path',
        where=[('id = %s',[str(component_id)])])

    return component_name


  def HandleRequest(self, mr):

    text = mr.request.POST.items()[0][1]
    logging.info('text: %s' % text)
    clean_text = generate_dataset.clean_text(text)

    instance = ml_helpers.GenerateFeaturesRaw(
        [clean_text],
        settings.component_feature_hashes)

    prediction = self._predict(instance)
    logging.info('prediction: ' + str(prediction))
    return prediction

