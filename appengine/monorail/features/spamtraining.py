"""Cron job to train spam model with all spam data."""

import logging
import time

from googleapiclient import discovery
from googleapiclient import errors
from oauth2client.client import GoogleCredentials
import webapp2


class TrainSpamModelCron(webapp2.RequestHandler):

  def get(self):

    credentials = GoogleCredentials.get_application_default()
    ml = discovery.build('ml', 'v1', credentials=credentials)

    project_id = 'projects/monorail-staging'
    job_id = 'spam_training_%s' % str(int(time.time()))
    training_input = {'scaleTier': 'BASIC',
                      'packageUris': [('gs://monorail-staging-mlengine/'
                                       'spam_trainer_1510339421/packages/'
                                       '594d22068a020e479a69f31366a17f2d6d99d97'
                                       '5e1e4230f5282b071741084ac/'
                                       'trainer-0.0.0.tar.gz')],
                      'pythonModule': 'trainer.task',
                      'args': ['--train-steps',
                               '1000',
                               '--verbosity',
                               'DEBUG',
                               '--gcs-bucket',
                               'monorail-staging.appspot.com',
                               '--gcs-prefix',
                               'spam_training_data'],
                      'region': 'us-central1',
                      'jobDir': 'gs://monorail-staging-mlengine/' + job_id,
                      'runtimeVersion': '1.2'
                     }
    job_info = {
        'jobId': job_id,
        'trainingInput': training_input}
    request = ml.projects().jobs().create(parent=project_id, body=job_info)

    try:
      response = request.execute()
      logging.info(response)
    except errors.HttpError, err:
      logging.error(err._get_reason())
