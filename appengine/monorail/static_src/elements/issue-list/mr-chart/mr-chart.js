// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';
import {prpcClient} from 'prpc-client-instance.js';
import './chops-chart.js';

const DEFAULT_NUM_DAYS = 90;
const SECONDS_IN_DAY = 24 * 60 * 60;
const MAX_QUERY_SIZE = 90;
const CHART_OPTIONS = {
  animation: false,
  responsive: true,
  title: {
    display: true,
    text: 'Issues over time',
  },
  tooltips: {
    mode: 'index',
    intersect: false,
  },
  hover: {
    mode: 'nearest',
    intersect: true,
  },
  scales: {
    xAxes: [{
      display: true,
      scaleLabel: {
        display: true,
        labelString: 'Day',
      },
    }],
    yAxes: [{
      display: true,
      ticks: {
        beginAtZero: true,
      },
      scaleLabel: {
        display: true,
        labelString: 'Value',
      },
    }],
  },
};

export default class MrChart extends LitElement {
  static get properties() {
    return {
      progress: {type: Number},
      projectName: {type: String},
      indices: {type: Array},
      values: {type: Array},
      unsupportedFields: {type: Array},
      dateRangeNotLegal: {type: Boolean},
      dateRange: {type: Number},
      frequency: {type: Number},
    };
  }

  static get styles() {
    return css`
      :host {
        display: block;
        max-width: 800px;
        margin: 0 auto;
      }
      chops-chart {
        max-width: 100%;
      }
      div#options {
        max-width: 720px;
        margin: 2em auto;
        text-align: center;
      }
      div#options #unsupported-fields {
        font-weight: bold;
        color: orange;
      }
      div#options .align {
        display: flex;
      }
      div#options .align #frequency {
        display: inline-block;
        width: 40%;
      }
      div#options .align #frequency #two-toggle {
        font-size: 95%;
        text-align: center;
        margin-bottom: 5px;
      }
      div#options .align .time {
        display: inline-block;
        width: 60%;
      }
      div#options .align #prediction {
        display: inline-block;
        width: 100%;
      }
      .choice {
        padding: 4px 10px;
        background: var(--chops-choice-bg);
        color: var(--chops-choice-color);
        text-decoration: none;
        display: inline-block;
      }
      .choice.checked {
        background: var(--chops-blue-50);
      }
      p .warning-message {
        display: none;
        font-size: 1.25em;
        padding: 0.25em;
        background-color: var(--chops-orange-50);
      }
      progress {
        background-color: white;
        border: 1px solid #666;
        margin: 0 0 1em;
        width: 100%;
        visibility: visible;
      }
      ::-webkit-progress-bar {
        background-color: white;
      }
      progress::-webkit-progress-value {
        transition: width 1s;
        background-color: rgb(54, 162, 235);
      }
    `;
  }

  render() {
    const doneLoading = this.progress === 1;
    return html`
      <chops-chart
        type="line"
        .options=${CHART_OPTIONS}
        .data=${this._chartData(this.indices, this.values)}
      ></chops-chart>
      <div id="options">
        <p id="unsupported-fields">
          ${this.unsupportedFields.length ? `
            Unsupported fields: ${this.unsupportedFields.join(', ')}`: ''}
        </p>
        <progress
          value=${this.progress}
          ?hidden=${doneLoading}
        >Loading chart...</progress>
        <p class="warning-message" ?hidden=${!this.searchLimitReached}>
          Note: Some results are not being counted.
          Please narrow your query.
        </p>
        <p class="warning-message" ?hidden=${!this.maxQuerySizeReached}>
          Your query is too long.
          Showing ${MAX_QUERY_SIZE} weeks from end date.
        </p>
        <p class="warning-message" ?hidden=${!this.dateRangeNotLegal}>
          Your requested date range does not exist.
          Showing ${MAX_QUERY_SIZE} days from end date.
        </p>
        <div class="align">
          <div id="frequency">
            <label for="two-toggle">Choose date range:</label>
            <div id="two-toggle">
              <chops-button @click="${this._setDateRange.bind(this, 180)}"
                class="${this.dateRange === 180 ? 'choice checked': 'choice'}">
                180 Days
              </chops-button>
              <chops-button @click="${this._setDateRange.bind(this, 90)}"
                class="${this.dateRange === 90 ? 'choice checked': 'choice'}">
                90 Days
              </chops-button>
              <chops-button @click="${this._setDateRange.bind(this, 30)}"
                class="${this.dateRange === 30 ? 'choice checked': 'choice'}">
                30 Days
              </chops-button>
            </div>
          </div>
          <div class="time">
            <label for="start-date">Choose start and end date:</label>
            <br />
            <input
              type="date"
              id="start-date"
              name="start-date"
              .value=${this.startDate && this.startDate.toISOString().substr(0, 10)}
              ?disabled=${!doneLoading}
              @change=${(e) => this.startDate = MrChart.dateStringToDate(e.target.value)}
            />
            <input
              type="date"
              id="end-date"
              name="end-date"
              .value=${this.endDate && this.endDate.toISOString().substr(0, 10)}
              ?disabled=${!doneLoading}
              @change=${(e) => this.endDate = MrChart.dateStringToDate(e.target.value)}
            />
            <chops-button @click="${this._onDateChanged}" class=choice>
              Submit
            </chops-button>
          </div>
        </div>
        <div class="align">
          <div id="prediction">
            <label for="two-toggle">Choose prediction range:</label>
            <div id="two-toggle">
              <chops-button @click="${() => {this.predRange = 0; this._fetchData()}}"
                class="${this.predRange === 0 ? 'choice checked': 'choice'}">
                Future Month
              </chops-button>
              <chops-button @click="${() => {this.predRange = 1; this._fetchData()}}"
                class="${this.predRange === 1 ? 'choice checked': 'choice'}">
                Future Quarter
              </chops-button>
              <chops-button @click="${() => {this.predRange = 2; this._fetchData()}}"
                class="${this.predRange === 2 ? 'choice checked': 'choice'}">
                Future 50%
              </chops-button>
              <chops-button @click="${() => {this.predRange = 3; this._fetchData()}}"
                class="${this.predRange === 3 ? 'choice checked': 'choice'}">
                Hide
              </chops-button>
            </div>
          </div>
        </div>
      </div>
    `;
  }

