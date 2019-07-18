# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

from __future__ import absolute_import
from __future__ import division
from __future__ import print_function

import argparse
import json
import os
import re

import numpy as np
import tensorflow as tf
from googleapiclient import discovery
from googleapiclient import errors
from oauth2client.client import GoogleCredentials
from sklearn.model_selection import train_test_split
from tensorflow.estimator import RunConfig

from google.cloud.storage import blob, bucket, client

import trainer.dataset
import trainer.model
import trainer.ml_helpers
import trainer.top_words
import logging


INPUT_COLUMN = {
  'component': {'key': 'word_features', 'shape': (5000,)},
  'spam': {'key': 'word_hashes', 'shape': (500,)}
}

def make_input_fn(trainer_type, features, targets,
  num_epochs=None, shuffle=True, batch_size=128):
  """
  Generate input function for training ans testing.
  """
  def _input_fn():
    def gen():
      for feature, target in zip(features, targets):
        yield feature[INPUT_COLUMN[trainer_type]['key']], target

    dataset = tf.data.Dataset.from_generator(gen, (tf.float64, tf.int32),
      output_shapes=(INPUT_COLUMN[trainer_type]['shape'], ()))
    dataset = dataset.map(lambda x,y: 
      ({INPUT_COLUMN[trainer_type]['key']: x}, y))
    if shuffle:
      dataset = dataset.shuffle(buffer_size=batch_size * 10)
    dataset = dataset.repeat(num_epochs).batch(batch_size)
    return dataset
  return _input_fn

def train_and_evaluate_model(config, hparams):
  """

  Args:
  trainer_type: 'spam' or 'component',
  train_steps, eval_steps
  train_file: string of train file name

  """
  if hparams['train_file']:
    with open(hparams['train_file']) as f:
      if hparams['trainer_type'] == 'spam':
        contents, labels, _ = trainer.ml_helpers.spam_from_file(f)
      else:
        contents, labels = trainer.ml_helpers.component_from_file(f)
  else:
    contents, labels = trainer.dataset.fetch_training_data(
      hparams['gcs_bucket'],
      hparams['gcs_prefix'],
      hparams['trainer_type'])

  logger.info('Training data received. Len: %d' % len(contents))

  if hparams['trainer_type'] == 'spam':
    features, targets = trainer.ml_helpers \
      .transform_spam_csv_to_features(contents, labels)
  else:
    top_list = trainer.top_words.make_top_words_list(hparams['job_dir'])
    features, targets, index_to_component = trainer.ml_helpers \
      .transform_component_csv_to_features(contents, labels, top_list)

  logger.info('Features generated')
  features_train, features_test, targets_train, targets_test = train_test_split(
      features, targets, test_size=0.2, random_state=42)

  estimator = trainer.model.build_estimator(
                                    config=config,
                                    job_dir=hparams['job_dir'],
                                    trainer_type=hparams['trainer_type'],
                                    class_count=len(set(labels)))
  exporter = tf.estimator.FinalExporter(name='saved_model',
    serving_input_receiver_fn=trainer.model \
      .generate_json_serving_input_fn(features))

  train_spec = tf.estimator.TrainSpec(
    input_fn=make_input_fn(hparams['trainer_type'],
    features_train, targets_train, num_epochs=1000),
    max_steps=hparams['train_steps'])
  eval_spec = tf.estimator.EvalSpec(
    input_fn=make_input_fn(hparams['trainer_type'],
    features_test, targets_test, shuffle=False),
    exporters=exporter, steps=hparams['eval_steps'])

  if hparams['trainer_type'] == 'component':
      store_component_conversion(hparams['job_dir'], index_to_component)

  result = tf.estimator.train_and_evaluate(estimator, train_spec, eval_spec)
  print(result)
  result[1][0].save()
  return result

def store_component_conversion(job_dir, data):

  logger.info('job_dir: %s' % job_dir)
  job_info = re.search('gs://(monorail-.+)-mlengine/(component_trainer_\d+)',
                       job_dir)

  # Check if training is being done on GAE or locally.
  if job_info:
    project = job_info.group(1)
    job_name = job_info.group(2)

    client_obj = client.Client(project=project)
    bucket_name = '%s-mlengine' % project
    bucket_obj = bucket.Bucket(client_obj, bucket_name)

    bucket_obj.blob = blob.Blob(job_name + '/component_index.json', bucket_obj)

    bucket_obj.blob.upload_from_string(json.dumps(data),
                                       content_type='application/json')

  else:
    paths = job_dir.split('/')
    for y, _ in enumerate(list(range(1, len(paths))), 1):
      if not os.path.exists("/".join(paths[:y+1])):
        os.makedirs('/'.join(paths[:y+1]))
    with open(job_dir + '/component_index.json', 'w') as f:
      f.write(json.dumps(data))


