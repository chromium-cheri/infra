"""Cron job to train spam model with all spam data."""

import logging
import time

from googleapiclient import discovery
from googleapiclient import errors
from google.appengine.api import app_identity
from oauth2client.client import GoogleCredentials
import webapp2

class TrainSpamModelCron(webapp2.RequestHandler):

  """Submit a job to GCS which uploads a spam classification model by training
     on an already packaged trainer.
  """
  def get(self):

    credentials = GoogleCredentials.get_application_default()
    ml = discovery.build('ml', 'v1', credentials=credentials)

    app_id = app_identity.get_application_id()
    project_id = 'projects/%s' % (app_id)
    job_id = 'spam_training_%s' % str(int(time.time()))
    training_input = {
        'scaleTier': 'BASIC',
        'packageUris': [(
            'gs://monorail-staging-mlengine/spam_trainer_1510339421/packages/'
            '594d22068a020e479a69f31366a17f2d6d99d975e1e4230f5282b071741084ac/'
            'trainer-0.0.0.tar.gz'
            if app_id == "monorail-staging" else
            'gs://monorail-prod-mlengine/spam_trainer_1510606651/packages/'
            '4a8e8cd6a8a7ce7233017c617788a6d636806a8c4ffe2aac49535194b1386cae/'
            'trainer-0.0.0.tar.gz'
        )],
        'pythonModule': 'trainer.task',
        'args': [
            '--train-steps',
            '1000',
            '--verbosity',
            'DEBUG',
            '--gcs-bucket',
            'monorail-staging.appspot.com',
            '--gcs-prefix',
            'spam_training_data'
        ],
        'region': 'us-central1',
        'jobDir': 'gs://%s-mlengine/%s' % (app_id, job_id),
        'runtimeVersion': '1.2'
    }
    job_info = {
        'jobId': job_id,
        'trainingInput': training_input
    }
    request = ml.projects().jobs().create(parent=project_id, body=job_info)

    try:
      response = request.execute()
      logging.info(response)
    except errors.HttpError, err:
      logging.error(err._get_reason())
