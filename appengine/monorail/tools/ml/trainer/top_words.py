# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

from __future__ import absolute_import
from __future__ import division

import os
import StringIO
import tensorflow as tf
import time

import csv
import sys
from googleapiclient import discovery
from googleapiclient import errors
from oauth2client.client import GoogleCredentials
import google
from google.cloud.storage import blob, bucket, client

import trainer.ml_helpers
import trainer.dataset


PROJECT_ID = 'monorail-staging'
TOP_WORDS = 'topwords.txt'
STOP_WORDS = 'stopwords.txt'


def fetch_stop_words(objects):
  request = objects.get_media(bucket=PROJECT_ID + '-mlengine',
                              object=STOP_WORDS)
  response = trainer.dataset.make_api_request(request)
  stop_words = response.split()
  return stop_words


def fetch_training_csv(filepath, objects, b):
  request = objects.get_media(bucket=b, object=filepath)
  return trainer.dataset.make_api_request(request)


def GenerateTopWords(objects, word_dict):
  stop_words = fetch_stop_words(objects)
  sorted_words = sorted(word_dict, key=word_dict.get, reverse=True)

  top_words = []
  index = 0

  while len(top_words) < trainer.ml_helpers.COMPONENT_FEATURE_HASHES:
    if sorted_words[index] not in stop_words:
      top_words.append(sorted_words[index])
    index += 1

  return top_words


def make_top_words_list():
  """ Returns the top (most common) words in the entire dataset for component
  prediction. If a file is already stored in GCS containing these words, the
  words from the file are simply returned. Otherwise, the most common words are
  determined and written to GCS, before being returned.

  Returns:
    A list of the most common words in the dataset (the number of them
    determined by ml_helpers.COMPONENT_FEATURE_HASHES).
  """

  credentials = GoogleCredentials.get_application_default()
  storage = discovery.build('storage', 'v1', credentials=credentials)
  objects = storage.objects()

  project_bucket = PROJECT_ID + '-mlengine'
  request = objects.list(bucket=project_bucket, prefix=TOP_WORDS)
  response = trainer.dataset.make_api_request(request)

  print(response)
  if 'items' in response:
    request = objects.get_media(bucket=project_bucket, object=TOP_WORDS)
    return trainer.dataset.make_api_request(request).split()
  else:
    client_obj = client.Client(project=PROJECT_ID)
    bucket_obj = bucket.Bucket(client_obj, project_bucket)

    bucket_obj.blob = google.cloud.storage.blob.Blob('/' + STOP_WORDS,
                                                     bucket_obj)

    storage_bucket = PROJECT_ID + '.appspot.com'
    request = objects.list(bucket=storage_bucket,
                           prefix='component_training_data')
    response = trainer.dataset.make_api_request(request)

    items = response.get('items')
    csv_filepaths = [b.get('name') for b in items]

    final_string = ''

    for word in parse_words(csv_filepaths, objects, storage_bucket):
      final_string += word + "\n"

    bucket_obj.blob = google.cloud.storage.blob.Blob(TOP_WORDS, bucket_obj)
    bucket_obj.blob.upload_from_string(final_string,
                                       content_type='text/plain')
    return final_string.split()


def parse_words(files, objects, b):
  word_dict = {}

  csv.field_size_limit(sys.maxsize)
  for filepath in files:
    media = fetch_training_csv(filepath, objects, b)

    for row in csv.reader(StringIO.StringIO(media)):
      _, content = row
      words = content.split()

      for word in words:
        if word in word_dict:
          word_dict[word] += 1
        else:
          word_dict[word] = 0

  top_words = GenerateTopWords(objects, word_dict)
  return top_words