def store_eval(job_dir, results):

  logger.info('job_dir: %s' % job_dir)
  job_info = re.search('gs://(monorail-.+)-mlengine/(spam_trainer_\d+)',
                       job_dir)

  # Only upload eval data if this is not being run locally.
  if job_info:
    project = job_info.group(1)
    job_name = job_info.group(2)

    logger.info('project: %s' % project)
    logger.info('job_name: %s' % job_name)

    client_obj = client.Client(project=project)
    bucket_name = '%s-mlengine' % project
    bucket_obj = bucket.Bucket(client_obj, bucket_name)

    bucket_obj.blob = blob.Blob(job_name + '/eval_data.json', bucket_obj)
    for key, value in results[0].items():
      if isinstance(value, np.float32):
        results[0][key] = value.item()

    bucket_obj.blob.upload_from_string(json.dumps(results[0]),
                                       content_type='application/json')

  else:
    logger.error('Could not find bucket "%s" to output evalution to.'
                     % job_dir)


if __name__ == '__main__':
  parser = argparse.ArgumentParser()

  # Input Arguments
  parser.add_argument(
    '--train-file',
    help='GCS or local path to training data',
  )
  parser.add_argument(
    '--gcs-bucket',
    help='GCS bucket for training data.',
  )
  parser.add_argument(
    '--gcs-prefix',
    help='Training data path prefix inside GCS bucket.',
  )
  parser.add_argument(
    '--num-epochs',
    help="""\
    Maximum number of training data epochs on which to train.
    If both --max-steps and --num-epochs are specified,
    the training job will run for --max-steps or --num-epochs,
    whichever occurs first. If unspecified will run for --max-steps.\
    """,
    type=int,
  )
  parser.add_argument(
    '--train-batch-size',
    help='Batch size for training steps',
    type=int,
    default=128
  )
  parser.add_argument(
    '--eval-batch-size',
    help='Batch size for evaluation steps',
    type=int,
    default=128
  )

  # Training arguments
  parser.add_argument(
    '--job-dir',
    help='GCS location to write checkpoints and export models',
    required=True
  )

  # Logging arguments
  parser.add_argument(
    '--verbosity',
    choices=[
        'DEBUG',
        'ERROR',
        'CRITICAL',
        'INFO',
        'WARNING'
    ],
    default='INFO',
  )

  # Experiment arguments
  parser.add_argument(
    '--eval-delay-secs',
    help='How long to wait before running first evaluation',
    default=10,
    type=int
  )
  parser.add_argument(
    '--min-eval-frequency',
    help='Minimum number of training steps between evaluations',
    default=None,  # Use TensorFlow's default (currently, 1000)
    type=int
  )
  parser.add_argument(
    '--train-steps',
    help="""\
    Steps to run the training job for. If --num-epochs is not specified,
    this must be. Otherwise the training job will run indefinitely.\
    """,
    type=int
  )
  parser.add_argument(
    '--eval-steps',
    help='Number of steps to run evalution for at each checkpoint',
    default=100,
    type=int
  )
  parser.add_argument(
    '--trainer-type',
    help='Which trainer to use (spam or component)',
    choices=['spam', 'component'],
    required=True
  )

  args = parser.parse_args()

  logger = logging.getLogger()
  logger.setLevel(getattr(logging, args.verbosity))

  # Set C++ Graph Execution level verbosity.
  os.environ['TF_CPP_MIN_LOG_LEVEL'] = str(
    getattr(logging, args.verbosity) / 10)

  # Run the training job
  # learn_runner pulls configuration information from environment
  # variables using tf.learn.RunConfig and uses this configuration
  # to conditionally execute Experiment, or param server code.
  eval_results = train_and_evaluate_model(
    config=RunConfig(model_dir=args.job_dir),
    hparams=vars(args))
  '''

  # Store a json blob in GCS with the results of training job (AUC of
  # precision/recall, etc).
  #if args.trainer_type == 'spam':
    #store_eval(args.job_dir, eval_results)
  '''