class SnapshotChart {
  constructor(chartID) {
    this.chartID = chartID;
    this.fetchDataAndDraw();
  }

  async fetchTimestamp(timestamp) {
    let params = new URLSearchParams(document.location.search.substring(1));
    let q = params.get("q");

    const response = await fetch(`/p/rutabaga/feeds/snapshotCounts?timestamp=${timestamp}&q=${q}`);
    const responseText = await response.text();
    const data = JSON.parse(responseText.substr(5));
    return {date: timestamp * 1000, issues: data.results.total};
  }

  async fetchDataAndDraw() {
    const currentUnixSeconds = Math.round((new Date()).getTime() / 1000);
    const secondsInWeek = 7 * 24 * 60 * 60;
    const timestamps = [
      currentUnixSeconds - (secondsInWeek * 2),
      currentUnixSeconds - (secondsInWeek * 1),
      currentUnixSeconds,
    ];
    const chartData = await Promise.all(timestamps.map(this.fetchTimestamp));
    this.drawChart(chartData);
  }

  drawChart(data) {
    var svg = d3.select(`svg#${this.chartID}`),
        margin = {top: 20, right: 20, bottom: 30, left: 40},
        width = +svg.attr("width") - margin.left - margin.right,
        height = +svg.attr("height") - margin.top - margin.bottom;

    var x = d3.scaleBand().rangeRound([0, width]).padding(0.1),
        y = d3.scaleLinear().rangeRound([height, 0]);

    var g = svg.append("g")
        .attr("transform", "translate(" + margin.left + "," + margin.top + ")");

    x.domain(data.map(d => d.date));
    y.domain([0, d3.max(data, function(d) { return d.issues; })]);

    g.append("g")
        .attr("class", "axis axis--x")
        .attr("transform", "translate(0," + height + ")")
        .call(d3.axisBottom(x).tickFormat(d3.timeFormat("%Y-%m-%d")));

    g.append("g")
        .attr("class", "axis axis--y")
        .call(d3.axisLeft(y))
      .append("text")
        .attr("transform", "rotate(-90)")
        .attr("y", 6)
        .attr("dy", "0.71em")
        .attr("text-anchor", "end")
        .text("Issues");

    g.selectAll(".bar")
      .data(data)
      .enter().append("rect")
        .attr("class", "bar")
        .attr("x", function(d) { return x(d.date); })
        .attr("y", function(d) { return y(d.issues); })
        .attr("width", x.bandwidth())
        .attr("height", function(d) { return height - y(d.issues); });
  }
}

