#!/usr/bin/env python3
#
# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import argparse
import io
import pandas as pd
import os
import sys
import tensorflow as tf
import tensorflow_decision_forests as tfdf
from joblib import load

tf.get_logger().setLevel('WARNING')
# The following lines adjust the granularity of reporting.
pd.options.display.max_rows = 10
pd.options.display.float_format = '{:.1f}'.format
root_logdir = os.path.join(os.curdir, "tf_logs")


def get_run_logdir(model):
  import time
  run_id = model + '_' + time.strftime("run_%Y_%m_%d-%H_%M_%S")
  return os.path.join(root_logdir, run_id)


def sk_predict(args):
  raw_df = pd.read_csv(filepath_or_buffer=args.file)
  test_df = extract_features(raw_df)
  model = load('/usr/local/google/home/sshrimp/Documents/sklearnmodel.joblib')
  predictions = model.predict_proba(test_df)

  if args.output:
    with open(args.output, 'w') as predictions_file:
      predictions_file.write('\n'.join([str(p[1]) for p in predictions]))


def predict(args):
  if args.file and args.input:
    raise Exception('Must provide either a file or raw input')

  # Create the model
  model = tf.keras.models.load_model(
      args.model,
      custom_objects={
          'recall_threshold_0': recall_threshold(0),
          'recall_threshold_0.01': recall_threshold(0.01),
          'recall_threshold_0.02': recall_threshold(0.02),
          'recall_threshold_0.03': recall_threshold(0.03),
          'recall_threshold_0.04': recall_threshold(0.04),
          'recall_threshold_0.05': recall_threshold(0.05),
          'recall_threshold_0.06': recall_threshold(0.06),
          'recall_threshold_0.07': recall_threshold(0.07),
          'recall_threshold_0.08': recall_threshold(0.08),
          'recall_threshold_0.09': recall_threshold(0.09),
          'recall_threshold_0.1': recall_threshold(0.1),
          'recall_threshold_0.2': recall_threshold(0.2),
          'recall_threshold_0.3': recall_threshold(0.3),
          'recall_threshold_0.4': recall_threshold(0.4),
          'recall_threshold_0.5': recall_threshold(0.5),
          'recall_threshold_0.6': recall_threshold(0.6),
          'recall_threshold_0.7': recall_threshold(0.7),
          'recall_threshold_0.8': recall_threshold(0.8),
          'recall_threshold_0.9': recall_threshold(0.9),
          'recall_threshold_1': recall_threshold(1),
          'precision_threshold_0': precision_threshold(0),
          'precision_threshold_0.01': precision_threshold(0.01),
          'precision_threshold_0.02': precision_threshold(0.02),
          'precision_threshold_0.03': precision_threshold(0.03),
          'precision_threshold_0.04': precision_threshold(0.04),
          'precision_threshold_0.05': precision_threshold(0.05),
          'precision_threshold_0.06': precision_threshold(0.06),
          'precision_threshold_0.07': precision_threshold(0.07),
          'precision_threshold_0.08': precision_threshold(0.08),
          'precision_threshold_0.09': precision_threshold(0.09),
          'precision_threshold_0.1': precision_threshold(0.1),
          'precision_threshold_0.2': precision_threshold(0.2),
          'precision_threshold_0.3': precision_threshold(0.3),
          'precision_threshold_0.4': precision_threshold(0.4),
          'precision_threshold_0.5': precision_threshold(0.5),
          'precision_threshold_0.6': precision_threshold(0.6),
          'precision_threshold_0.7': precision_threshold(0.7),
          'precision_threshold_0.8': precision_threshold(0.8),
          'precision_threshold_0.9': precision_threshold(0.9),
          'precision_threshold_1': precision_threshold(1),
      })

  if args.file:
    raw_df = pd.read_csv(filepath_or_buffer=args.file)
  else:
    input_data = io.StringIO(args.input)
    raw_df = pd.read_csv(filepath_or_buffer=input_data)

  test_df = extract_features(raw_df, include_label=False)

  predictions = model.predict(tfdf.keras.pd_dataframe_to_tf_dataset(test_df))
  quartiles = pd.DataFrame(predictions).quantile(
      [0, .1, .2, .3, .4, .5, .6, .7, .8, .9, 1])
  print("quartiles\n")
  for quartile in quartiles.values:
    print(quartile)

  plain_text = '\n'.join([str(prediction[0]) for prediction in predictions])
  print(plain_text)
  if args.output:
    with open(args.output, 'w') as predictions_file:
      predictions_file.write(plain_text)


