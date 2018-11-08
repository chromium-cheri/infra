# Front-end Monitoring How-To

You can use ts-mon.js to instrument your front-end code, view metrics in your
dashboards, and set up alerts based on those metrics. This document shows
you how to set up ts_mon monitoring on the front-end.

The front-end library lives at
[crdx/chopsui/tsmon-client.js](../crdx/chopsui/tsmon-client.js). Import it
on your page to get started. You might need to symlink in the `chopsui`
directory and serve it.

```html
<script
  type="module"
  async
  src="path/to/chopsui/tsmon-client.js">
</script>
```

Next, in your JS, instantiate the client and register a metric. It's good to
pass a unique id for each user session in the `client_id` field, and the GAE
version in the `host_name` field.

```js
const tsMon = new window.chops.tsmon.TSMonClient();

const metric = tsMon.cumulativeDistribution(
  'yourapp/frontend/rutabaga_load_latency',
  'Latency for loading rutabagas.',
  null, (new Map([
      ['client_id', TSMonClient.stringField('client_id')],
      ['host_name', TSMonClient.stringField('host_name')],
    ])),
  ),
```

You'll also need to set up the server-side proxy handler. For Python, subclass
the handler like this:

```python
from gae_ts_mon.handlers import TSMonJSHandler


# For now, metrics need to be declared twice, once client side and once server side.
RUTABAGA_LATENCY_METRIC = ts_mon.CumulativeDistributionMetric(
  'yourapp/frontend/rutabaga_load_latency',
  'Latency for loading rutabagas.',
  field_spec=[
    ts_mon.StringField('client_id'),
    ts_mon.StringField('host_name')])


class YourAppTSMonJSHandler(TSMonJSHandler):

  def __init__(self, request=None, response=None):
    super(YourAppTSMonJSHandler, self).__init__(request, response)
    self.register_metrics([RUTABAGA_LATENCY_METRIC])

  def xsrf_is_valid(self, _body):
    # Do your own XSRF checking here.
    return True
```

Then in JavaScript when something comes up that you want to measure:

```js
const elapsedMs = new Date().getTime() - startTime;

const metricFields = new Map([
  ['client_id', window.client_id], // fill this in
  ['host_name', window.GAE_app_version], // fill this in
]);
metric.add(elapsedMs, metricFields);
```

Metrics are flushed automatically by the JS handler every 60 seconds.

The types of metrics you can measure are the same as the back-end ts_mon library.
See [crdx/chopsui/tsmon-client.js](../crdx/chopsui/tsmon-client.js) for more
details.
