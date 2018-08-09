// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package jstsmon

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/tsmon/distribution"
	"go.chromium.org/luci/common/tsmon/field"
	"go.chromium.org/luci/common/tsmon/metric"
	"go.chromium.org/luci/common/tsmon/types"
	"go.chromium.org/luci/server/auth/xsrf"
	"go.chromium.org/luci/server/router"
)

// TSMonJSProxy proxies requests from javascript clients to ts_mon.
type TSMonJSProxy struct {
	jobName   string
	whitelist map[string]struct{}
	endpoint  *url.URL

	metricsLock *sync.Mutex
	metrics     map[string]types.Metric
}

// NewTSMonJSProxy creates a new ts_mon proxy handler for javascript clients.
func NewTSMonJSProxy(jobName string, whitelist ...string) *TSMonJSProxy {
	ret := &TSMonJSProxy{
		jobName:     jobName,
		whitelist:   map[string]struct{}{},
		metricsLock: &sync.Mutex{},
		metrics:     map[string]types.Metric{},
	}

	for _, m := range whitelist {
		ret.whitelist[m] = struct{}{}
	}

	ep, err := url.Parse("https://prodxmon-pa.googleapis.com/v1:insert")
	if err != nil {
		panic(err)
	}

	ret.endpoint = ep
	return ret
}

type rawMetricValue struct {
	MetricInfo     *types.MetricInfo
	MetricMetadata *types.MetricMetadata
	Cells          []rawMetricCell
}

type rawMetricCell struct {
	Value       interface{}
	Fields      []interface{}
	TimestampMs int64
}

type rawMetricsReq struct {
	XSRFToken string           `json:"xsrf_token"`
	Metrics   []rawMetricValue `json:"metrics"`
}

func (p *TSMonJSProxy) getOrCreateMetric(c context.Context, met rawMetricValue) (types.Metric, error) {
	var tsmet types.Metric
	info := met.MetricInfo
	meta := met.MetricMetadata

	// TODO: See if sync.Map is a better fit for this use case. Locking the entire map
	// when we only need to lock one entry is excessive.
	p.metricsLock.Lock()
	defer p.metricsLock.Unlock()
	tsmet, ok := p.metrics[info.Name]
	if ok {
		return tsmet, nil
	}

	switch info.ValueType {
	case types.NonCumulativeIntType:
		tsmet = metric.NewInt(info.Name, info.Description, meta, info.Fields...)
	case types.CumulativeIntType:
		tsmet = metric.NewCounter(info.Name, info.Description, meta, info.Fields...)
	case types.NonCumulativeFloatType:
		tsmet = metric.NewFloat(info.Name, info.Description, meta, info.Fields...)
	case types.CumulativeFloatType:
		tsmet = metric.NewFloatCounter(info.Name, info.Description, meta, info.Fields...)
	case types.StringType:
		tsmet = metric.NewString(info.Name, info.Description, meta, info.Fields...)
	case types.BoolType:
		tsmet = metric.NewBool(info.Name, info.Description, meta, info.Fields...)
	case types.CumulativeDistributionType:
		// TODO: client-specified bucketers?
		tsmet = metric.NewCumulativeDistribution(info.Name, info.Description, meta, distribution.DefaultBucketer, info.Fields...)
	case types.NonCumulativeDistributionType:
		tsmet = metric.NewNonCumulativeDistribution(info.Name, info.Description, meta, distribution.DefaultBucketer, info.Fields...)
	default:
		logging.Errorf(c, "unknown ValueType: %v for metric %q", info.ValueType, info.Name)
		return nil, fmt.Errorf("unknown ValueType: %v", info.ValueType)
	}
	p.metrics[info.Name] = tsmet

	return tsmet, nil
}

