# TODO(CL): Convert this file to use 2 spaces for indentation
import argparse
import os

import model

import tensorflow as tf
from tensorflow.contrib.learn.python.learn import learn_runner
from tensorflow.contrib.learn.python.learn.estimators import run_config
from tensorflow.contrib.learn.python.learn.utils import (
    saved_model_export_utils)
from tensorflow.contrib.training.python.training import hparam


# TODO clean up or remove this section!!!
#from google.cloud import storage
import numpy as np
# from spam_helpers import GenerateFeaturesRaw
import pandas as pd
from sklearn import cross_validation
import csv
SPAM_FEATURE_HASHES = 500 # Same as settings.py (TODO use settings.py?)
CSV_COLUMNS = ['verdict', 'subject', 'content', 'email']

"""
def get_training_data():
  ""Queries the spam export bucket in GCS and downloads all files.

  ""
  client = storage.Client()
  bucket = client.get_bucket('monorail-staging.appspot.com')
  blob_iter = bucket.list_blobs(delimiter='/', prefix='spam_training_data/')

  data = []
  for blob in blob_iter:
    print 'Reading', blob.name

    if 'csv' in blob.name:
      continue

    contents = blob.download_as_string()

    rowcount = 0
    reader = csv.DictReader(contents.split('\n'), delimiter=',', fieldnames=CSV_COLUMNS)
    for row in reader:
      if sorted(row.keys()) != sorted(CSV_COLUMNS):
        print('skipping bad row with keys', row.keys())
        continue
      rowcount += 1
      data.append(row)

    print 'Added', rowcount, 'rows'
    if len(contents):
      break

  return data
"""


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
  def _experiment_fn(run_config, hparams):
    """
    training_data = get_training_data()

    print('\n\n\n')
    print('training_data len:', len(training_data))
    print('\n\n\n')

    X = []
    y = []

    for row in training_data:
        verdict, subject, content, _ = row
        X.append(GenerateFeaturesRaw(str(subject), str(content), SPAM_FEATURE_HASHES))
        y.append(1 if verdict == 'spam' else 0)

    X_train, X_test, y_train, y_test = cross_validation.train_test_split(X, y, test_size=0.2, random_state=40)

    train_input = tf.estimator.inputs.numpy_input_fn(
        x=model.feature_list_to_dict(np.array(X_train)),
        y=np.array(y_train),
        num_epochs=None,
        shuffle=True
    )
    eval_input = tf.estimator.inputs.numpy_input_fn(
        x=model.feature_list_to_dict(np.array(X_test)),
        y=np.array(y_test),
        num_epochs=None,
        shuffle=True
    )
    """

    # local_filepath = '/usr/local/google/home/jeffcarp/monospam/all_spam_training_data.csv'
    local_filepaths = [
      # '/usr/local/google/home/jeffcarp/monospam/data/2017-09-13',
      # '/usr/local/google/home/jeffcarp/monospam/data/2017-09-14',
      # '/usr/local/google/home/jeffcarp/monospam/data/2017-09-15'
      'gs://monorail-staging-mlengine/data/spam_training_data/2017-09-14'
    ]

    train_input = lambda: model.generate_input_fn(
        hparams.train_files,
        num_epochs=hparams.num_epochs,
        batch_size=hparams.train_batch_size,
    )

    # Don't shuffle evaluation data
    eval_input = lambda: model.generate_input_fn(
        hparams.train_files, # TODO do test/train split before here?
        # hparams.eval_files,
        batch_size=hparams.eval_batch_size,
        shuffle=False
    )

    return tf.contrib.learn.Experiment(
        model.build_estimator(config=run_config),
        train_input_fn=train_input,
        eval_input_fn=eval_input,
        **experiment_args
    )
  return _experiment_fn


if __name__ == '__main__':
  parser = argparse.ArgumentParser()
  # Input Arguments
  parser.add_argument(
      '--train-files',
      help='GCS or local paths to training data',
      nargs='+',
      required=True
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
  """
  parser.add_argument(
      '--eval-files',
      help='GCS or local paths to evaluation data',
      nargs='+',
      # required=True
  )
  """
  # Training arguments
  parser.add_argument(
      '--embedding-size',
      help='Number of embedding dimensions for categorical columns',
      default=8,
      type=int
  )
  parser.add_argument(
      '--first-layer-size',
      help='Number of nodes in the first layer of the DNN',
      default=100,
      type=int
  )
  parser.add_argument(
      '--num-layers',
      help='Number of layers in the DNN',
      default=4,
      type=int
  )
  parser.add_argument(
      '--scale-factor',
      help='How quickly should the size of the layers in the DNN decay',
      default=0.7,
      type=float
  )
  parser.add_argument(
      '--job-dir',
      help='GCS location to write checkpoints and export models',
      required=True
  )

  # Argument to turn on all logging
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
      default=None,  # Use TensorFlow's default (currently, 1000 on GCS)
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

  # Set python level verbosity
  tf.logging.set_verbosity(args.verbosity)
  # Set C++ Graph Execution level verbosity
  os.environ['TF_CPP_MIN_LOG_LEVEL'] = str(
      tf.logging.__dict__[args.verbosity] / 10)

  # Run the training job
  # learn_runner pulls configuration information from environment
  # variables using tf.learn.RunConfig and uses this configuration
  # to conditionally execute Experiment, or param server code
  learn_runner.run(
      generate_experiment_fn(
          min_eval_frequency=args.min_eval_frequency,
          eval_delay_secs=args.eval_delay_secs,
          train_steps=args.train_steps,
          eval_steps=args.eval_steps,
          export_strategies=[saved_model_export_utils.make_export_strategy(
              model.SERVING_FUNCTIONS[args.export_format],
              exports_to_keep=1,
              default_output_alternative_key=None,
          )]
      ),
      run_config=run_config.RunConfig(model_dir=args.job_dir),
      hparams=hparam.HParams(**args.__dict__)
  )