def evaluate(args):
  # Create the model
  model = tf.keras.models.load_model(
      args.model,
      custom_objects={
          'recall_threshold_0': recall_threshold(0),
          'recall_threshold_0.01': recall_threshold(0.01),
          'recall_threshold_0.02': recall_threshold(0.02),
          'recall_threshold_0.03': recall_threshold(0.03),
          'recall_threshold_0.04': recall_threshold(0.04),
          'recall_threshold_0.05': recall_threshold(0.05),
          'recall_threshold_0.06': recall_threshold(0.06),
          'recall_threshold_0.07': recall_threshold(0.07),
          'recall_threshold_0.08': recall_threshold(0.08),
          'recall_threshold_0.09': recall_threshold(0.09),
          'recall_threshold_0.1': recall_threshold(0.1),
          'recall_threshold_0.2': recall_threshold(0.2),
          'recall_threshold_0.3': recall_threshold(0.3),
          'recall_threshold_0.4': recall_threshold(0.4),
          'recall_threshold_0.5': recall_threshold(0.5),
          'recall_threshold_0.6': recall_threshold(0.6),
          'recall_threshold_0.7': recall_threshold(0.7),
          'recall_threshold_0.8': recall_threshold(0.8),
          'recall_threshold_0.9': recall_threshold(0.9),
          'recall_threshold_1': recall_threshold(1),
          'precision_threshold_0': precision_threshold(0),
          'precision_threshold_0.01': precision_threshold(0.01),
          'precision_threshold_0.02': precision_threshold(0.02),
          'precision_threshold_0.03': precision_threshold(0.03),
          'precision_threshold_0.04': precision_threshold(0.04),
          'precision_threshold_0.05': precision_threshold(0.05),
          'precision_threshold_0.06': precision_threshold(0.06),
          'precision_threshold_0.07': precision_threshold(0.07),
          'precision_threshold_0.08': precision_threshold(0.08),
          'precision_threshold_0.09': precision_threshold(0.09),
          'precision_threshold_0.1': precision_threshold(0.1),
          'precision_threshold_0.2': precision_threshold(0.2),
          'precision_threshold_0.3': precision_threshold(0.3),
          'precision_threshold_0.4': precision_threshold(0.4),
          'precision_threshold_0.5': precision_threshold(0.5),
          'precision_threshold_0.6': precision_threshold(0.6),
          'precision_threshold_0.7': precision_threshold(0.7),
          'precision_threshold_0.8': precision_threshold(0.8),
          'precision_threshold_0.9': precision_threshold(0.9),
          'precision_threshold_1': precision_threshold(1),
      })

  raw_df = pd.read_csv(filepath_or_buffer=args.test_data)

  test_df = extract_features(raw_df)
  test_ds = tfdf.keras.pd_dataframe_to_tf_dataset(test_df, label="Failed")
  evaluation = model.evaluate(test_ds, return_dict=True)
  for name, value in evaluation.items():
    print("{0}: {1:.4f}".format(name, value))

  with open("plot.html", "w") as f:
    f.write(tfdf.model_plotter.plot_model(model, tree_idx=0, max_depth=1000))
    print('Plotted at %s' % os.path.abspath('plot.html'))


