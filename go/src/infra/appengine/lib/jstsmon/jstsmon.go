// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package jstsmon

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/tsmon/field"
	"go.chromium.org/luci/common/tsmon/metric"
	"go.chromium.org/luci/common/tsmon/types"
	"go.chromium.org/luci/server/auth/xsrf"
	"go.chromium.org/luci/server/router"
)

// TODO: js-generator that produces init JS code out of server-side declared
// metrics. Then the client should only be able to use those.

// TSMonJSProxy proxies requests from javascript clients to ts_mon.
type TSMonJSProxy struct {
	metrics map[string]types.Metric
}

// NewTSMonJSProxy creates a new proxy with the supplied metric declarations.
func NewTSMonJSProxy(metrics ...types.Metric) *TSMonJSProxy {
	ret := &TSMonJSProxy{metrics: map[string]types.Metric{}}
	for _, met := range metrics {
		ret.metrics[met.Info().Name] = met
	}

	return ret
}

type metricValue struct {
	Name        string
	Value       interface{}
	Fields      []interface{}
	TimestampMs int64
}

type metricsReq struct {
	XSRFToken string        `json:"xsrf_token"`
	Metrics   []metricValue `json:"metrics"`
}

// PostHandler handles uncaught javascript errors reported by the client.
func (p *TSMonJSProxy) PostHandler(ctx *router.Context) {
	c, w, r := ctx.Context, ctx.Writer, ctx.Request

	req := &metricsReq{}

	if err := json.NewDecoder(r.Body).Decode(req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(err.Error()))
		return
	}

	if err := xsrf.Check(c, req.XSRFToken); err != nil {
		// TODO: actually return a 403.
		//errStatus(c, w, http.StatusForbidden, err.Error())
		logging.Errorf(c, "xsrf check error: %+v", err)
		//return
	}

	logging.Infof(c, "got ts_mon metrics request: %+v", req.Metrics)

	for _, metValue := range req.Metrics {
		tsmet, ok := p.metrics[metValue.Name]
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("unrecognized metric name: " + metValue.Name))
			return
		}

		// Proxy the client-side timestamp for the measurement.
		// TODO: sanity-check these since client timestamps can be all kindsa wack
		// and not always trustworthy.
		t := time.Unix(metValue.TimestampMs/1000, 0)
		tsmet.SetFixedResetTime(t)

		info := tsmet.Info()
		// Calls to Add and Set pass field values as raw value types, and the field name
		// mapping is determined by the order of the variadic fields... param values.
		fieldTypes := []field.Type{}
		for _, f := range info.Fields {
			fieldTypes = append(fieldTypes, f.Type)
		}

		getFields := func(in ...interface{}) ([]interface{}, error) {
			if len(in) != len(fieldTypes) {
				logging.Errorf(c, "wrong fields: %+v", in)
				return nil, fmt.Errorf("expected %d fields but got %d", len(fieldTypes), len(in))
			}
			ret := []interface{}{}
			for i, v := range in {
				switch fieldTypes[i] {
				case field.StringType:
					s, ok := v.(string)
					if !ok {
						return nil, fmt.Errorf("couldn't cast %T to string", v)
					}
					ret = append(ret, s)
				case field.IntType:
					n, ok := v.(int64)
					if !ok {
						return nil, fmt.Errorf("couldn't cast %T to int64", v)
					}
					ret = append(ret, n)
				case field.BoolType:
					b, ok := v.(int64)
					if !ok {
						return nil, fmt.Errorf("couldn't cast %T to bool", v)
					}
					ret = append(ret, b)
				default:
					return nil, fmt.Errorf("unrecognized field type: %v", fieldTypes[i])
				}
			}
			return ret, nil
		}

		fields, err := getFields(metValue.Fields...)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(fmt.Sprintf("couldn't parse metric field values for %s: %s", metValue.Name, err)))
			return
		}

		switch tsmet.(type) {
		case metric.Bool:
			boolVal, ok := metValue.Value.(bool)
			if !ok {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(fmt.Sprintf("could not cast metric %s to bool: %T", metValue.Name, metValue.Value)))
				return
			}
			boolMet := tsmet.(metric.Bool)
			boolMet.Set(c, boolVal, fields...)
		case metric.Counter:
			intVal, ok := metValue.Value.(float64)
			if !ok {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(fmt.Sprintf("could not cast counter metric to int: %T", metValue.Name, metValue.Value)))
				return
			}
			counterMet := tsmet.(metric.Counter)
			counterMet.Add(c, int64(intVal), fields...)
		case metric.CumulativeDistribution:
			floatVal, ok := metValue.Value.(float64)
			if !ok {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte("could not cast metric to float for non-cumulative distribution: " + metValue.Name))
				return
			}
			cMet := tsmet.(metric.CumulativeDistribution)
			cMet.Add(c, floatVal, fields...)
		case metric.Float:
			floatVal, ok := metValue.Value.(float64)
			if !ok {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(fmt.Sprintf("could not cast float metric to float: %T", metValue.Name, metValue.Value)))
				return
			}
			counterMet := tsmet.(metric.Float)
			counterMet.Set(c, floatVal, fields...)
		case metric.FloatCounter:
			floatVal, ok := metValue.Value.(float64)
			if !ok {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(fmt.Sprintf("could not cast float counter metric to float: %T", metValue.Name, metValue.Value)))
				return
			}
			counterMet := tsmet.(metric.Counter)
			counterMet.Add(c, int64(floatVal), fields...)
		case metric.Int:
			intVal, ok := metValue.Value.(float64)
			if !ok {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte("could not cast metric to int: " + metValue.Name))
				return
			}
			intMet := tsmet.(metric.Int)
			intMet.Set(c, int64(intVal), fields...)
		case metric.String:
			strVal, ok := metValue.Value.(string)
			if !ok {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte("could not cast metric to string: " + metValue.Name))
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

	// Do reflection here to map fields to metric vars.
	logging.Errorf(c, "tsmon request: %+v", req)
}
