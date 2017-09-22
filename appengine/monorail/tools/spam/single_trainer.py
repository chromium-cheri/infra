import logging

project_name = 'my_project_name'
project_id = 'projects/{}'.format(project_name)
credentials = GoogleCredentials.get_application_default()
cloudml = discovery.build('ml', 'v1', credentials=credentials)
training_inputs = {
    # 'scaleTier': 'CUSTOM',
    # 'masterType': 'complex_model_m',
    # 'workerType': 'complex_model_m',
    # 'parameterServerType': 'large_model',
    # 'workerCount': 9,
    # 'parameterServerCount': 3,
    'packageUris': ['gs://my/trainer/path/package-0.0.0.tar.gz'],
    'pythonModule': 'trainer.task'
    'region': 'us-central1',
    'jobDir': 'gs://my/training/job/directory',
    'runtimeVersion': '1.2'
    'args': ['--arg1', 'value1', '--arg2', 'value2'],
}

job_spec = {'jobId': my_job_name, 'trainingInput': training_inputs}

request = cloudml.projects().jobs().create(body=job_spec,
              parent=project_id)

try:
    response = request.execute()
    print('Success! Response:')
    print(response)
except errors.HttpError, err:
    logging.error('There was an error creating the training job.'
                  ' Check the details:')
    logging.error(err._get_reason())
