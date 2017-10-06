# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

import argparse
import csv
import os

import trainer.model
from trainer.spam_helpers import GenerateFeaturesRaw

import numpy as np
from sklearn.model_selection import train_test_split
import tensorflow as tf
from tensorflow.contrib.learn.python.learn import learn_runner
from tensorflow.contrib.learn.python.learn.estimators import run_config
from tensorflow.contrib.learn.python.learn.utils import saved_model_export_utils
from tensorflow.contrib.training.python.training import hparam


def fetch_training_data():
  # EXPERIMENTING WITH WHETHER WE CAN ACCESS GCLOUD HERE
  from oauth2client.client import GoogleCredentials
  from googleapiclient import discovery
  from googleapiclient import errors
  import StringIO

  # BUCKET='monorail-staging-mlengine'
  # PREFIX='data/spam_training_data'

  # BUCKET='monorail-prod.appspot.com'
  BUCKET='monorail-staging.appspot.com'
  PREFIX='spam_training_data'

  credentials = GoogleCredentials.get_application_default()
  storage = discovery.build('storage', 'v1', credentials=credentials)
  objects = storage.objects()
  request = objects.list(bucket=BUCKET, prefix=PREFIX)
  csv_filepaths = []

  def fetch_training_csv(filepath):
    print('Fetching CSV: %s' % filepath)
    request = objects.get_media(bucket=BUCKET, object=filepath)
    try:
      media = request.execute()
    except errors.HttpError, err:
      print('There was an error fetching. Details:')
      print(err._get_reason())
      raise
    file = StringIO.StringIO(media)
    rows = []
    skipped_rows = 0
    for row in csv.reader(file):
      if len(row) != len(trainer.model.CSV_COLUMNS):
        # print('Skipping row with incorrect num columns: %r' % row)
        skipped_rows += 1
        continue
      rows.append(row)
    if skipped_rows:
      print('Skipped %d rows' % skipped_rows)
    if len(rows):
      print('Appending %d training rows' % len(rows))
    return rows

  try:
    response = request.execute()
    items = response.get('items')
    csv_filepaths = [blob.get('name') for blob in items]
  except errors.HttpError, err:
    print('There was an error fetching CSV metadata. Details:')
    print(err._get_reason())
    raise

  training_data = []
  for filepath in csv_filepaths:
    training_data.extend(fetch_training_csv(filepath))

    # quicken feedback loop for testing
    if len(training_data) > 1:
      break

  return training_data


def transform_csv_to_features(csv_training_data):
  X = []
  y = []
  for row in csv_training_data:
      verdict, subject, content, _ = row
      X.append(GenerateFeaturesRaw(str(subject), str(content), trainer.model.SPAM_FEATURE_HASHES))
      y.append(1 if verdict == 'spam' else 0)
  return X, y


def generate_experiment_fn(**experiment_args):
  """Create an experiment function.

  Args:
    experiment_args: keyword arguments to be passed through to experiment
      See `tf.contrib.learn.Experiment` for full args.
  Returns:
    A function:
      (tf.contrib.learn.RunConfig, tf.contrib.training.HParams) -> Experiment

    This function is used by learn_runner to create an Experiment which
    executes model code provided in the form of an Estimator and
    input functions.
  """
  def _experiment_fn(config, hparams):
    if hparams.train_file:
      rows = []
      with open(hparams.train_file) as f:
        for row in csv.reader(f):
          if len(row) != len(trainer.model.CSV_COLUMNS):
            continue
          rows.append(row)

      training_data = rows
    else:
      training_data = fetch_training_data()

    print('TRAINING DATA len %d' % len(training_data))

    X, y = transform_csv_to_features(training_data)
    X_train, X_test, y_train, y_test = train_test_split(X, y, test_size=0.2, random_state=42)

    print(trainer.model.feature_list_to_dict(np.array(X_train)))

    train_input_fn = tf.estimator.inputs.numpy_input_fn(
      x=trainer.model.feature_list_to_dict(np.array(X_train)),
      y=np.array(y_train),
      num_epochs=hparams.num_epochs,
      batch_size=hparams.eval_batch_size,
      shuffle=True
    )
    eval_input_fn = tf.estimator.inputs.numpy_input_fn(
      x=trainer.model.feature_list_to_dict(np.array(X_test)),
      y=np.array(y_test),
      num_epochs=None,
      batch_size=hparams.eval_batch_size,
      shuffle=False # Don't shuffle evaluation data
    )

    return tf.contrib.learn.Experiment(
      trainer.model.build_estimator(config=config),
      train_input_fn=train_input_fn,
      eval_input_fn=eval_input_fn,
      **experiment_args
    )
  return _experiment_fn


if __name__ == '__main__':
  parser = argparse.ArgumentParser()

  # Input Arguments
  parser.add_argument(
    '--train-file',
    help='GCS or local path to training data',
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
    choices=['JSON', 'CSV', 'EXAMPLE'],
    default='JSON'
  )

  args = parser.parse_args()

  tf.logging.set_verbosity(args.verbosity)

  # Set C++ Graph Execution level verbosity.
  os.environ['TF_CPP_MIN_LOG_LEVEL'] = str(
    tf.logging.__dict__[args.verbosity] / 10)

  # Run the training job
  # learn_runner pulls configuration information from environment
  # variables using tf.learn.RunConfig and uses this configuration
  # to conditionally execute Experiment, or param server code.
  learn_runner.run(
    generate_experiment_fn(
      min_eval_frequency=args.min_eval_frequency,
      eval_delay_secs=args.eval_delay_secs,
      train_steps=args.train_steps,
      eval_steps=args.eval_steps,
      export_strategies=[saved_model_export_utils.make_export_strategy(
        trainer.model.SERVING_FUNCTIONS[args.export_format],
        exports_to_keep=1,
        default_output_alternative_key=None,
      )]
    ),
    run_config=run_config.RunConfig(model_dir=args.job_dir),
    hparams=hparam.HParams(**args.__dict__)
  )