  constructor() {
    super();
    this.progress = 0.05;
    this.values = [];
    this.indices = [];
    this.unsupportedFields = [];
    this.endDate = MrChart.getEndDate();
    this.startDate = MrChart.getStartDate(this.endDate, DEFAULT_NUM_DAYS);
    this.predRange = 2;
  }

  async connectedCallback() {
    super.connectedCallback();

    if (!this.projectName || !this.projectName.length) {
      throw new Error('Attribute `projectName` required.');
    }

    // Load Chart.js before chops-chart to allow data points to render as soon as
    // they are loaded.
    await import(/* webpackChunkName: "chartjs" */ 'chart.js/dist/Chart.min.js');

    this.dispatchEvent(new Event('chartLoaded'));
    this._fetchData();
  }

  // Fetch corresponding data when start date or end date changes
  _onDateChanged() {
    this._fetchData();
    const urlParams = MrChart.getSearchParams();

    // TODO(zhangtiff): Integrate with frontend routing once charts is part of the SPA.
    urlParams.set('start-date', this.startDate.toISOString().substr(0, 10));
    urlParams.set('end-date', this.endDate.toISOString().substr(0, 10));
    const newUrl = `${location.protocol}//${location.host}${location.pathname}?${urlParams.toString()}`;
    window.history.pushState({}, '', newUrl);
  }

  async _fetchData() {
    this.dateRange = Math.ceil((this.endDate - this.startDate) / (1000 * SECONDS_IN_DAY));

    // Coordinate different parameters and flags, protection against illegal queries
    if (this.dateRange <= 0) { // Case for start date greater than end date
      this.frequency = 7;
      this.dateRangeNotLegal = true;
      this.maxQuerySizeReached = false;
      this.dateRange = MAX_QUERY_SIZE;
    } else {
      this.dateRangeNotLegal = false;
      if (this.dateRange >= MAX_QUERY_SIZE * 7) {
        // Case for date range too long, requires >= MAX_QUERY_SIZE queries
        this.frequency = 7;
        this.maxQuerySizeReached = true;
        this.dateRange = MAX_QUERY_SIZE * 7;
      } else {
        this.maxQuerySizeReached = false;
        if (this.dateRange < MAX_QUERY_SIZE) {
          // Case for small date range, displayed in daily frequency
          this.frequency = 1;
        } else {
          // Case for medium date range, displayed in weekly frequency
          this.frequency = 7;
        }
      }
    }

    // Reset chart variables except indices.
    this.progress = 0.05;

    let numTimestampsLoaded = 0;
    const timestampsChronological = MrChart.makeTimestamps(this.endDate,
      this.frequency, this.dateRange);
    const tsToIndexMap = new Map(timestampsChronological.map((ts, idx) => (
      [ts, idx]
    )));
    this.indices = MrChart.makeIndices(timestampsChronological);
    const timestamps = MrChart.sortInBisectOrder(timestampsChronological);
    this.values = new Array(timestamps.length).fill(undefined);

    const fetchPromises = timestamps.map(async (ts) => {
      const data = await this._fetchDataAtTimestamp(ts);
      const index = tsToIndexMap.get(ts);
      this.values[index] = data.issues;
      numTimestampsLoaded += 1;
      const progressValue = numTimestampsLoaded / timestamps.length;
      this.progress = progressValue;

      return data;
    });

    const chartData = await Promise.all(fetchPromises);

    this.dispatchEvent(new Event('allDataLoaded'));

    // Check if the query includes any field values that are not supported.
    const flatUnsupportedFields = chartData.reduce((acc, datum) => {
      if (datum.unsupportedField) {
        acc = acc.concat(datum.unsupportedField);
      }
      return acc;
    }, []);
    this.unsupportedFields = Array.from(new Set(flatUnsupportedFields));

    this.searchLimitReached = chartData.some((d) => d.searchLimitReached);
  }

