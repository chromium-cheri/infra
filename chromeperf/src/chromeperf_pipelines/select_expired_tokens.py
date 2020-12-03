# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime

import apache_beam as beam
from apache_beam import metrics
from apache_beam.options.pipeline_options import PipelineOptions

DATETIME_FORMAT = '%G-%m-%d:%H:%M:%S%z'


class TokenSelectionOptions(PipelineOptions):
    @classmethod
    def _add_argparse_args(cls, parser):
        parser.add_argument(
            '--max_lifetime',
            help=('The duration of time an UploadToken should be kept in '
                  'the Datstore, expressed as a string in hours or '
                  'minutes or combinations (e.g. 1h30m)'),
            default='6h',
        )
        parser.add_argument(
            '--reference_time',
            help=(f'A datetime-parseable reference time, in this '
                  f'format: {_DATETIME_FORMAT} -- if empty means '
                  f'"now".'),
            default='',
        )


def select_expired_tokens(
        raw_tokens: beam.Pipeline,
        raw_measurements: beam.Pipeline,
        max_lifetime: datetime.timedelta,
        reference_time: datetime.datetime,
        expired_tokens,
):
    missing_token_measurements_count = metrics.Metrics.counter(
        'select', 'missing_token_measurements_count')
    deleted_tokens = metrics.Metrics.counter('select', 'deleted_tokens')
    deleted_measurements = metrics.Metrics.counter('select',
                                                   'deleted_measurements')

    def extract_update_timestamp(token):
        return (token.key.to_client_key().id, token)

    tokens = (raw_tokens
              | 'ExtractTokenKey' >> beam.Map(extract_update_timestamp))

    def extract_associated_token(measurement_entity, missing_counter):
        measurement = measurement_entity.to_client_entity()
        token_key = measurement.get('token')
        if not token_key:
            missing_counter.inc()
            token_key = '(unspecified)'
        else:
            token_key = token_key.id
        return (token_key, measurement_entity.key)

    measurements = (
        raw_measurements
        | 'ExtractAssociatedToken' >> beam.Map(
            extract_associated_token, missing_token_measurements_count))

    # We'll collect all `Measurement` keys by the 'Token' key.
    measurements_by_token = (({
        'token': tokens,
        'measurements': measurements,
    })
                             | 'Merge' >> beam.CoGroupByKey())

    def select_expired(keyed_token_and_measurements,
                       max_lifetime: datetime.timedelta,
                       reference_time: datetime.datetime, expired_tokens):
        _, token_and_measurements = keyed_token_and_measurements
        tokens = token_and_measurements['token']

        # This means we have already deleted the token for these
        # measurements, so we'll always delete these measurements.
        if not tokens:
            expired_tokens.inc()
            return True
        token = token_and_measurements['token'][0].to_client_entity()
        lifetime = reference_time - token['update_time']
        if lifetime >= max_lifetime:
            expired_tokens.inc()
            return True
        return False

    # We return two PCollection instances, one with just the expired tokens and
    # the other the expired measurements.
    expired_tokens = (measurements_by_token
                      | 'SelectExpiredTokens' >> beam.Filter(
                          select_expired,
                          max_lifetime,
                          reference_time,
                          expired_tokens,
                      ))

    def extract_token_key(keyed_token_and_measurements, counter):
        _, token_and_measurements = keyed_token_and_measurements
        tokens = token_and_measurements['token']
        res = [t.key for t in tokens]
        counter.inc(len(res))
        return res

    def pick_nonempty_tokens(keyed_token_and_measurements):
        token_key, _ = keyed_token_and_measurements
        return token_key != '(unspecified)' or len(token_key) > 0

    tokens_to_delete = (
        expired_tokens
        | 'PickNonEmptyTokens' >> beam.Filter(pick_nonempty_tokens)
        |
        'ExtractTokenKeys' >> beam.FlatMap(extract_token_key, deleted_tokens))

    def extract_measurement(keyed_token_and_measurements, counter):
        _, token_and_measurements = keyed_token_and_measurements
        for measurement_key in token_and_measurements['measurements']:
            counter.inc()
            yield measurement_key

    measurements_to_delete = (expired_tokens
                              | 'ExtractMeasurementKeys' >> beam.FlatMap(
                                  extract_measurement, deleted_measurements))

    return tokens_to_delete, measurements_to_delete
