# TODO(CL): Convert this file to use 2 spaces for indentation
from __future__ import absolute_import
from __future__ import division
from __future__ import print_function

import multiprocessing

import numpy as np
import tensorflow as tf

# from spam_helpers import GenerateFeaturesRaw


# Define the format of your input data including unused columns
CSV_COLUMNS = ['verdict', 'subject', 'content', 'email']
CSV_COLUMN_DEFAULTS = [[''], [''], [''], ['']]
LABEL_COLUMN = 'verdict'
LABELS = ['ham', 'spam']
SPAM_FEATURE_HASHES = 500 # Same as settings.py (TODO use settings.py?)

# Important: we assume this list mirrors the output of GenerateFeatures
"""
INPUT_COLUMNS = [
  tf.feature_column.numeric_column(key='num_urls'),
  tf.feature_column.numeric_column(key='num_duplicate_urls'),
  tf.feature_column.numeric_column(key='uncompressed_summary_len'),
  tf.feature_column.numeric_column(key='compressed_summary_len'),
  tf.feature_column.numeric_column(key='uncompressed_description_len'),
  tf.feature_column.numeric_column(key='compressed_description_len'),
  tf.feature_column.numeric_column(key='word_hashes', shape=(SPAM_FEATURE_HASHES,)),
]
"""
INPUT_COLUMNS = [
  tf.feature_column.numeric_column(key='word_hashes', shape=(SPAM_FEATURE_HASHES,)),
]


def build_estimator(config):
  """TODO

  TODO(CL): more documentation

  Args:
    config: tf.contrib.learn.RunConfig defining the runtime environment for the
      estimator (including model_dir).
  Returns:
    A LinearClassifier
  """
  return tf.contrib.learn.LinearClassifier(
    config=config,
    feature_columns=INPUT_COLUMNS
  )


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

  features = {key: tf.expand_dims(tensor, -1) for key, tensor in inputs.iteritems()}
  return tf.contrib.learn.InputFnOps(features, None, inputs)


SERVING_FUNCTIONS = {
    'JSON': json_serving_input_fn,
    'EXAMPLE': example_serving_input_fn,
    'CSV': csv_serving_input_fn
}


def parse_csv(rows_string_tensor):
  """Takes a CSV string tensor and returns a dict of each feature.

  Returns:
    A dict where the keys are column names and the values are feature tensors.
  """

  # Converts ['csv,line,1', 'csv,line,2'] into [['csv,line,1'], ['csv,line,2']]
  row_columns = tf.expand_dims(rows_string_tensor, -1)

  # Converts [['csv,line,1']] into [['csv', 'csv'], ['line', 'line'], ['1', '2']]
  columns_tensor = tf.decode_csv(row_columns, record_defaults=CSV_COLUMN_DEFAULTS)

  # Outputs {'column1': ['csv', 'csv'], ... }
  columns = dict(zip(CSV_COLUMNS, columns_tensor))

  """
  verdict_transform = lambda v: 0 if v == 'ham' else 1
  verdict_feature = tf.map_fn(verdict_transform, columns['verdict'], dtype=tf.int32)
  """
  verdict_feature = parse_label_column(columns['verdict'])

  # words_tensor = tf.unstack([columns['subject'], columns['content']])
  def words_transform(row):
    print('ROWROW', row)

    # words = tf.string_split(row[0])
    # return tf.string_to_hash_bucket_fast(row[0], num_buckets=SPAM_FEATURE_HASHES)

    # TODO Figure out how to get strings out or do hashing in TF
    return tf.to_int64(tf.convert_to_tensor([2.2] * SPAM_FEATURE_HASHES))

  words_feature = tf.map_fn(words_transform, columns['subject'], dtype=tf.int64)

  return {
    LABEL_COLUMN: verdict_feature,
    'word_hashes': words_feature,
  }


def generate_input_fn(filenames,
                      num_epochs=None,
                      shuffle=True,
                      batch_size=200):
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

  # Temporarily trying TF impl
  """
  tf.estimator.inputs.numpy_input_fn(
      x=feature_list_to_dict(np.array(X_train)),
      y=np.array(y_train),
      num_epochs=None,
      shuffle=True
    )
  """

  filename_queue = tf.train.string_input_producer(filenames, num_epochs=num_epochs, shuffle=shuffle)
  reader = tf.TextLineReader()

  _, rows = reader.read_up_to(filename_queue, num_records=batch_size)

  features = parse_csv(rows)

  # This operation builds up a buffer of parsed tensors so that parsing
  # input data doesn't block training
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
