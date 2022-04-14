#!/usr/bin/env python3
#
# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import pandas as pd
import tensorflow as tf
import sys
import io
import argparse
import tensorflow_decision_forests as tfdf
import os

tf.get_logger().setLevel('WARNING')
# The following lines adjust the granularity of reporting.
pd.options.display.max_rows = 10
pd.options.display.float_format = "{:.1f}".format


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

  test_df = extract_features(raw_df)

  predictions = model.predict(tfdf.keras.pd_dataframe_to_tf_dataset(test_df))

  plain_text = "\n".join([str(prediction[0]) for prediction in predictions])
  print(plain_text)
  if args.output:
    with open(args.output, "w") as predictions_file:
      predictions_file.write(plain_text)


def train(args):
  raw_df = pd.read_csv(filepath_or_buffer=args.train_data,)
  training_df = extract_features(raw_df)

  # Print the first rows of the pandas DataFrame.
  print(training_df.head())
  print(training_df.describe())

  # Create the model
  model = tfdf.keras.GradientBoostedTreesModel()
  model.compile(metrics=[
      'accuracy',
      tf.keras.metrics.AUC(),
  ])
  model.fit(tfdf.keras.pd_dataframe_to_tf_dataset(training_df, label="Failed"))

  model.save(args.output)

  if args.test_data is not None:
    # Normalize test data
    raw_eval_df = pd.read_csv(filepath_or_buffer=args.test_data)
    eval_df = extract_features(raw_eval_df)
    print(eval_df.head())
    print(eval_df.describe())

    evaluation = model.evaluate(
        tfdf.keras.pd_dataframe_to_tf_dataset(eval_df, label="Failed"),
        return_dict=True)
    for name, value in evaluation.items():
      print("{0}: {1:.4f}".format(name, value))

    predictions = model.predict(tfdf.keras.pd_dataframe_to_tf_dataset(eval_df))
    print(predictions)

    with open("plot.html", "w") as f:
      f.write(tfdf.model_plotter.plot_model(model))
      print(os.path.abspath('plot.html'))

    print(model.summary())


def extract_features(raw_df):
  training_df = pd.DataFrame()
  if 'Failed' in raw_df:
    training_df['Failed'] = raw_df['Failed'].astype(float)
  training_df['Distance'] = raw_df['Distance'].astype(float)
  training_df['UseDistance'] = raw_df['UseDistance'].astype(float)
  training_df['OneWeekFailCount'] = raw_df['OneWeekFailCount'].astype(float)
  return training_df


def main():
  arg_parser = argparse.ArgumentParser()
  arg_parser.usage = __doc__
  subparsers = arg_parser.add_subparsers()

  predict_parser = subparsers.add_parser('predict')
  predict_parser.add_argument('--file', type=str)
  predict_parser.add_argument('--input', type=str)
  predict_parser.add_argument('--model', required=True, type=str)
  predict_parser.add_argument('--output', required=False, type=str)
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
