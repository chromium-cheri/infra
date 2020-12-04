# Copyright 2016 Google Inc.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# [START app]
import gae_ts_mon

import logging

from flask import Flask

from google.cloud import ndb

XYZ_KEY = 'xyz'


class Inserted(ndb.Model):
  description = ndb.StringProperty()

client = ndb.Client(namespace='FOR_TESTING_ONLY')


app = Flask(__name__)


@app.route('/')
def hello():
    return 'Hello World!'

@app.route('/ping')
def ping():
    return 'pong'

@app.route('/insert/xyz')
def insert_xyz():
  with client.context():
    Inserted.get_or_insert(XYZ_KEY, description='xyz description')
  return 'inserted'

@app.route('/delete/xyz')
def delete_xyz():
  # Trying to delete key without context
  # THIS DOES NOT WORK
  # logging.debug('Attempting to fetch and delete key xyz')
  # to_delete = ndb.Key('Inserted', XYZ_KEY, namespace='FOR_TESTING_ONLY')
  # to_delete.delete()
  # logging.debug('Successfully fetched and deleted key xyz')
  # return 'deleted'

  # Trying to delete key in context
  with client.context():
    logging.debug('Attempting to fetch and delete key xyz')
    # TODO(kweng) if there's already a context, do not need to provide context
    to_delete = ndb.Key('Inserted', XYZ_KEY)
    to_delete.delete()
    logging.debug('Successfully fetched and deleted key xyz')
  return 'deleted'



@app.errorhandler(500)
def server_error(e):
    # Log the error and stacktrace.
    logging.exception('An error occurred during a request.')
    return 'An internal error occurred.', 500
# [END app]

gae_ts_mon.initialize(app)