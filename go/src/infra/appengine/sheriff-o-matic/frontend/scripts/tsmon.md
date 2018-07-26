<a name="TSMon"></a>

## TSMon
TSMon is a client proxy for chrome-infra's ts_mon server libraries.

**Kind**: global class  

* [TSMon](#TSMon)
    * [.now()](#TSMon+now)
    * [.xsrfToken()](#TSMon+xsrfToken)
    * [.flush()](#TSMon+flush)
    * [.measure()](#TSMon+measure)
    * [.bool()](#TSMon+bool)
    * [.counter()](#TSMon+counter)
    * [.cumulativeDistribution()](#TSMon+cumulativeDistribution)
    * [.float()](#TSMon+float)
    * [.int()](#TSMon+int)
    * [.string()](#TSMon+string)

<a name="TSMon+now"></a>

### tsMon.now()
Returns the current time in milliseconds.

**Kind**: instance method of [<code>TSMon</code>](#TSMon)  
<a name="TSMon+xsrfToken"></a>

### tsMon.xsrfToken()
Returns an xsrf token for requests to send metrics back to the server.
    This is SoM-specific in its current state. Passing in via constructor
    would be fine, so would subclassing and overriding xsrfToken() to do
    something app-specific (custom token refresh logic, e.g.).

**Kind**: instance method of [<code>TSMon</code>](#TSMon)  
<a name="TSMon+flush"></a>

### tsMon.flush()
Sends buffered metric measurements back to the server.

**Kind**: instance method of [<code>TSMon</code>](#TSMon)  
<a name="TSMon+measure"></a>

### tsMon.measure()
Records one metric measurement, possibly buffering and/or flushing any
    previously buffered measurements to the server.

**Kind**: instance method of [<code>TSMon</code>](#TSMon)  
<a name="TSMon+bool"></a>

### tsMon.bool()
Returns a new boolean metric.

**Kind**: instance method of [<code>TSMon</code>](#TSMon)  
<a name="TSMon+counter"></a>

### tsMon.counter()
Returns a new counter metric.

**Kind**: instance method of [<code>TSMon</code>](#TSMon)  
<a name="TSMon+cumulativeDistribution"></a>

### tsMon.cumulativeDistribution()
Returns a new cumulative distribution metric.

**Kind**: instance method of [<code>TSMon</code>](#TSMon)  
<a name="TSMon+float"></a>

### tsMon.float()
Returns a new float metric.

**Kind**: instance method of [<code>TSMon</code>](#TSMon)  
<a name="TSMon+int"></a>

### tsMon.int()
Returns a new int metric.

**Kind**: instance method of [<code>TSMon</code>](#TSMon)  
<a name="TSMon+string"></a>

### tsMon.string()
Returns a new string metric.

**Kind**: instance method of [<code>TSMon</code>](#TSMon)  
