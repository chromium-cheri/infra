# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""
Spam classifier helper functions. These are mostly for feature extraction, so
that the serving code and training code both use the same set of features.
"""

import hashlib
from framework import sql

CSV_COLUMNS = ['component', 'content']
# Must be identical to settings.spam_feature_hashes.
COMPONENT_FEATURE_HASHES = 500


def _HashFeatures(content, num_features):
  """
    Feature hashing is a fast and compact way to turn a string of text into a
    vector of feature values for classification and training.
    See also: https://en.wikipedia.org/wiki/Feature_hashing
    This is a simple implementation that doesn't try to minimize collisions
    or anything else fancy.
  """
  features = [0] * num_features
  total = 0.0
  for word in content.split():
    feature_index = int(int(hashlib.sha1(word).hexdigest(), 16) % num_features)
    features[feature_index] += 1.0
    total += 1.0

  if total > 0:
    features = [ f / total for f in features ]

  return features


def GenerateFeaturesRaw(content, num_hashes):
  """Generates a vector of features for a given issue or comment.

  Args:
    summary: The summary text of the Issue.
    description: The description of the Issue or the content of the Comment.
    num_hashes: The number of feature hashes to generate.
  """
  # If we've been passed real unicode strings, convert them to just bytestrings.
  if isinstance(content, unicode):
    content = content.encode('utf-8')

  return { 'word_hashes': _HashFeatures(content, num_hashes)}


def transform_csv_to_features(csv_training_data):
  X = []
  y = []
  for row in csv_training_data:
    component, content = row
    component = str(component).split(",")[0]
    X.append(GenerateFeaturesRaw(str(component), str(content),
      COMPONENT_FEATURE_HASHES))
    y.append(str(component))
  return X, y

def get_components():
  con = sql.MonorailConnection()

  component_table = sql.SQLTableManager('ComponentDef')

  components = component_table.Select(con,
                                 cols='id',
                                 where=[('project_id = %s', [str(16)]),
                                        ('deprecated = %s', ["False"])],
                                 order_by=['id'])

  index_to_component = {}
  component_to_index = {}
  component_index = 0
  for component in components:
    index_to_component[component_index] = component[0]
    component_to_index[component[0]] = component_index
    component_index += 1