  async _fetchDataAtTimestamp(timestamp) {
    const params = MrChart.getSearchParams();
    const query = params.get('q');
    const cannedQuery = params.get('can');
    const message = {
      timestamp: timestamp,
      projectName: this.projectName,
      query: query,
      cannedQuery: cannedQuery,
    };
    const response = await prpcClient.call('monorail.Issues',
      'IssueSnapshot', message);
    return {
      date: timestamp * 1000,
      issues: response.snapshotCount[0].count || 0,
      unsupportedField: response.unsupportedField,
      searchLimitReached: response.searchLimitReached,
    };
  }

  _chartData(indices, values) {
    if (this.predRange === 3) { // Hide prediction
      return {
        type: 'line',
        labels: indices,
        datasets: [{
          label: 'Issue count',
          backgroundColor: 'rgb(54, 162, 235)',
          borderColor: 'rgb(54, 162, 235)',
          data: values,
          showLine: true,
          fill: false,
        }],
      };
    }

    const [predictedIndices, originalData, predictedData, maxData, minData] =
      MrChart.getAllData(indices, values, this.dateRange, this.predRange, this.frequency);

    return {
      type: 'scatter',
      labels: indices.concat(predictedIndices),
      datasets: [{
        label: 'Issue count',
        backgroundColor: 'rgb(54, 162, 235)',
        borderColor: 'rgb(54, 162, 235)',
        data: originalData,
        showLine: true,
        fill: false,
      },{
        label: 'Issue count prediction',
        backgroundColor: 'rgb(54, 162, 235)',
        borderColor: 'rgb(54, 162, 235)',
        borderDash: [5,5],
        data: predictedData,
        showLine: true,
        fill: false,
      },{
        label: 'Issue count lower error',
        backgroundColor: 'rgb(210, 228, 239)',
        borderColor: 'rgb(54, 162, 235)',
        borderDash: [5,5],
        data: minData,
        showLine: true,
        fill: false,
      },{
        label: 'Issue count upper error',
        backgroundColor: 'rgb(210, 228, 239)',
        borderColor: 'rgb(54, 162, 235)',
        borderDash: [5,5],
        data: maxData,
        showLine: true,
        fill: '2',
      }],
    };
  }

  // Change date range and frequency based on button clicked
  _setDateRange(dateRange) {
    if (this.dateRange !== dateRange) {
      this.startDate = new Date(this.endDate.getTime() - 1000 * SECONDS_IN_DAY * dateRange);
      this._onDateChanged();
      window.getTSMonClient().recordDateRangeChange(dateRange);
    }
  }

  // Move first, last, and median to the beginning of the array, recursively.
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

  // Populate array of timestamps we want to fetch.
  static makeTimestamps(endDate, frequency, numDays=DEFAULT_NUM_DAYS) {
    if (!endDate) {
      throw new Error('endDate required');
    }
    const endTimeSeconds = Math.round(endDate.getTime() / 1000);
    const timestampsChronological = [];
    for (let i = 0; i < numDays; i += frequency) {
      timestampsChronological.unshift(endTimeSeconds - (SECONDS_IN_DAY * i));
    }
    return timestampsChronological;
  }

  // Convert a string '2018-11-03' to a Date object.
  static dateStringToDate(dateString) {
    if (!dateString) {
      return null;
    }
    const splitDate = dateString.split('-');
    const year = Number.parseInt(splitDate[0]);
    // Month is 0-indexed, so subtract one.
    const month = Number.parseInt(splitDate[1]) - 1;
    const day = Number.parseInt(splitDate[2]);
    return new Date(Date.UTC(year, month, day, 23, 59, 59));
  }

  // Return a URLSearchParams object. Separate method for stubbing.
  static getSearchParams() {
    // TODO(zhangtiff): Make this use page.js's queryParams object instead
    // of parsing URL params multuple times, once charts is integrated with the SPA.
    return new URLSearchParams(document.location.search.substring(1));
  }

  // Returns a Date taken from URL param, defaults to current date
  static getEndDate() {
    const urlParams = MrChart.getSearchParams();
    if (urlParams.has('end-date')) {
      const date = MrChart.dateStringToDate(urlParams.get('end-date'));
      if (date) {
        return date;
      }
    }
    const today = new Date();
    today.setHours(23);
    today.setMinutes(59);
    today.setSeconds(59);
    return today;
  }

