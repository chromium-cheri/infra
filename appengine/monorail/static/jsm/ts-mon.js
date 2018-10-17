// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// TODO(CL): update this import once SHA cache buster lands
// tsmon-client.js exports its classes onto window.chops.tsmon.
import '/bower_components/chopsui/tsmon-client.js';
const TSMonClient = window.chops.tsmon.TSMonClient;

const TS_MON_JS_PATH = '/_/jstsmon.do';
const TS_MON_CLIENT_GLOBAL_NAME = '__tsMonClient';

export default class MonorailTSMon {
  constructor() {
    this.client = this.getGlobalClient();
    this._clientId = this.generateClientId();

    // TODO(jeffcarp, 4415): Deduplicate metric defs.
    // TODO(jeffcarp, 4407): Pass GAE version as a field.
    const standardFields = new Map([
      ['client_id', TSMonClient.stringField('client_id')]
    ]);
    this.userTimingMetrics = [
      {
        category: 'issues',
        eventName: 'issue-update',
        metric: this.client.cumulativeDistribution(
          'monorail/frontend/issue_update_latency',
          'Latency between issue update form submit and issue detail page load.',
          null, standardFields),
      },
      {
        category: 'issues',
        eventName: 'new-issue',
        metric: this.client.cumulativeDistribution(
          'monorail/frontend/issue_create_latency',
          'Latency between issue entry form submit and issue detail page load.',
          null, standardFields),
      },
      {
        category: 'autocomplete',
        eventName: 'populate-options',
        metric: this.client.cumulativeDistribution(
          'monorail/frontend/autocomplete_populate_latency',
          'Latency between page load and autocomplete options loading.',
          null, standardFields),
      },
    ];
    this.navigationTimingMetric = this.client.cumulativeDistribution(
        'monorail/frontend/navigation_timing/dom_content_loaded',
        'Page load timing for certain pages.',
        null, new Map([
          ['client_id', TSMonClient.stringField('client_id')],
          ['page_type', TSMonClient.stringField('page_type')],
        ])
    );

    this.recordPageLoadTiming();
  }

  recordUserTiming(category, eventName, elapsed) {
    const metricFields = new Map(Object.entries({
      'client_id': this._clientId,
    }));
    for (let metric of this.userTimingMetrics) {
      if (this.category === metric.category
          && eventName === metric.eventName) {
        metric.metric.add(elapsed, metricFields);
      }
    }
  }

  recordPageLoadTiming() {
    // See timing definitions here:
    // https://developer.mozilla.org/en-US/docs/Web/API/PerformanceNavigationTiming
    const t = window.performance.timing;
    const domContentLoadedMs = t.domContentLoadedEventEnd - t.navigationStart;

    const measurePageTypes = new Set(['issue_list', 'issue_detail']);
    const pageType = this.getPageTypeFromPath();
    if (measurePageTypes.has(pageType)) {
      const metricFields = new Map(Object.entries({
        'client_id': this._clientId,
        'page_type': pageType,
      }));
      this.navigationTimingMetric.add(domContentLoadedMs, metricFields);
    }
  }

  getPageTypeFromPath(pathname=window.location.pathname) {
    const regexToPageType = {
      '/p/[A-Za-z]+/issues/detail': 'issue_detail',
      '/p/[A-Za-z]+/issues/list': 'issue_list',
    };

    for (const [regex, pageType] of Object.entries(regexToPageType)) {
      if (pathname.match(regex)) {
        return pageType;
      }
    }

    return null;
  }

  // Uses the window object to ensure that only one ts_mon JS client
  // exists on the page at any given time. Returns the object on window,
  // instantiating it if it doesn't exist yet.
  static getGlobalClient() {
    if (!window.hasOwnProperty(TS_MON_CLIENT_GLOBAL_NAME)) {
      // TODO(CL): Integrate token refresh
      const client = new TSMonClient(TS_MON_JS_PATH, window.CS_env.token);
      // TODO(CL): Cancel sending on client after instantiation
      window[TS_MON_CLIENT_GLOBAL_NAME] = client;
    }
    return window[TS_MON_CLIENT_GLOBAL_NAME];
  }

  static generateClientId() {
    /**
     * Returns a random string used as the client_id field in ts_mon metrics.
     *
     * Rationale:
     * If we assume Monorail has sustained 40 QPS, assume every request
     * generates a new ClientLogger (likely an overestimation), and we want
     * the likelihood of a client ID collision to be 0.01% for all IDs
     * generated in any given year (in other words, 1 collision every 10K
     * years), we need to generate a random string with at least 2^30 different
     * possible values (i.e. 30 bits of entropy, see log2(d) in Wolfram link
     * below). Using an unsigned integer gives us 32 bits of entropy, more than
     * enough.
     *
     * Returns:
     *   A string (the base-32 representation of a random 32-bit integer).

     * References:
     * - https://en.wikipedia.org/wiki/Birthday_problem
     * - https://www.wolframalpha.com/input/?i=d%3D40+*+60+*+60+*+24+*+365,+p%3D0.0001,+n+%3D+sqrt(2d+*+ln(1%2F(1-p))),+d,+log2(d),+n
     * - https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Number/toString
     */
    const randomvalues = new Uint32Array(1);
    window.crypto.getRandomValues(randomvalues);
    return randomvalues[0].toString(32);
  }
}
