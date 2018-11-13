// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import '/deployed_node_modules/chart.js/dist/Chart.min.js';

const DEFAULT_NUM_DAYS = 14;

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
    this.values = [];
    this.indices = [];

    // Attach DOM and initialize chart onto canvas.
    const shadowRoot = this.attachShadow({mode: 'open'});
    shadowRoot.appendChild(this._template().content.cloneNode(true));
    const ctx = shadowRoot.getElementById('canvas').getContext('2d');
    this.chart = new window.Chart(ctx, this._chartConfig(this.indices, this.values));
    this.progressBar = shadowRoot.querySelector('progress');
    this.endDateInput = shadowRoot.getElementById('end-date');

    this.urlParams = new URLSearchParams(window.location.search);

    const dateString = (new Date()).toISOString().substr(0, 10);
    this.endDateInput.value = dateString;
    this.endDateInput.addEventListener('change', () => {
      this.values = [];
      this._updateChartValues();
      this._fetchData(this.endDateInput.value);
      // TODO(CL): Change URL query param
      // TODO(CL): Clean date by running it through a Date constructor
      this.urlParams.set('end_date', this.endDateInput.value);
      // IN THE MIDDLE OF DEBUGGING URL PARAM SETTING
      const newUrl = `${location.protocol}//${location.host}${location.pathname}${this.urlParams.toString()}`
      window.history.pushState({}, '', newUrl);
    });

    this._fetchData(dateString);
  }

  // Populate array of timestamps we want to fetch.
  _makeTimestamps(numDaysBack, endDateString) {
    const endTimeSeconds = this._getEndTime(endDateString);
    const secondsInDay = 24 * 60 * 60;
    const timestampsChronological = [];
    for (let i = 0; i < numDaysBack; i++) {
      timestampsChronological.unshift(endTimeSeconds - (secondsInDay * i));
    }
    return timestampsChronological;
  }

  // Get the chart end time from either the URL or current time.
  _getEndTime(endDateString=null) {
    // TODO(CL): maybe do URL getting in construc
    endDateString = endDateString || this.urlParams.get('end_date');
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
      this.chart.data.labels = this.indices;
      this.chart.update();

      if (this.progressBar.value === 1) {
        this.progressBar.style.visibility = 'hidden';
      }

      this._animationFrameRequested = false;
    });
  }

  // TODO(CL): Add unit tests for dateStr, other behavior
  async _fetchData(endDateStr) {
    let numTimestampsLoaded = 0;
    const timestampsChronological = this._makeTimestamps(DEFAULT_NUM_DAYS, endDateStr);
    this.indices = this._makeIndices(timestampsChronological);
    const timestamps = MrChart.sortInBisectOrder(timestampsChronological);

    const fetchPromises = timestamps.map(async (ts, index) => {
      const data = await this._fetchDataAtTimestamp(ts);
      this.values[index] = data.issues;
      numTimestampsLoaded += 1;
      const progressValue = numTimestampsLoaded / timestamps.length;
      this.progressBar.setAttribute('value', progressValue);
      this.progressBar.style.setProperty('--value', progressValue + '%');

      this._updateChartValues();
      return data;
    });

    const chartData = await Promise.all(fetchPromises);
    const flatUnsupportedFields = chartData.reduce((acc, datum) => {
      if (datum.unsupportedField) {
        acc = acc.concat(datum.unsupportedField);
      }
      return acc;
    }, []);
    // TODO(jeffcarp): Re-introduce unsupported fields back into the UI.
    this.unsupportedFields = Array.from(new Set(flatUnsupportedFields));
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

  _template() {
    const tmpl = document.createElement('template');
    // Warning: do not interpolate any variables into the below string.
    // Also don't use innerHTML anywhere other than in this specific scenario.
    tmpl.innerHTML = `
      <style>
        div {
          max-width: 800px;
          margin: 0 auto;
        }
        progress {
          background-color: white;
          border: 1px solid #666;
        }
        ::-webkit-progress-bar {
          background-color: white;
        }
        progress::-webkit-progress-value {
          transition: width 1s;
          background-color: rgb(54, 162, 235);
        }
      </style>
      <div>
        <canvas id="canvas"></canvas>

        <label for="end-date">Choose end date:</label>
        <progress value="0.05" style="width: 100%; visibility: visible;"></progress>
        <input type="date"
          id="end-date"
          name="end-date"
          value="">
      </div>
    `;
    return tmpl;
  }

  static sortInBisectOrder(timestamps) {
    const arr = [];
    if (timestamps.length === 0) {
      return arr;
    } else if (timestamps.length <= 2) {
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