  // Returns a Date taken from URL param, defaults to DEFAULT_NUM_DAYS days ago
  static getStartDate(endDate, diff) {
    const urlParams = MrChart.getSearchParams();
    if (urlParams.has('start-date')) {
      const date = MrChart.dateStringToDate(urlParams.get('start-date'));
      if (date) {
        return date;
      }
    }
    const startDate = new Date(endDate.getTime() - 1000 * SECONDS_IN_DAY * diff);
    return startDate;
  }

  static makeIndices(timestamps) {
    const dateFormat = {year: 'numeric', month: 'numeric', day: 'numeric'};
    return timestamps.map((ts) => (
      (new Date(ts * 1000)).toLocaleDateString('en-US', dateFormat)
    ));
  }

  // Get parameter of generated line using linear regression formula
  static linearRegression(values, n) {
    var sumValues = 0;
    var sumsqValues = 0;
    var sumIndices = 0;
    var sumsqIndices = 0;
    var sumMultiply = 0;
    var temp;
    for (var i = 0; i < n; i++) {
      temp = values[values.length-n+i];
      sumValues += temp;
      sumsqValues += temp * temp;
      sumIndices += i;
      sumsqIndices += i * i;
      sumMultiply += i * temp;
    }
    // Calculate linear regression formula for values
    const slope = (n * sumMultiply - sumValues * sumIndices) /
      (n * sumsqIndices - sumIndices * sumIndices);
    const intercept = (sumValues * sumsqIndices - sumIndices * sumMultiply) /
      (n * sumsqIndices - sumIndices * sumIndices);
    return [slope, intercept];
  }

  // Generate predicted future data based on previous data
  static getPredictedData(values, dateRange, interval, frequency) {
    var n, endDateRange;
    if (frequency === 1) { // Display in daily
      n = values.length;
      endDateRange = interval;
    } else { // Display in weekly
      n = Math.floor((DEFAULT_NUM_DAYS+1)/7);
      endDateRange = interval * 7 - 1;
    }
    const [slope, intercept] = MrChart.linearRegression(values, n);
    const endDate = new Date(MrChart.getEndDate().getTime() + 1000 * SECONDS_IN_DAY * endDateRange);
    const timestampsChronological = MrChart.makeTimestamps(endDate, frequency, endDateRange);
    const predictedIndices = MrChart.makeIndices(timestampsChronological);

    // Obtain future data and past data on the generated line
    const predictedValues = [];
    const generatedValues = [];
    for (var i = 0; i < interval; i++) {
      predictedValues.push((i+n) * slope + intercept);
    }
    for (var i = 0; i < n; i++) {
      generatedValues.push(i * slope + intercept);
    }
    return [predictedIndices, predictedValues, generatedValues];
  }

  // Generate error range lines
  static getErrorData(generatedValues, values, predictedValues) {
    var maxDiff = 0;
    var minDiff = 0;
    var tempDiff = 0;
    for (var i = 0; i < generatedValues.length; i++) {
      tempDiff = values[i] - generatedValues[i];
      maxDiff = Math.max(tempDiff, maxDiff);
      minDiff = Math.min(tempDiff, minDiff);
    }
    const maxValues = predictedValues.map(x => x + maxDiff);
    const minValues = predictedValues.map(x => x + minDiff);
    return [maxValues, minValues];
  }

  // Format all data using scattered dot representation for a single chart line
  static getAllData(indices, values, dateRange, predRange, frequency) {
    var interval;
    switch(predRange) {
      case 0:
        interval = frequency === 1 ? 30 : 4;
        break;
      case 1:
        interval = frequency === 1 ? 90 : 13;
        break;
      case 2:
        interval = Math.floor((dateRange+1) / (frequency * 2));
        break;
    }

    const [predictedIndices, predictedValues, generatedValues] =
      MrChart.getPredictedData(values, dateRange, interval, frequency);
    const [maxValues, minValues] =
      MrChart.getErrorData(generatedValues, values, predictedValues);
    const n = values.length;

    const originalData = [];
    const predictedData = [{x:indices[n-1], y:values[n-1]}];
    const maxData = [{x:indices[n-1], y:values[n-1]}];
    const minData = [{x:indices[n-1], y:values[n-1]}];
    for (var i = 0; i < n; i++) {
      originalData.push({x:indices[i], y:values[i]});
    }
    for (var i = 0; i < predictedValues.length; i++) {
      predictedData.push({x:predictedIndices[i], y:predictedValues[i]});
      maxData.push({x:predictedIndices[i], y:maxValues[i]});
      minData.push({x:predictedIndices[i], y:minValues[i]});
    }
    return [predictedIndices, originalData, predictedData, maxData, minData]
  }
}

customElements.define('mr-chart', MrChart);
