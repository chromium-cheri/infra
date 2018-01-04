# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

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
from tensorflow.contrib.learn.python.learn import learn_runner
from tensorflow.contrib.learn.python.learn.estimators import run_config
from tensorflow.contrib.learn.python.learn.utils import saved_model_export_utils
from tensorflow.contrib.training.python.training import hparam

from google.cloud.storage import blob, bucket, client

import trainer.dataset
import trainer.model
import trainer.spam_helpers


def run_experiment(hparams):
  """Run training and evaluate."""
  if hparams.train_file:
    with open(hparams.train_file) as f:
      training_data, _ = trainer.spam_helpers.from_file(f)
  else:
    training_data = trainer.dataset.fetch_training_data(hparams.gcs_bucket,
      hparams.gcs_prefix)

  tf.logging.info('Training data received. Len: %d' % len(training_data))

  X, y = trainer.spam_helpers.transform_csv_to_features(training_data)
  X_train, X_test, y_train, y_test = train_test_split(X, y, test_size=0.2,
    random_state=42)

  train_input_fn = tf.estimator.inputs.numpy_input_fn(
    x=trainer.model.feature_list_to_dict(X_train),
    y=np.array(y_train),
    num_epochs=hparams.num_epochs,
    batch_size=hparams.train_batch_size,
    shuffle=True
  )
  eval_input_fn = tf.estimator.inputs.numpy_input_fn(
    x=trainer.model.feature_list_to_dict(X_test),
    y=np.array(y_test),
    num_epochs=None,
    batch_size=hparams.eval_batch_size,
    shuffle=False # Don't shuffle evaluation data
  )

  class _EvalSaverHook(tf.train.SessionRunHook):
    def end(self, session):
      print 'WHAT UP -------------------------------'
      '''
      for col in session.graph.collections:
        print 'collection', col, ':'
        print session.graph.get_collection(col)
      '''

      '''
      accuracy_variables = tf.get_collection(tf.GraphKeys.GLOBAL_VARIABLES, scope='dnn/head/metrics')
      '''
      print 'local vars:'
      with session.as_default():
        with tf.variable_scope('dnn/head/metrics'):
          variables = session.graph.get_collection('local_variables')
          for variable in variables:
            print variable
            print variable.value().eval()

      # tf.get_variable('local_variables'


  train_spec = tf.estimator.TrainSpec(train_input_fn,
    max_steps=hparams.train_steps)
  exporter = tf.estimator.FinalExporter('spam',
    trainer.model.SERVING_FUNCTIONS[hparams.export_format])
  eval_spec = tf.estimator.EvalSpec(eval_input_fn,
    steps=hparams.eval_steps,
    exporters=[exporter],
    hooks=[_EvalSaverHook()],
    name='spam-eval')

  config = tf.estimator.RunConfig()
  config = config.replace(model_dir=hparams.job_dir)

  tf.logging.info('Model dir: {}'.format(config.model_dir))

  estimator = trainer.model.build_estimator(config)

  tf.estimator.train_and_evaluate(estimator, train_spec, eval_spec)
  print 'EVAL SPEC'
  print eval_spec


def store_eval(job_dir, results):

  tf.logging.info('job_dir: %s' % job_dir)
  job_info = re.search('gs://(monorail-.+)-mlengine/(spam_trainer_\d+)',
                       job_dir)

  # Only upload eval data if this is not being run locally.
  if job_info:
    project = job_info.group(1)
    job_name = job_info.group(2)

    tf.logging.info('project: %s' % project)
    tf.logging.info('job_name: %s' % job_name)

    client_obj = client.Client(project=project)
    bucket_name = '%s-mlengine' % project
    bucket_obj = bucket.Bucket(client_obj, bucket_name)

    bucket_obj.blob = blob.Blob(job_name + '/eval_data.json', bucket_obj)
    for key, value in results[0].iteritems():
      if isinstance(value, np.float32):
        results[0][key] = value.item()

    bucket_obj.blob.upload_from_string(json.dumps(results[0]),
                                       content_type='application/json')

  else:
    tf.logging.error('Could not find bucket "%s" to output evalution to.'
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
    default=40
  )
  parser.add_argument(
    '--eval-batch-size',
    help='Batch size for evaluation steps',
    type=int,
    default=40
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
        'FATAL',
        'INFO',
        'WARN'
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
    '--export-format',
    help='The input format of the exported SavedModel binary',
    choices=['JSON'],
    default='JSON'
  )

  args = parser.parse_args()

  tf.logging.set_verbosity(args.verbosity)

  # Set C++ Graph Execution level verbosity.
  os.environ['TF_CPP_MIN_LOG_LEVEL'] = str(
    tf.logging.__dict__[args.verbosity] / 10)

  run_experiment(hparam.HParams(**args.__dict__))

  # Store a JSON blob in GCS with the results of training job (AUC of
  # precision/recall, etc).
  # TODO(CL) figure out what to do here
  # store_eval(args.job_dir, eval_results)
