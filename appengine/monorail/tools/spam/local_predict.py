from __future__ import print_function
from spam_helpers import GenerateFeaturesRaw
import json


instances = [
  {'subject': 'a subject', 'description': 'a description', 'email': 'hi@gmail.com'}
]
'''
  tf.feature_column.numeric_column(key='num_urls'),
  tf.feature_column.numeric_column(key='num_duplicate_urls'),
  tf.feature_column.numeric_column(key='uncompressed_summary_len'),
  tf.feature_column.numeric_column(key='compressed_summary_len'),
  tf.feature_column.numeric_column(key='uncompressed_description_len'),
  tf.feature_column.numeric_column(key='compressed_description_len'),
  tf.feature_column.numeric_column(key='word_hashes',
    shape=(SPAM_FEATURE_HASHES,)),
'''

with open('/tmp/instances.json', 'w') as f:
  for row in instances:
    features = GenerateFeaturesRaw(row['subject'], row['description'], 500)
    input = {
      'num_urls': features[0],
      'num_duplicate_urls': features[1],
      'uncompressed_summary_len': features[2],
      'compressed_summary_len': features[3],
      'uncompressed_description_len': features[4],
      'compressed_description_len': features[5],
      'word_hashes': features[-500:],
    }
    print(json.dumps(input), file=f)
    # TODO try dumping the raw features list and parsing that in TF
    # print(json.dumps(features), file=f)
