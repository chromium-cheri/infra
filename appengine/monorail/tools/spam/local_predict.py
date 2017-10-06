from __future__ import print_function
from spam_helpers import GenerateFeaturesRaw
import json


instances = [
  {
    'subject': '[CRD iOS] NSLog audit & cleanup',
    'description': ('NSLogs bypasses the LOG(INFO) check and could spam the '
      'console. We should replace NSLog with LOG/VLOG macros, '
      'NOT_IMPLEMENTED, etc.'),
    'email': 'yuweih@chromium.org',
  },
]

with open('/tmp/instances.json', 'w') as f:
  for row in instances:
    features = GenerateFeaturesRaw(row['subject'], row['description'], 500)
    instances = {
      'num_urls': features[0],
      'num_duplicate_urls': features[1],
      'uncompressed_summary_len': features[2],
      'compressed_summary_len': features[3],
      'uncompressed_description_len': features[4],
      'compressed_description_len': features[5],
      'word_hashes': features[-500:],
    }
    print(json.dumps(instances), file=f)