// RawHandler constructs types.Cell values for POSTed data in JSON and just sends
// it to tsmon without doing any kind of checks besides XSRF
func (p *TSMonJSProxy) RawHandler(ctx *router.Context) {
	c, w, r := ctx.Context, ctx.Writer, ctx.Request

	req := &rawMetricsReq{}
	if err := json.NewDecoder(r.Body).Decode(req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(err.Error()))
		return
	}

	if err := xsrf.Check(c, req.XSRFToken); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(err.Error()))
		logging.Errorf(c, "xsrf check error: %+v", err)
		return
	}

	for _, met := range req.Metrics {
		info := met.MetricInfo
		tsmet, err := p.getOrCreateMetric(c, met)
		if err != nil {
			w.Write([]byte(err.Error()))
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		// Calls to Add and Set pass field values as raw value types, and the field name
		// mapping is determined by the order of the variadic fields... param values.
		getFields := func(in ...interface{}) ([]interface{}, error) {
			if len(in) != len(info.Fields) {
				logging.Errorf(c, "wrong fields: %+v", in)
				return nil, fmt.Errorf("expected %d fields but got %d", len(info.Fields), len(in))
			}
			ret := []interface{}{}
			for i, v := range in {
				switch info.Fields[i].Type {
				case field.StringType:
					s, ok := v.(string)
					if !ok {
						return nil, fmt.Errorf("couldn't cast %T to string", v)
					}
					ret = append(ret, s)
				case field.IntType:
					n, ok := v.(float64)
					if !ok {
						return nil, fmt.Errorf("couldn't cast %T to float64", v)
					}
					ret = append(ret, int64(n))
				case field.BoolType:
					b, ok := v.(bool)
					if !ok {
						return nil, fmt.Errorf("couldn't cast field %s: %T to bool (%d)", info.Fields[i].Name, v, field.BoolType)
					}
					ret = append(ret, b)
				default:
					return nil, fmt.Errorf("unrecognized field type: %v", info.Fields[i])
				}
			}
			return ret, nil
		}

		for _, metValue := range met.Cells {
			// Proxy the client-side timestamp for the measurement.
			// TODO: sanity-check these since client timestamps can be all kindsa wack
			// and not always trustworthy.
			t := time.Unix(metValue.TimestampMs/1000, 0)
			tsmet.SetFixedResetTime(t)

			fields, err := getFields(metValue.Fields...)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(fmt.Sprintf("couldn't parse metric field values for %s: %s", info.Name, err.Error())))
				return
			}

			switch tsmet.(type) {
			case metric.Bool:
				boolVal, ok := metValue.Value.(bool)
				if !ok {
					w.WriteHeader(http.StatusBadRequest)
					w.Write([]byte(fmt.Sprintf("could not cast metric %s to bool: %T", info.Name, metValue.Value)))
					return
				}
				boolMet := tsmet.(metric.Bool)
				boolMet.Set(c, boolVal, fields...)
			case metric.Counter:
				intVal, ok := metValue.Value.(float64)
				if !ok {
					w.WriteHeader(http.StatusBadRequest)
					w.Write([]byte(fmt.Sprintf("could not cast counter metric to int: %T", info.Name, metValue.Value)))
					return
				}
				counterMet := tsmet.(metric.Counter)
				counterMet.Add(c, int64(intVal), fields...)
			case metric.CumulativeDistribution:
				floatVal, ok := metValue.Value.(float64)
				if !ok {
					w.WriteHeader(http.StatusBadRequest)
					w.Write([]byte("could not cast metric to float for non-cumulative distribution: " + info.Name))
					return
				}
				cMet := tsmet.(metric.CumulativeDistribution)
				cMet.Add(c, floatVal, fields...)
			case metric.Float:
				floatVal, ok := metValue.Value.(float64)
				if !ok {
					w.WriteHeader(http.StatusBadRequest)
					w.Write([]byte(fmt.Sprintf("could not cast float metric to float: %T", info.Name, metValue.Value)))
					return
				}
				counterMet := tsmet.(metric.Float)
				counterMet.Set(c, floatVal, fields...)
			case metric.FloatCounter:
				floatVal, ok := metValue.Value.(float64)
				if !ok {
					w.WriteHeader(http.StatusBadRequest)
					w.Write([]byte(fmt.Sprintf("could not cast float counter metric to float: %T", info.Name, metValue.Value)))
					return
				}
				counterMet := tsmet.(metric.Counter)
				counterMet.Add(c, int64(floatVal), fields...)
			case metric.Int:
				intVal, ok := metValue.Value.(float64)
				if !ok {
					w.WriteHeader(http.StatusBadRequest)
					w.Write([]byte("could not cast metric to int: " + info.Name))
					return
				}
				intMet := tsmet.(metric.Int)
				intMet.Set(c, int64(intVal), fields...)
			case metric.String:
				strVal, ok := metValue.Value.(string)
				if !ok {
					w.WriteHeader(http.StatusBadRequest)
					w.Write([]byte("could not cast metric to string: " + info.Name))
					return
				}
				strMet := tsmet.(metric.String)
				strMet.Set(c, strVal, fields...)
			default:
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(fmt.Sprintf("Unrecognized metric type: %T ", tsmet)))
				return
			}
		}
	}

	w.Write([]byte("ok"))
}
