# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

from __future__ import absolute_import
from __future__ import division
from __future__ import print_function

import multiprocessing

import numpy as np
import tensorflow as tf


CSV_COLUMNS = ['verdict', 'subject', 'content', 'email']
CSV_COLUMN_DEFAULTS = [[''], [''], [''], ['']]
LABEL_COLUMN = 'verdict'
LABELS = ['ham', 'spam']
SPAM_FEATURE_HASHES = 500 # Must be identical to settings.spam_feature_hashes

# Important: we assume this list mirrors the output of GenerateFeatures
INPUT_COLUMNS = [
  tf.feature_column.numeric_column(key='num_urls'),
  tf.feature_column.numeric_column(key='num_duplicate_urls'),
  tf.feature_column.numeric_column(key='uncompressed_summary_len'),
  tf.feature_column.numeric_column(key='compressed_summary_len'),
  tf.feature_column.numeric_column(key='uncompressed_description_len'),
  tf.feature_column.numeric_column(key='compressed_description_len'),
  tf.feature_column.numeric_column(key='word_hashes',
    shape=(SPAM_FEATURE_HASHES,)),
]


def build_estimator(config):
  """Returns a tf.Estimator.

  Args:
    config: tf.contrib.learn.RunConfig defining the runtime environment for the
      estimator (including model_dir).
  Returns:
    A LinearClassifier
  """
  # TODO(jeffcarp): Experiment with other estimators
  return tf.contrib.learn.LinearClassifier(
    config=config,
    feature_columns=INPUT_COLUMNS
  )

'''
def parse_label_column(label_string_tensor):
  """Parses a string tensor into the label tensor
  Args:
    label_string_tensor: Tensor of dtype string. Result of parsing the
    CSV column specified by LABEL_COLUMN
  Returns:
    A Tensor of the same shape as label_string_tensor, should return
    an int64 Tensor representing the label index for classification tasks,
    and a float32 Tensor representing the value for a regression task.
  """
  # Build a Hash Table inside the graph
  table = tf.contrib.lookup.index_table_from_tensor(tf.constant(LABELS))

  # Use the hash table to convert string labels to ints and one-hot encode
  return table.lookup(label_string_tensor)
'''


def feature_list_to_dict(X):
  """Converts a list of shape (?, len(INPUT_COLUMNS)) to a dictionary.

  Important: this assumes the ordering of X and INPUT_COLUMNS is the same

  TODO: can we do this natively in tensorflow?

  Args:
    X: a numpy array
  Returns:
    A dictionary where each key is a feature name its value is a list of
    shape (len(INPUT_COLUMNS),).
  """
  out = {}
  running_index = 0
  for index, feature in enumerate(INPUT_COLUMNS):
    end = running_index + feature.shape[0]
    out[feature.name] = X[:, running_index:end]
    running_index += feature.shape[0]

  return out


def csv_serving_input_fn():
  """Build the serving inputs."""
  csv_row = tf.placeholder(
      shape=[None],
      dtype=tf.string
  )
  features = parse_csv(csv_row)
  features.pop(LABEL_COLUMN)
  return tf.contrib.learn.InputFnOps(features, None, {'csv_row': csv_row})


def example_serving_input_fn():
  """Build the serving inputs."""
  example_bytestring = tf.placeholder(
    shape=[None],
    dtype=tf.string,
  )
  feature_scalars = tf.parse_example(
    example_bytestring,
    tf.feature_column.make_parse_example_spec(INPUT_COLUMNS)
  )
  features = {
    key: tf.expand_dims(tensor, -1)
    for key, tensor in feature_scalars.iteritems()
  }
  return tf.contrib.learn.InputFnOps(
    features,
    None,  # labels
    {'example_proto': example_bytestring}
  )


def json_serving_input_fn():
  """Build the serving inputs."""
  inputs = {}
  for feat in INPUT_COLUMNS:
    inputs[feat.name] = tf.placeholder(shape=[None], dtype=feat.dtype)

  features = {
    key: tf.expand_dims(tensor, -1)
    for key, tensor in inputs.iteritems()
  }

  # return tf.contrib.learn.InputFnOps(features, None, inputs)
  return tf.contrib.learn.InputFnOps(features, None, features)


