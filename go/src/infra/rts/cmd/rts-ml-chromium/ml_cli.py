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
import numpy as np
from joblib import dump, load

tf.get_logger().setLevel('WARNING')
# The following lines adjust the granularity of reporting.
pd.options.display.max_rows = 10
pd.options.display.float_format = '{:.1f}'.format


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
  model = tf.keras.models.load_model(args.model)

  if args.file:
    raw_df = pd.read_csv(filepath_or_buffer=args.file)
  else:
    input_data = io.StringIO(args.input)
    raw_df = pd.read_csv(filepath_or_buffer=input_data)

  test_df = extract_features(
      raw_df, git_average=9.646916, file_average=8.132202)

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
  model = tf.keras.models.load_model(args.model)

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
  training_df = extract_features(raw_df)

  # Print the first rows of the pandas DataFrame.
  print(training_df.head())
  print(training_df.describe())

  train_df = training_df.sample(
      frac=0.9, random_state=200)  #random state is a seed value
  validation = training_df.drop(train_df.index)

  # Create the model
  model = tf.keras.models.Sequential()
  feature_columns = []
  feature_columns.append(tf.feature_column.numeric_column("GitDistance"))
  feature_columns.append(tf.feature_column.numeric_column("FileDistance"))
  #feature_columns.append(tf.feature_column.numeric_column("SixMonthRunCount"))
  #feature_columns.append(tf.feature_column.numeric_column("SixMonthFailCount"))
  #feature_columns.append(tf.feature_column.numeric_column("OneMonthRunCount"))
  #feature_columns.append(tf.feature_column.numeric_column("OneMonthFailCount"))
  feature_columns.append(tf.feature_column.numeric_column("OneWeekFailRate"))
  feature_layer = tf.keras.layers.DenseFeatures(feature_columns)
  model.add(feature_layer)
  model.add(
      tf.keras.layers.Dense(units=1, activation='sigmoid', input_shape=(1,)))
  model.compile(
      optimizer='adam',
      loss='binary_crossentropy',
      metrics=[tf.keras.metrics.AUC(num_thresholds=100, name='auc')])

  features = {name: np.array(value) for name, value in train_df.items()}
  label = np.array(features.pop("Failed"))

  validation_features = {
      name: np.array(value) for name, value in validation.items()
  }
  validation_label = np.array(validation_features.pop("Failed"))

  model.fit(
      x=features,
      y=label,
      epochs=20,
      validation_data=(validation_features, validation_label))

  print('****SUMMARY****')
  print(model.summary())

  model.save(args.output)

  evaluation = model.evaluate(return_dict=True)

  print('****evaluation.items****')
  for name, value in evaluation.items():
    print("{0}: {1:.4f}".format(name, value))

  print('****predictions****')
  if args.test_data:
    test = extract_features(raw_df, git_average=9.646916, file_average=8.132202)
  else:
    test = training_df.drop(train_df.index)

  predictions = model.predict(test)
  print(predictions)

  with open("plot.html", "w") as f:
    f.write(tfdf.model_plotter.plot_model(model, tree_idx=0, max_depth=1000))
    print('Plotted at %s' % os.path.abspath('plot.html'))


def extract_features(raw_df,
                     include_label=True,
                     git_average=None,
                     file_average=None):
  training_df = pd.DataFrame()
  training_df['GitDistance'] = raw_df['GitDistance'].astype(float)
  training_df['FileDistance'] = raw_df['FileDistance'].astype(float)
  # 3s 1ms/step - loss: 0.4254 - val_loss: 0.4220
  #training_df['SixMonthRunCount'] = raw_df['SixMonthRunCount'].astype(float)
  #training_df['SixMonthFailCount'] = raw_df['SixMonthFailCount'].astype(float)
  #training_df['OneMonthRunCount'] = raw_df['SixMonthRunCount'].astype(float)
  #training_df['OneMonthFailCount'] = raw_df['SixMonthFailCount'].astype(float)
  training_df['OneWeekFailRate'] = raw_df['OneWeekFailCount'] / raw_df[
      'OneWeekFailCount'].astype(float)
  training_df['OneWeekFailRate'].fillna(value=0, inplace=True)

  if not git_average:
    git_average = training_df['GitDistance'].mean()

  print("Replacing GitDistance with %f" % git_average)
  training_df['GitDistance'].fillna(value=git_average, inplace=True)

  if not file_average:
    file_average = training_df['FileDistance'].mean()

  print("Replacing FileDistance with %f" % file_average)
  training_df['FileDistance'].fillna(value=file_average, inplace=True)

  if 'Failed' in raw_df and include_label:
    training_df['Failed'] = raw_df['Failed'].astype(bool)
  return training_df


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