def train(args):
  raw_df = pd.read_csv(filepath_or_buffer=args.train_data)
  train_validate_df = extract_features(raw_df)

  # Print the first rows of the pandas DataFrame.
  print(train_validate_df.head())
  print(train_validate_df.describe())

  # Create the model
  # hyperparameter_template="benchmark_rank1"
  model = tfdf.keras.GradientBoostedTreesModel(
      #hyperparameter_template="benchmark_rank1",
      growing_strategy='BEST_FIRST_GLOBAL',
      categorical_algorithm='RANDOM',
      split_axis='AXIS_ALIGNED',
      num_trees=300,  #default 300
      shrinkage=0.07864,  #default .1
      max_depth=6,  #default 6
      l2_regularization=1.0)
  model.compile(metrics=[
      'accuracy',
      tf.keras.metrics.AUC(num_thresholds=100, name='auc'),
      recall_threshold(0),
      recall_threshold(0.01),
      recall_threshold(0.02),
      recall_threshold(0.03),
      recall_threshold(0.04),
      recall_threshold(0.05),
      recall_threshold(0.06),
      recall_threshold(0.07),
      recall_threshold(0.08),
      recall_threshold(0.09),
      recall_threshold(0.1),
      recall_threshold(0.2),
      recall_threshold(0.3),
      recall_threshold(0.4),
      recall_threshold(0.5),
      recall_threshold(0.6),
      recall_threshold(0.7),
      recall_threshold(0.8),
      recall_threshold(0.9),
      recall_threshold(1),
      precision_threshold(0),
      precision_threshold(0.01),
      precision_threshold(0.02),
      precision_threshold(0.03),
      precision_threshold(0.04),
      precision_threshold(0.05),
      precision_threshold(0.06),
      precision_threshold(0.07),
      precision_threshold(0.08),
      precision_threshold(0.09),
      precision_threshold(0.1),
      precision_threshold(0.2),
      precision_threshold(0.3),
      precision_threshold(0.4),
      precision_threshold(0.5),
      precision_threshold(0.6),
      precision_threshold(0.7),
      precision_threshold(0.8),
      precision_threshold(0.9),
      precision_threshold(1),
  ])

  train_df = train_validate_df.sample(
      frac=0.9, random_state=200)  #random state is a seed value
  if args.test_data:
    raw_df = pd.read_csv(filepath_or_buffer=args.test_data)
    test = extract_features(raw_df)
  else:
    test = train_validate_df.drop(train_df.index)

  train_ds = tfdf.keras.pd_dataframe_to_tf_dataset(train_df, label="Failed")
  test_ds = tfdf.keras.pd_dataframe_to_tf_dataset(test, label="Failed")

  tensorboard_cb = tf.keras.callbacks.TensorBoard(get_run_logdir('GBT'))
  model.fit(train_ds, callbacks=[tensorboard_cb])

  print('****EVALUATION****')
  print(model.make_inspector().evaluation())

  print('****SUMMARY****')
  print(model.summary())

  print('****training_logs****')
  for log in model.make_inspector().training_logs()[-100:]:
    print(log)

  print('****variable_importances****')
  print(model.make_inspector().variable_importances())

  model.save(args.output)

  evaluation = model.evaluate(test_ds, return_dict=True)
  print('****evaluation.items****')
  for name, value in evaluation.items():
    print("{0}: {1:.4f}".format(name, value))

  print('****predictions****')
  predictions = model.predict(test_ds)
  print(predictions)

  with open("plot.html", "w") as f:
    f.write(tfdf.model_plotter.plot_model(model, tree_idx=0, max_depth=1000))
    print('Plotted at %s' % os.path.abspath('plot.html'))