def _old_json_serving_input_fn():
  """Build the serving inputs."""
  '''
  inputs = {}
  for feat in INPUT_COLUMNS:
    inputs[feat.name] = tf.placeholder(shape=[None], dtype=feat.dtype)

  features = {
    key: tf.expand_dims(tensor, -1)
    for key, tensor in inputs.iteritems()
  }
  '''
  '''
  features = {}
  for key, tensor in inputs.iteritems():
    features[key] = tensor
  '''
  # return tf.estimator.export.build_raw_serving_input_receiver_fn(features)
  # return tf.contrib.learn.InputFnOps(features, None, inputs)

  features_placeholders = {
    'num_urls': tf.placeholder(tf.int32, [None], name='num_urls_placeholder'),
    'num_duplicate_urls': tf.placeholder(tf.int32, [None], name='num_duplicate_urls'),
    'uncompressed_summary_len': tf.placeholder(tf.int32, [None], name='uncompressed_summary_len'),
    'compressed_summary_len': tf.placeholder(tf.int32, [None], name='compressed_summary_len'),
    'uncompressed_description_len': tf.placeholder(tf.int32, [None], name='uncompressed_description_len'),
    'compressed_description_len': tf.placeholder(tf.int32, [None], name='compressed_description_len'),
    'word_hashes': tf.placeholder(tf.int32, [None], name='word_hashes'),
  }
  labels = None # Unknown at serving time
  return tf.contrib.learn.InputFnOps(features_placeholders, labels, features_placeholders)


SERVING_FUNCTIONS = {
  'JSON': json_serving_input_fn,
  'EXAMPLE': example_serving_input_fn,
  'CSV': csv_serving_input_fn
}

'''
def parse_csv(rows_string_tensor):
  """Takes a CSV string tensor and returns a dict of each feature.

  Returns:
    A dict where the keys are column names and the values are feature tensors.
  """
  # Converts ['csv,line,1', 'csv,line,2'] into [['csv,line,1'], ['csv,line,2']]
  row_columns = tf.expand_dims(rows_string_tensor, -1)
  # Converts [['csv,line,1']] into [['csv', 'csv'], ['line', 'line'], ...]
  columns_tensor = tf.decode_csv(row_columns,
    record_defaults=CSV_COLUMN_DEFAULTS)
  # Outputs {'column1': ['csv', 'csv'], ... }
  columns = dict(zip(CSV_COLUMNS, columns_tensor))

  # words_tensor = tf.unstack([columns['subject'], columns['content']])
  words_tensor = columns['subject']
  words_feature = tf.map_fn(words_transform, words_tensor, dtype=tf.int64)

  return {
    LABEL_COLUMN: parse_label_column(columns['verdict']),
    'word_hashes': words_feature,
  }


def words_transform(_):
  # TODO(CL): This is a place where I'm currently stuck.
  """
  Currently this method returns a dummy array that matches the shape of
  the desired word hash tensor.

  We want to use GenerateFeatures here to generate the word hash tensor,
  but I'm having trouble inserting it into the TF computation graph.

  We could do something similar in pure TF by starting with:

  words = tf.string_split(row[0])
  tf.string_to_hash_bucket_fast(words, num_buckets=SPAM_FEATURE_HASHES)
  """
  return tf.to_int64(tf.convert_to_tensor([2.2] * SPAM_FEATURE_HASHES))


def generate_input_fn(filenames, num_epochs=None, shuffle=True, batch_size=200):
  """Generates an input function for training or evaluation.
  This uses the input pipeline based approach using file name queue
  to read data so that entire data is not loaded in memory.

  Args:
      filenames: [str] list of CSV files to read data from.
      num_epochs: int how many times through to read the data.
        If None will loop through data indefinitely
      shuffle: bool, whether or not to randomize the order of data.
        Controls randomization of both file order and line order within
        files.
      batch_size: int First dimension size of the Tensors returned by
        input_fn
  Returns:
      A function () -> (features, indices) where features is a dictionary of
        Tensors, and indices is a single Tensor of label indices.
  """
  filename_queue = tf.train.string_input_producer(filenames,
    num_epochs=num_epochs, shuffle=shuffle)
  reader = tf.TextLineReader()

  _, rows = reader.read_up_to(filename_queue, num_records=batch_size)

  features = parse_csv(rows)

  # This operation builds up a buffer of parsed tensors so that parsing
  # input data doesn't block training.
  if shuffle:
    features = tf.train.shuffle_batch(
      features,
      batch_size,
      min_after_dequeue=2 * batch_size + 1,
      capacity=batch_size * 10,
      num_threads=multiprocessing.cpu_count(),
      enqueue_many=True,
      allow_smaller_final_batch=True
    )
  else:
    features = tf.train.batch(
      features,
      batch_size,
      capacity=batch_size * 10,
      num_threads=multiprocessing.cpu_count(),
      enqueue_many=True,
      allow_smaller_final_batch=True
    )

  return features, features.pop(LABEL_COLUMN)
'''
