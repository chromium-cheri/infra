#!/usr/bin/env python3
#
# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import numpy as np
import pandas as pd
import tensorflow as tf
import sys
import argparse

# The following lines adjust the granularity of reporting.
pd.options.display.max_rows = 10
pd.options.display.float_format = "{:.1f}".format


def predict(args):
  # Create the model
  model = tf.keras.models.load_model(args.model)
  # Normalize test data
  test_df = pd.read_csv(filepath_or_buffer=args.file)

  test_df['UseDistance'] = test_df['UseDistance'].astype(float)

  set_nan_to_mean('Distance', test_df, 10.052933)
  features = {name: np.array(value) for name, value in test_df.items()}
  predictions = model.predict(x=features)

  with open(args.output, "w") as predictions_file:
    plain_text = "\n".join([str(prediction[0]) for prediction in predictions])
    print(plain_text)
    predictions_file.write(plain_text)


def train(args):
  training_df = pd.read_csv(filepath_or_buffer=args.train_data)

  training_df['Failed'] = training_df['Failed'].astype(float)

  # TODO(sshrimp): Embed the mean (and as much of the feature processing as
  #                possible) in the model
  mean = set_nan_to_mean('Distance', training_df)
  print("mean distance: %f" % mean)

  # Create an empty list that will eventually hold all feature columns.
  feature_columns = []

  # Create a numerical feature column to represent latitude.
  column = tf.feature_column.numeric_column("Distance")
  feature_columns.append(column)

  # The following variables are the hyperparameters.
  # TODO(sshrimp): Make these command line args
  learning_rate = 0.001
  epochs = 100
  batch_size = 100
  my_validation_split = .2
  classification_threshold = 0.35

  label_name = 'pass'
  training_df['pass'] = 1 - training_df['Failed']

  # Print the first rows of the pandas DataFrame.
  print(training_df.head())

  print(training_df.describe())

  metrics = [
      tf.keras.metrics.BinaryAccuracy(
          name='accuracy', threshold=classification_threshold),
      tf.keras.metrics.Precision(
          thresholds=classification_threshold, name='precision'),
      tf.keras.metrics.Recall(
          thresholds=classification_threshold, name='recall'),
      tf.keras.metrics.RootMeanSquaredError(),
      tf.keras.metrics.AUC(num_thresholds=100, name='auc'),
  ]

  # Create the model
  model = tf.keras.models.Sequential()

  # Add the layer containing the feature columns to the model.
  model.add(tf.keras.layers.DenseFeatures(feature_columns))

  # A single sigmoid output should perform a logistic regression
  model.add(
      tf.keras.layers.Dense(units=1, activation=tf.sigmoid, name='output'),)

  model.compile(
      optimizer=tf.keras.optimizers.RMSprop(lr=learning_rate),
      loss=tf.keras.losses.BinaryCrossentropy(),
      metrics=metrics)

  # Train the model
  features = {name: np.array(value) for name, value in training_df.items()}
  label = np.array(features.pop(label_name))
  model.fit(
      x=features,
      y=label,
      batch_size=batch_size,
      epochs=epochs,
      shuffle=True,
      validation_split=my_validation_split)

  model.save(args.output)

  if args.test_data is not None:
    # Normalize test data
    test_df = pd.read_csv(filepath_or_buffer=args.train_data)

    test_df['Failed'] = test_df['Failed'].astype(float)
    set_nan_to_mean('Distance', test_df)

    features = {name: np.array(value) for name, value in training_df.items()}
    label = np.array(features.pop(label_name))

    model.evaluate(x=features, y=label, batch_size=batch_size)


def set_nan_to_mean(feature, df, mean=None):
  """Set the nan values in feature column to the mean"""
  if mean == None:
    mean = np.nanmean(df[feature])
  inds = np.where(np.isnan(df[feature]))

  for index in inds:
    df[feature][index] = mean
  return mean


def main():
  arg_parser = argparse.ArgumentParser()
  arg_parser.usage = __doc__
  subparsers = arg_parser.add_subparsers()

  predict_parser = subparsers.add_parser('predict')
  predict_parser.add_argument('file', type=str)
  predict_parser.add_argument('--model', required=True, type=str)
  predict_parser.add_argument('--output', required=True, type=str)
  predict_parser.set_defaults(func=predict)

  train_parser = subparsers.add_parser('train')
  train_parser.add_argument('--train-data', required=True, type=str)
  train_parser.add_argument('--test-data', required=False, type=str)
  train_parser.add_argument('--output', required=True, type=str)
  train_parser.set_defaults(func=train)

  args = arg_parser.parse_args()

  args.func(args)

  return 0


if __name__ == '__main__':
  sys.exit(main())
