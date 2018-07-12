'use strict';

/*
  let ts = new TSMon();
  let numClicks = ts.counter('clicks');

  function onClick(evt) {
    numClicks.add(1);
  ]

  let numPageLoads = ts.counter('page_load', ts.stringField('app_version'));

  function onPageLoad(evt) {
    numPageLoads.add(1, {"app_version": this.appVersion});
  }
*/
const FLUSH_THRESHOLD_MS = 2000;

class TSMon {
  constructor() {
    this._reportPath = '/_/jstsmon';
    this._throttledFlush = this._throttle(this.flush);
    this._metrics = new Map();
    this._metricsBuf = [];

    this.throttled = false;
    // TODO: take a custom xsrfToken() method?
    // TODO: take a custom now() method?
  }

  now() {
    return new Date().getTime();
  }

  xsrfToken() {
    return window.xsrfToken;
  }

  // Send accumulated metric data to the server.
  flush() {
    // TODO: refresh xsrf tokens, which expire after 4 hours.
    fetch(this._reportPath, {
      method: 'POST',
      credentials: 'same-origin',
      body: JSON.stringify({
        metrics: this._metricsBuf,
        // TODO: replace this with an instance method that gets the
        // current xsrf token, from wherever it is kept.
        xsrf_token: this.xsrfToken(),
      })
    }).then(resp => {
      window.console.log('ts_mon response', resp);
      // Only reset the buffer if the POST was successful.
			// Reconsider this choice, or put some limits on the size of this
			// buffer just to limit client-side memory usage.
      this._metricsBuf = [];
    }).catch(error => {
      window.console.error('Failed to report ts_mon metrics.', error);
    });
  }

  measure(name, value, dimensions) {
    let measurement = {
      name: name,
      value: value,
      dims: dimensions,
      timestamp: this.now(),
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
          fn.apply();
        }, FLUSH_THRESHOLD_MS);
      } else {
        last = now;
        fn.apply();
      }
    };
  }

  _register(name, met) {
    if (this._metrics.has(name)) {
      throw `${name} is already registered as a metric`;
    }
    this._metrics.set(name, met);
  }

  bool(name) {
    let ret = new TSSetter(name, this); 
    this._register(name, ret);

    return ret;
  }
  
  counter(name) {
    let ret = new TSAdder(name, this);
    this._register(name, ret);

    return ret;
  }

  cumulativeDistribution(name) {
    let ret = new TSAdder(name, this);
    this._register(name, ret);

    return ret;
  }

  float(name) {
    let ret = new TSSetter(name, this); 
    this._register(name, ret);

    return ret;
  }

  int(name) {
    let ret = new TSSetter(name, this); 
    this._register(name, ret);

    return ret;
  }

  nonCumulativeDistribution(name) {
    let ret = new TSAdder(name, this);
    this._register(name, ret);

    return ret;
  }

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

