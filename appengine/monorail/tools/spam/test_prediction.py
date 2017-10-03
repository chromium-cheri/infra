from oauth2client.client import GoogleCredentials
from googleapiclient import discovery
from googleapiclient import errors

from trainer.spam_helpers import GenerateFeaturesRaw


def predict(word_hashes):
  project_ID = 'projects/monorail-staging'
  credentials = GoogleCredentials.get_application_default()
  ml = discovery.build('ml', 'v1', credentials=credentials)

  model_name = 'projects/monorail-staging/models/spam'
  request = ml.projects().predict(name=model_name, body={
    'instances': [
      [word_hashes]
    ]
  })

  try:
    response = request.execute()
    print(response)
  except errors.HttpError, err:
    print('There was an error creating the model. Check the details:')
    print(err._get_reason())


if __name__ == '__main__':
  summary = raw_input('Summary: ')
  description = raw_input('Description: ')
  num_hashes = 500
  features = GenerateFeaturesRaw(summary, description, num_hashes)
  word_hashes = features[-num_hashes:]
  predict(word_hashes)
