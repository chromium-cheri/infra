# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os
import urllib
import pytest

from google.cloud import datastore

from chromeperf.pinpoint.models import repository
from chromeperf.pinpoint.models import change

from . import test_utils


@pytest.fixture
def datastore_client(request):
    """A datastore.Client with a psuedorandom suffix appended to its project.

    The suffix is derived from the test name.  Use this to get some isolation
    between tests using datastore, even when running tests in parallel.
    """
    # Project IDs are pretty constrained (6-30 chars, only lowercase, digits and
    # hyphen), so append a hex string of the hash of the test name to get a
    # sufficiently unique name that is still valid.
    return datastore.Client(project='chromeperf-' +
                            hex(hash(request.node.name)))


@pytest.fixture(autouse=True)
def pinpoint_seeded_data(datastore_client):
    # Add some test repositories.
    repository.add_repository(
        datastore_client,
        'catapult',
        'https://chromium.googlesource.com/catapult',
    )
    repository.add_repository(
        datastore_client,
        'chromium',
        test_utils.CHROMIUM_URL,
    )


@pytest.fixture
def request_json(mocker):
    return mocker.patch('chromeperf.services.request.request_json')


@pytest.fixture
def service_request(mocker):
    return mocker.patch('chromeperf.services.request.request')


# What follows here are bisection-related fixtures, also useful for testing
# individual evaluators.
@pytest.fixture
def start_change():
    return change.reconstitute_change(
        {'commits': [{
            'repository': 'chromium',
            'git_hash': 'commit_0'
        }]})


@pytest.fixture
def end_change():
    return change.reconstitute_change(
        {'commits': [{
            'repository': 'chromium',
            'git_hash': 'commit_5'
        }]})