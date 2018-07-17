'use strict';

/*
  let ts = new TSMon();
  let numClicks = ts.counter('clicks');

  function onClick(evt) {
    numClicks.add(1);
  ]

  // Example metric with fields (a string, the application version):
  let numPageLoads = ts.counter('page_load');

  function onPageLoad(evt) {
    numPageLoads.add(1, [this.appVersion]);
  }
*/
const FLUSH_THRESHOLD_MS = 2000;

/**
  TSMon is a client proxy for chrome-infra's ts_mon server libraries.

  @example initialize the client
  let tsm = new TSMon();

  @example craete a boolean metric.
  let boolTest = tsm.bool('frontend/bool_test');
  boolTest.set(true);

  @example crate a counter metric.
  let counterTest = tsm.counter('frontend/counter_test');
  counterTest.add(1);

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
class TSMon {
  constructor() {
    this._reportPath = '/_/jstsmon';
    this._throttledFlush = this._throttle(this.flush);
    this._metrics = new Map();
    this._metricsBuf = [];

    this.throttled = true;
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
    let buf = this._metricsBuf;
    this._metricsBuf = [];
    fetch(this._reportPath, {
      method: 'POST',
      credentials: 'same-origin',
      body: JSON.stringify({
        metrics: buf,
        xsrf_token: this.xsrfToken(),
      })
    }).then(resp => {
      window.console.log('ts_mon response', resp);
    }).catch(error => {
      window.console.error('Failed to report ts_mon metrics.', error);
    });
  }

  /** Records one metric measurement, possibly buffering and/or flushing any
    previously buffered measurements to the server.
  */
  measure(name, value, fields) {
    let measurement = {
      name: name,
      value: value,
      fields: fields,
      timestampMs: this.now(),
    };
    this._metricsBuf.push(measurement);
    if (this.throttled) {
      this._throttledFlush();
    } else {
      this.flush();
    }
  }

  _throttle(fn) {
    let last, timer;
    return () => {
      let now = this.now();
      if (last && now < last + FLUSH_THRESHOLD_MS) {
        clearTimeout(timer);
        timer = setTimeout(() => {
          last = now;
          fn.apply(this);
        }, FLUSH_THRESHOLD_MS);
      } else {
        last = now;
        fn.apply(this);
      }
    };
  }

  _register(name, met) {
    if (this._metrics.has(name)) {
      throw `${name} is already registered as a metric`;
    }
    this._metrics.set(name, met);
  }

  /** Returns a new boolean metric. */
  bool(name) {
    let ret = new TSSetter(name, this);
    this._register(name, ret);

    return ret;
  }

  /** Returns a new counter metric. */
  counter(name) {
    let ret = new TSAdder(name, this);
    this._register(name, ret);

    return ret;
  }

  /** Returns a new cumulative distribution metric. */
  cumulativeDistribution(name) {
    let ret = new TSAdder(name, this);
    this._register(name, ret);

    return ret;
  }

  /** Returns a new float metric. */
  float(name) {
    let ret = new TSSetter(name, this);
    this._register(name, ret);

    return ret;
  }

  /** Returns a new int metric. */
  int(name) {
    let ret = new TSSetter(name, this);
    this._register(name, ret);

    return ret;
  }

  /** Returns a new string metric. */
  string(name) {
    let ret = new TSSetter(name, this);
    this._register(name, ret);

    return ret;
  }
}

class TSMetric {
  constructor(name, tsMon) {
    this.name = name;
    this.tsMon = tsMon;
  }
}

class TSAdder extends TSMetric {
  add(v, dims) {
    this.tsMon.measure(this.name, v, dims);
  }
}

class TSSetter extends TSMetric {
  set(v, dims){
    this.tsMon.measure(this.name, v, dims);
  }
}
