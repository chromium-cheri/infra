# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

from oauth2client.client import GoogleCredentials
from googleapiclient import discovery
from googleapiclient import errors

from trainer.spam_helpers import GenerateFeaturesRaw


def predict(instances):
  project_ID = 'projects/monorail-staging'
  credentials = GoogleCredentials.get_application_default()
  ml = discovery.build('ml', 'v1', credentials=credentials)

  model_name = '%s/models/spam' % project_ID
  request = ml.projects().predict(name=model_name, body={
    'instances': [instances]
  })

  try:
    response = request.execute()
    print(response)
  except errors.HttpError, err:
    print('There was an error creating the model. Check the details:')
    print(err._get_reason())


def main():
  summary = raw_input('Summary: ')
  description = raw_input('Description: ')
  num_hashes = 500 # This must be identical with settings.spam_feature_hashes
  instances = GenerateFeaturesRaw(summary, description, num_hashes)
  predict(instances)


if __name__ == '__main__':
  main()
