# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import apache_beam as beam
import logging

from apache_beam.io.gcp.datastore.v1new import datastoreio
from apache_beam.io.gcp.datastore.v1new.types import Query
from apache_beam.options.pipeline_options import GoogleCloudOptions
from apache_beam.options.pipeline_options import PipelineOptions


def write_signal_quality(project, p):
    import datetime

    from apache_beam.io.gcp.datastore.v1new.types import Entity
    from apache_beam.io.gcp.datastore.v1new.types import Key

    def make_entity(content):
        key = Key(["SignalQuality", content["test"]], project=project)
        entity = Entity(key)
        entity.set_properties({
            'culprit_found': content['culprit_found'],
            'bisection_count': content['bisection_count'],
            'updated_time': datetime.datetime.now(),
        })
        return entity

    return (p
            | 'CreateEntity' >> beam.Map(make_entity)
            | 'WriteToDatastore' >> datastoreio.WriteToDatastore(project))


def main():
    project = 'chromeperf'
    options = PipelineOptions()
    options.view_as(GoogleCloudOptions).project = project

    p = beam.Pipeline(options=options)
    bisections = p | 'QueryTable' >> beam.io.ReadFromBigQuery(
        use_standard_sql=True,
        query="""
        WITH
          anomaly_bisections AS (
            SELECT
              a.id id,
              a.test test,
              IF(p.difference_count is NULL, 0, 1) culprit_found,
            FROM `chromeperf.chromeperf_dashboard_data.anomalies` a
            CROSS JOIN UNNEST(pinpoint_bisects) pinpoint_jobs
            INNER JOIN
              `chromeperf.chromeperf_dashboard_data.jobs` p
              ON
                CAST(CONCAT("0x", pinpoint_jobs) AS int64) = p.id
                AND p.start_time IS NOT NULL
                AND p.name LIKE 'Auto-Bisection%'
            WHERE DATE(timestamp) >= DATE_SUB(CURRENT_DATE(), INTERVAL 84 DAY)
          )
        SELECT
          test, SUM(culprit_found) as culprit_found, count(*) as bisection_count
        FROM anomaly_bisections
        GROUP BY test
        """,
    )
    write_signal_quality(project, bisections)

    result = p.run()
    result.wait_until_finish()


if __name__ == '__main__':
    logging.getLogger().setLevel(logging.INFO)
    main()
