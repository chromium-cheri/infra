// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

(function (window) {
  'use strict';
  const FLUSH_THRESHOLD_MS = 60 * 1000;

  // ValueType enum:
  const ValueType = Object.freeze({
    NON_CUMULATIVE_INT: 0,
    CUMULATIVE_INT: 1,
    NON_CUMULATIVE_FLOAT: 2,
    CUMULATIVE_FLOAT: 3,
    STRING: 4,
    BOOL: 5,
    NON_CUMULATIVE_DISTRIBUTION: 6,
    CUMULATIVE_DISTRIBUTION: 7,
  });

  // FieldType enum:
  const FieldType = Object.freeze({
    STRING: 1, // These begin at 1 instead of 0. Shrug.
    INT: 2,
    BOOL: 3,
  });

  /**
    TSMonClient is a client proxy for chrome-infra's ts_mon server libraries.
    Although it is possible to use this API directly, the intent is for
    servers to generate declarations for you, which you then include in
    your html.

    @example initialize the client
    let tsm = new TSMonClient();

    @example create a boolean metric.
    let boolTest = tsm.bool('frontend/bool_test');
    boolTest.set(true);

    @example create a counter metric, with some fields.
    let counterTest = tsm.counter('frontend/counter_test', 'test counter', null,
        [TSMonClient.stringField("some_string"), TSMonClient.boolField("some_bool"),
        TSMonClient.intField("some_int")]);
    // Fields are specified by position rather than name when reporting metrics.
    counterTest.add(1, ["foo", true, 42]);

    @example create a cumulative distribution metric.
    let cumulativeDistributionTest =
        tsm.counter('frontend/cumulativedistribution_test');
    cumulativeDistributionTest.add(1);

    @example create a float metric.
    let floatTest = tsm.float('frontend/float_test');
    floatTest.set(1.0);

    @example create a float counter metric.
    let floatCounterTest = tsm.counter('frontend/floatcounter_test');
    floatCounterTest.add(1);

    @example create an int metric.
    let intTest = tsm.int('frontend/int_test');
    intTest.set(1);

    @example create a string metric.
    let stringTest = tsm.string('frontend/string_test');
    stringTest.set('foo');
  */
  class TSMonClient {
    constructor() {
      this._reportPath = '/_/jstsmon';
      this._debouncedFlush = this._debounce(this.flush);
      this._metrics = new Map();
      this._metricsBuf = [];
      this._flushThresholdMs = FLUSH_THRESHOLD_MS;

      this.debounce = true;
    }

    /** Returns the current time in milliseconds. */
    now() {
      return new Date().getTime();
    }

    /** Returns an xsrf token for requests to send metrics back to the server.
      This is SoM-specific in its current state. Passing in via constructor
      would be fine, so would subclassing and overriding xsrfToken() to do
      something app-specific (custom token refresh logic, e.g.).
    */
    xsrfToken() {
      return window.xsrfToken;
    }

    /** Sends buffered metric measurements back to the server. */
    flush() {
      const buf = this._metricsBuf;
      this._metricsBuf = [];
      // transform buf into a list of rawMetricValue objects:

      // First group buffered measurements by metric name:
      const byMetricName = new Map();
      for (const measurement of buf) {
        if (!byMetricName.has(measurement.name)) {
          byMetricName.set(measurement.name, []);
        }
        byMetricName.get(measurement.name).push(measurement);
      }

      // Now create one rawMetricValue per grouped set of measurements:
      const rawMetricValues = [];
      for (const [metricName, metricCells] of byMetricName) {
        const met = this._metrics.get(metricName);
        const cells = metricCells.map(cell => {
          // Strip out everything but the value and fields because the extra
          // data is promoted out to a rawMetricValue obj for the entire list of
          // cell data.
          return {
            Value: cell.value,
            Fields: cell.fields,
            TimestampMs: cell.timestampMs,
          };
        });

        let rawMetricValue = {
          MetricInfo: met.info,
          MetricMetadata: met.metadata,
          Cells: cells,
        };

        rawMetricValues.push(rawMetricValue);
      }

      fetch(this._reportPath, {
        method: 'POST',
        credentials: 'same-origin',
        body: JSON.stringify({
          metrics: rawMetricValues,
          xsrf_token: this.xsrfToken(),
        }),
      }).then(resp => {
        window.console.log('ts_mon response', resp);
      }).catch(error => {
        window.console.error('Failed to report ts_mon metrics.', error);
      });
    }

    /** Records one metric measurement, possibly buffering and/or flushing any
      previously buffered measurements to the server.
    */
    measure(metric, value, fields) {
      const expectedFieldLen = metric.info.Fields ? metric.info.Fields.length : 0;
      const gotFieldLen = fields ? fields.length : 0;
      if (expectedFieldLen != gotFieldLen) {
        throw `field count ${metric.name}: ${expectedFieldLen} != ${gotFieldLen}`;
      }
      const measurement = {
        name: metric.name,
        value: value,
        fields: fields,
        timestampMs: this.now(),
      };
      this._metricsBuf.push(measurement);
      if (this.debounce) {
        this._debouncedFlush();
      } else {
        this.flush();
      }
    }

    // We want to debounce calls to pass metrics back to the server
    // so that we're not making an http request every time a measurement
    // is reported.  Instead, we accumulate measurements in a buffer and
    // flush them to the server *at most* once every _flushThresholdMs.
    // Due to setTimeout (which is indeed the behavior we want), this code
    // is kinda tricky to test.
    // This debouncer calls fn() on the *trailing* edge, so fn won't actually
    // get invoked on the very first call. It will be called _flushThresholdMs
    // after the first call, in the *earliest* case.
    _debounce(fn) {
      // timer is a countdown to when we next expect to actually call fn.
      let timer;
      return () => {
        // If we're currently waiting to call fn, reset the timer to add
        // another _flushThresholdMs to the clock.
        if (timer) {
          clearTimeout(timer);
        }
        timer = setTimeout(() => {
          fn.apply(this);
          timer = null;
        }, this._flushThresholdMs);
      };
    }

    _register(name, met) {
      if (this._metrics.has(name)) {
        throw `${name} is already registered as a metric`;
      }
      this._metrics.set(name, met);
    }

    /** Returns a new boolean metric. */
    bool(name, desc, metadata, fields) {
      const ret = new TSSetter(this, ValueType.BOOL, name, desc, metadata, fields);
      this._register(name, ret);

      return ret;
    }

    /** Returns a new counter metric. */
    counter(name, desc, metadata, fields) {
      const ret = new TSAdder(
        this,
        ValueType.CUMULATIVE_INT,
        name,
        desc,
        metadata,
        fields,
      );
      this._register(name, ret);

      return ret;
    }

    /** Returns a new cumulative distribution metric. */
    cumulativeDistribution(name, desc, metadata, fields) {
      const ret = new TSAdder(
        this,
        ValeType.CUMULATIVE_DISTRIBUTION,
        name,
        desc,
        metadata,
        fields,
      );
      this._register(name, ret);

      return ret;
    }

    /** Returns a new float metric. */
    float(name, desc, metadata, fields) {
      const ret = new TSSetter(
        this,
        ValueType.NON_CUMULATIVE_FLOAT,
        name,
        desc,
        metadata,
        fields,
      );
      this._register(name, ret);

      return ret;
    }

    /** Returns a new int metric. */
    int(name, desc, metadata, fields) {
      const ret = new TSSetter(
        this,
        ValueType.NON_CUMULATIVE_INT,
        name,
        desc,
        metadata,
        fields,
      );
      this._register(name, ret);

      return ret;
    }

    /** Returns a new string metric. */
    string(name, desc, metadata, fields) {
      const ret = new TSSetter(this, ValueType.STRING, name, desc, metadata, fields);
      this._register(name, ret);

      return ret;
    }

    static stringField(name) {
      return { Name: name, Type: FieldType.STRING };
    }

    static intField(name) {
      return { Name: name, Type: FieldType.INT };
    }

    static boolField(name) {
      return { Name: name, Type: FieldType.BOOL };
    }

    static unitMetadata(metricDataUnit) {
      return { Units: metricDataUnit };
    }
  }

  /**
   * A base class for different metric types.
   */
  class TSMetric {
    /**
     * @constructor
     * @param {TSMonClient} tsMon
     * @param {ValueType} vt
     * @param {String} name
     * @param {String} desc
     * @param {Object} metadata
     * @param {Array<Object>} fields
     */
    constructor(tsMon, vt, name, desc, metadata, fields) {
      this.tsMon = tsMon;
      this.name = name;
      this.info = {
        Name: name,
        Description: desc,
        Fields: fields,
        ValueType: vt,
      };
      this.metadata = metadata;
    }
  }

  class TSAdder extends TSMetric {
    add(v, dims) {
      this.tsMon.measure(this, v, dims);
    }
  }

  class TSSetter extends TSMetric {
    set(v, dims) {
      this.tsMon.measure(this, v, dims);
    }
  }

  // Export variables onto window.chops.tsmon.
  window.chops = window.chops || {};
  window.chops.tsmon = window.chops.tsmon || {};
  Object.assign(window.chops.tsmon, {
    TSMonClient,
    ValueType,
    FieldType,
  });
})(window);