def extract_features(raw_df, include_label=True):
  training_df = pd.DataFrame()
  if 'Failed' in raw_df and include_label:
    training_df['Failed'] = raw_df['Failed'].astype(bool)
  training_df['GitDistance'] = raw_df['GitDistance'].astype(float)
  training_df['FileDistance'] = raw_df['FileDistance'].astype(float)
  training_df['OneWeekFailCount'] = raw_df['OneWeekFailCount'].astype(float)
  training_df['OneWeekRunCount'] = raw_df['OneWeekRunCount'].astype(float)
  training_df['OneMonthFailCount'] = raw_df['OneMonthFailCount'].astype(float)
  training_df['OneMonthRunCount'] = raw_df['OneMonthRunCount'].astype(float)
  training_df['SixMonthFailCount'] = raw_df['SixMonthFailCount'].astype(float)
  training_df['SixMonthRunCount'] = raw_df['SixMonthRunCount'].astype(float)
  return training_df


def precision_threshold(threshold=0.5):

  def precision(y_true, y_pred):
    """Precision metric.
        Computes the precision over the whole batch using threshold_value.
        """
    threshold_value = threshold
    # Adaptation of the "round()" used before to get the predictions.
    # Clipping to make sure that the predicted raw values are between 0 and 1.
    y_pred = tf.keras.backend.cast(
        tf.keras.backend.greater(
            tf.keras.backend.clip(y_pred, 0, 1), threshold_value),
        tf.keras.backend.floatx())
    # Compute the number of true positives. Rounding in prevention to make sure
    # we have an integer.
    true_positives = tf.keras.backend.round(
        tf.keras.backend.sum(tf.keras.backend.clip(y_true * y_pred, 0, 1)))
    # count the predicted positives
    predicted_positives = tf.keras.backend.sum(y_pred)
    # Get the precision ratio
    precision_ratio = true_positives / (
        predicted_positives + tf.keras.backend.epsilon())
    return precision_ratio

  precision.__name__ = 'precision_threshold_%s' % threshold
  return precision


def recall_threshold(threshold=0.5):

  def recall(y_true, y_pred):
    """Recall metric.
        Computes the recall over the whole batch using threshold_value.
        """
    threshold_value = threshold
    # Adaptation of the "round()" used before to get the predictions.
    # Clipping to make sure that the predicted raw values are between 0 and 1.
    y_pred = tf.keras.backend.cast(
        tf.keras.backend.greater(
            tf.keras.backend.clip(y_pred, 0, 1), threshold_value),
        tf.keras.backend.floatx())
    # Compute the number of true positives. Rounding in prevention to make sure
    # we have an integer.
    true_positives = tf.keras.backend.round(
        tf.keras.backend.sum(tf.keras.backend.clip(y_true * y_pred, 0, 1)))
    # Compute the number of positive targets.
    possible_positives = tf.keras.backend.sum(
        tf.keras.backend.clip(y_true, 0, 1))
    recall_ratio = true_positives / (
        possible_positives + tf.keras.backend.epsilon())
    return recall_ratio

  recall.__name__ = 'recall_threshold_%s' % threshold
  return recall


def main():
  arg_parser = argparse.ArgumentParser()
  arg_parser.usage = __doc__
  subparsers = arg_parser.add_subparsers()

  eval_parser = subparsers.add_parser('eval')
  eval_parser.add_argument('--model', required=True, type=str)
  eval_parser.add_argument('--test-data', required=True, type=str)
  eval_parser.set_defaults(func=evaluate)

  predict_parser = subparsers.add_parser('predict')
  predict_parser.add_argument('--file', type=str)
  predict_parser.add_argument('--input', type=str)
  predict_parser.add_argument('--model', required=True, type=str)
  predict_parser.add_argument('--output', required=False, type=str)
  predict_parser.set_defaults(func=predict)

  train_parser = subparsers.add_parser('train')
  train_parser.add_argument('--train-data', required=True, type=str)
  train_parser.add_argument('--split-train', required=False, type=bool)
  train_parser.add_argument('--test-data', required=False, type=str)
  train_parser.add_argument('--output', required=True, type=str)
  train_parser.set_defaults(func=train)

  args = arg_parser.parse_args()

  args.func(args)

  return 0


if __name__ == '__main__':
  sys.exit(main())
