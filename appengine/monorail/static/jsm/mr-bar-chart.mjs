import '/node_modules/chart.js/dist/Chart.min.js';



class MrBarChart extends HTMLElement {

  static is() {
    return 'mr-bar-chart';
  }

  constructor() {
    super();

    this.projectName = this.getAttribute('project-name');
    if (!this.projectName || !this.projectName.length) {
      throw new Error('Attribute `project-name` required.');
    }
  }

  async connectedCallback() {
    const shadowRoot = this.attachShadow({mode: 'open'});
    shadowRoot.appendChild(this._template().content.cloneNode(true));

    await this._fetchData();

    const ctx = shadowRoot.getElementById('canvas').getContext('2d');
    this.chart = new window.Chart(ctx, this._chartConfig());
  }

  _fetchData() {
    // Populate array of timestamps we want to fetch.
    const currentUnixSeconds = Math.round((new Date()).getTime() / 1000);
    const secondsInDay = 24 * 60 * 60;
    const numDays = 30;
    const timestamps = [];
    for (let i = 0; i < numDays; i++) {
      timestamps.push(currentUnixSeconds - (secondsInDay * i));
    }

    const dateFormat = { year: 'numeric', month: 'numeric', day: 'numeric' };
    this.indices = timestamps.map(ts => (
      (new Date(ts * 1000)).toLocaleDateString('en-US', dateFormat)
    ));
    this.indices.reverse();

    const fetchPromises = timestamps.map((ts) => this._fetchDataAtTimestamp(ts));
    return Promise.all(fetchPromises).then(chartData => {
      this.values = chartData.map((data) => data.issues);
      const maxVal = this.values.reduce((acc, val) => (
        (val > acc) ? val : acc
      ), 0);

      // Calculate unsupported fields.
      const flatUnsupportedFields = chartData.reduce((acc, datum) => {
        acc = acc.concat(datum.unsupportedField);
        return acc;
      }, []);
      this.unsupportedFields = Array.from(new Set(flatUnsupportedFields));
    });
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

  _chartConfig() {
    const chartColors = {
      red: 'rgb(255, 99, 132)',
      orange: 'rgb(255, 159, 64)',
      yellow: 'rgb(255, 205, 86)',
      green: 'rgb(75, 192, 192)',
      blue: 'rgb(54, 162, 235)',
      purple: 'rgb(153, 102, 255)',
      grey: 'rgb(201, 203, 207)'
    };

    return {
      type: 'line',
      data: {
        labels: this.indices,
        datasets: [{
          label: 'Issue count',
          backgroundColor: chartColors.red,
          borderColor: chartColors.red,
          data: this.values,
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
    // Warning: do not interpolate variables into the below template.
    tmpl.innerHTML = `
      <style>:host {}</style>
      <div>
        <canvas id="canvas"></canvas>
      </div>
    `;
    return tmpl;
  }

}

customElements.define(MrBarChart.is(), MrBarChart);

