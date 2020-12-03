# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import apache_beam as beam
import datetime
import logging
import re

from apache_beam import metrics
from apache_beam.io.gcp.datastore.v1new import datastoreio
from apache_beam.io.gcp.datastore.v1new.types import Query
from apache_beam.options.pipeline_options import GoogleCloudOptions
from apache_beam.options.pipeline_options import PipelineOptions

from chromeperf_pipelines import select_expired_tokens


class CountInput(beam.DoFn):
    def __init__(self, counter):
        self._counter = counter

    def process(self, input):
        self._counter.inc()
        yield input


def parse_timedelta(value):
    # Support hours and minutes and combinations of each.
    result = re.match(r'((?P<hours>\d+)h)?((?P<minutes>\d+)m)?', value)
    hours = result.group('hours') or '0'
    minutes = result.group('minutes') or '0'
    return datetime.timedelta(minutes=int(minutes), hours=int(hours))


def parse_datetime(value):
    if not value:
        return datetime.datetime.now(tz=datetime.timezone.utc)
    return datetime.datetime.strptime(value,
                                      select_expired_tokens.DATETIME_FORMAT)


def main():
    project = 'chromeperf'
    options = PipelineOptions()
    options.view_as(GoogleCloudOptions).project = project
    deletion_options = options.view_as(
        select_expired_tokens.TokenSelectionOptions)
    max_lifetime = parse_timedelta(deletion_options.max_lifetime)
    reference_time = parse_datetime(deletion_options.reference_time)

    p = beam.Pipeline(options=options)
    token_count = metrics.Metrics.counter('main', 'tokens_read')
    measurement_count = metrics.Metrics.counter('main', 'measurements_read')
    expired_token_count = metrics.Metrics.counter('main', 'expired_tokens')

    raw_tokens = (p | 'ReadUploadTokens' >> datastoreio.ReadFromDatastore(
        query=Query(kind='Token', project=project)))

    # Count the tokens.
    _ = (raw_tokens | 'CountTokens' >> beam.ParDo(CountInput(token_count)))

    raw_measurements = (p
                        | 'ReadMeasurements' >> datastoreio.ReadFromDatastore(
                            query=Query(kind='Measurement', project=project)))

    # Count the measurements.
    _ = (raw_measurements
         | 'CountMeasurements' >> beam.ParDo(CountInput(measurement_count)))

    tokens_to_delete, measurements_to_delete = select_expired_tokens.select_expired_tokens(
        raw_tokens,
        raw_measurements,
        max_lifetime,
        reference_time,
        expired_token_count,
    )

    _ = (tokens_to_delete
         | 'DeleteTokens' >> datastoreio.DeleteFromDatastore(project))

    _ = (measurements_to_delete
         | 'DeleteMeasurements' >> datastoreio.DeleteFromDatastore(project))

    # Run the pipeline!
    result = p.run()
    result.wait_until_finish()


if __name__ == '__main__':
    logging.getLogger().setLevel(logging.INFO)
    main()
