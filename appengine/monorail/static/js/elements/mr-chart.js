// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import '/deployed_node_modules/chart.js/dist/Chart.min.js';

const DEFAULT_NUM_DAYS = 14;
const LOAD_INTERVAL_MS = 100;

export default class MrChart extends HTMLElement {

  static is() {
    return 'mr-chart';
  }

  constructor() {
    super();

    this._animationFrameRequested = false;
    this.projectName = this.getAttribute('project-name');
    if (!this.projectName || !this.projectName.length) {
      throw new Error('Attribute `project-name` required.');
    }

    this.timestamps = this._makeTimestamps(DEFAULT_NUM_DAYS);
    const indices = this._makeIndices(this.timestamps);
    this.timestampsToIndices = {};
    this.timestamps.forEach((ts, index) => {
      // This helps us re-order the timestamp data when we receive it async.
      this.timestampsToIndices[ts] = index;
    });
    this.values = [];

    // Attach DOM and initialize chart onto canvas.
    const shadowRoot = this.attachShadow({mode: 'open'});
    shadowRoot.appendChild(this._makeTemplate().content.cloneNode(true));
    const ctx = shadowRoot.getElementById('canvas').getContext('2d');
    this.chart = new window.Chart(ctx, this._chartConfig(indices, this.values));

    this._fetchData(this.timestamps);
  }

  // Populate array of timestamps we want to fetch.
  _makeTimestamps(numDaysBack) {
    const endTimeSeconds = this._getEndTime();
    const secondsInDay = 24 * 60 * 60;
    let timestamps = [];
    for (let i = 0; i < numDaysBack; i++) {
      timestamps.unshift(endTimeSeconds - (secondsInDay * i));
    }
    // TODO(CL): Unit test!
    timestamps = MrChart.sortInBisectOrder(timestamps);
    return timestamps;
  }

  // Get the chart end time from either the URL or current time.
  _getEndTime() {
    const urlParams = new URLSearchParams(window.location.search);
    const endDateString = urlParams.get('end_date');
    let year, month, day;
    if (endDateString) {
      const splitEndDate = endDateString.split('-');
      year = Number(splitEndDate[0]);
      month = Number(splitEndDate[1]) - 1;
      day = Number(splitEndDate[2]);
    } else {
      const today = new Date();
      year = today.getUTCFullYear();
      month = today.getUTCMonth();
      day = today.getUTCDate();
    }
    // Align the date to EOD UTC.
    const timestampMs = Date.UTC(year, month, day, 23, 59, 59);
    // Return seconds since back-end expects seconds.
    return Math.round(timestampMs / 1000);
  }

  _makeIndices(timestamps) {
    const dateFormat = { year: 'numeric', month: 'numeric', day: 'numeric' };
    return timestamps.map(ts => (
      (new Date(ts * 1000)).toLocaleDateString('en-US', dateFormat)
    ));
  }

  _updateChartValues() {
    if (this._animationFrameRequested) {
      return;
    }
    this._animationFrameRequested = true;
    window.requestAnimationFrame(() => {
      this.chart.data.datasets[0].data = this.values;
      this.chart.update();
      this._animationFrameRequested = false;
    });
  }

  async _fetchData(timestamps) {
    // At this point timestamps are already in bisect order.
    const MAX_CONCURRENT_REQUESTS = 4;
    let inFlightRequests = 0;
    const fetchPromises = [];

    let interval = setInterval(() => {
      while (inFlightRequests <= MAX_CONCURRENT_REQUESTS) {
        inFlightRequests += 1;
        const ts = timestamps.pop();
        console.log('firing request for', ts)
        console.log('firing request for', this.timestampsToIndices[ts])
        this._fetchDataAtTimestamp(ts).then((data) => {
          console.log('got response for', data)
          inFlightRequests -= 1;
          const index = this.timestampsToIndices[data.date / 1e3];
          this.values[index] = data.issues;
          this._updateChartValues();
        });
      }

      // Once all timestamps have requests made, stop iterating.
      if (timestamps.length === 0) {
        clearInterval(interval);
      }
    }, LOAD_INTERVAL_MS);

    // TODO(CL): Update unsupported fields
    /*
    Promise.all(fetchPromises).then((chartData) => {
      // TODO(jeffcarp): Reintroduce unsupported fields into UI.
      const flatUnsupportedFields = chartData.reduce((acc, datum) => {
        acc = acc.concat(datum.unsupportedField);
        return acc;
      }, []);
      this.unsupportedFields = Array.from(new Set(flatUnsupportedFields));
    });
    */
  }

  _fetchDataAtTimestamp(timestamp) {
    return new Promise((resolve, reject) => {
      const params = new URLSearchParams(document.location.search.substring(1));
      const query = params.get('q');
      const message = {
        timestamp: timestamp,
        projectName: this.projectName,
        query: query,
      };
      const callPromise = window.prpcClient.call('monorail.Issues',
          'IssueSnapshot', message);
      return callPromise.then(response => {
        resolve({
          date: timestamp * 1000,
          issues: response.snapshotCount[0].count,
          unsupportedField: response.unsupportedField,
        });
      });
    });
  }

  _chartConfig(indices, values) {
    return {
      type: 'line',
      data: {
        labels: indices,
        datasets: [{
          label: 'Issue count',
          backgroundColor: 'rgb(54, 162, 235)',
          borderColor: 'rgb(54, 162, 235)',
          data: values,
          fill: false,
        }]
      },
      options: {
        responsive: true,
        title: {
          display: true,
          text: 'Issues over time'
        },
        tooltips: {
          mode: 'index',
          intersect: false,
        },
        hover: {
          mode: 'nearest',
          intersect: true
        },
        scales: {
          xAxes: [{
            display: true,
            scaleLabel: {
              display: true,
              labelString: 'Day'
            }
          }],
          yAxes: [{
            display: true,
            ticks: {
              beginAtZero: true,
            },
            scaleLabel: {
              display: true,
              labelString: 'Value'
            }
          }]
        }
      }
    };
  }

  _makeTemplate() {
    const templateEl = document.createElement('template');
    const div = document.createElement('div');
    div.style.maxWidth = '800px';
    div.style.margin = '0 auto';
    const canvas = document.createElement('canvas');
    canvas.id = 'canvas';
    // TODO(jeffcarp, 4384): Add progress bar.
    div.appendChild(canvas);
    templateEl.content.appendChild(div);
    return templateEl;
  }

  static sortInBisectOrder(timestamps) {
    const arr = [];
    if (timestamps.length === 0) {
      return arr;
    } else if (timestamps.length === 1) {
      return timestamps;
    } else if (timestamps.length === 2) {
      return timestamps;
    } else {
      const beginTs = timestamps.shift();
      const endTs = timestamps.pop();
      const medianTs = timestamps.splice(timestamps.length / 2, 1)[0];
      return [beginTs, endTs, medianTs].concat(
        MrChart.sortInBisectOrder(timestamps));
    }
  }
}

customElements.define(MrChart.is(), MrChart);
