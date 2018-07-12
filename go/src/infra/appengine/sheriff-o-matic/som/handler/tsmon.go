// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	//"time"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/tsmon/field"
	"go.chromium.org/luci/common/tsmon/metric"
	"go.chromium.org/luci/common/tsmon/types"
	"go.chromium.org/luci/server/auth/xsrf"
	"go.chromium.org/luci/server/router"
)

// TODO: js-generator that produces init JS code out of server-side declared
// metrics. Then the client should only be able to use those.

type TSMonJSProxy struct {
	Metrics map[string]types.Metric
}

func NewTSMonJSProxy(metrics ...types.Metric) *TSMonJSProxy {
	ret := &TSMonJSProxy{Metrics: map[string]types.Metric{}}
	for _, met := range metrics {
		ret.Metrics[met.Info().Name] = met
	}

	return ret
}

type MetricValue struct {
	Name      string
	Value     interface{}
	Fields    []interface{}
	Timestamp int
}

type MetricsReq struct {
	XSRFToken string        `json:"xsrf_token"`
	Metrics   []MetricValue `json:"metrics"`
}

// TODO: helper func to pull types.Field out of POSTed data.

// PostHandler handles uncaught javascript errors reported by the client.
func (p *TSMonJSProxy) PostHandler(ctx *router.Context) {
	c, w, r := ctx.Context, ctx.Writer, ctx.Request

	req := &MetricsReq{}
	if err := json.NewDecoder(r.Body).Decode(req); err != nil {
		errStatus(c, w, http.StatusBadRequest, err.Error())
		return
	}

	if err := xsrf.Check(c, req.XSRFToken); err != nil {
		// TODO: actually return a 403.
		//errStatus(c, w, http.StatusForbidden, err.Error())
		logging.Errorf(c, "xsrf check error: %+v", err)
		//return
	}

	for _, metValue := range req.Metrics {
		tsmet, ok := p.Metrics[metValue.Name]
		if !ok {
			errStatus(c, w, http.StatusBadRequest, "Unrecognized metric name: "+metValue.Name)
			logging.Errorf(c, "unknown tsmon metric name: %q", metValue.Name)
			return
		}

		// Switch on the metric type.
		// TODO: Pull out timestamps from the POST data and assign to metrics using
		// types.Metric#SetFixedResetTime(...)
		info := tsmet.Info()
		// Calls to Add and Set pass field values as raw value types, and the field name
		// mapping is determined by the order of the variadic fields... param values.
		fieldTypes := []field.Type{}
		for _, f := range info.Fields {
			fieldTypes = append(fieldTypes, f.Type)
		}

		getFields := func(in ...interface{}) ([]interface{}, error) {
			if len(in) != len(fieldTypes) {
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

		fields, err := getFields(metValue.Fields)
		if err != nil {
			errStatus(c, w, http.StatusBadRequest, "couldn't parse metric field values for "+metValue.Name)
			return
		}

		switch t := tsmet.(type) {
		case metric.Bool:
			boolVal, ok := metValue.Value.(bool)
			if !ok {
				errStatus(c, w, http.StatusBadRequest, "could not cast metric to bool: "+metValue.Name)
				return
			}
			boolMet := tsmet.(metric.Bool)
			boolMet.Set(c, boolVal, fields)
		case metric.Counter:
			intVal, ok := metValue.Value.(float64)
			if !ok {
				errStatus(c, w, http.StatusBadRequest, fmt.Sprintf("could not cast counter metric to int: %T", metValue.Name, metValue.Value))
				return
			}
			counterMet := tsmet.(metric.Counter)
			counterMet.Add(c, int64(intVal), fields)
		case metric.CumulativeDistribution:
		// TODO
		case metric.Float:
			floatVal, ok := metValue.Value.(float64)
			if !ok {
				errStatus(c, w, http.StatusBadRequest, fmt.Sprintf("could not cast float metric to float: %T", metValue.Name, metValue.Value))
				return
			}
			counterMet := tsmet.(metric.Float)
			counterMet.Set(c, floatVal, fields)
		case metric.FloatCounter:
			floatVal, ok := metValue.Value.(float64)
			if !ok {
				errStatus(c, w, http.StatusBadRequest, fmt.Sprintf("could not cast float counter metric to float: %T", metValue.Name, metValue.Value))
				return
			}
			counterMet := tsmet.(metric.Counter)
			counterMet.Add(c, int64(floatVal), fields)
		case metric.Int:
			intVal, ok := metValue.Value.(float64)
			if !ok {
				errStatus(c, w, http.StatusBadRequest, "could not cast metric to int: "+metValue.Name)
				return
			}
			intMet := tsmet.(metric.Int)
			intMet.Set(c, int64(intVal), fields)
		case metric.NonCumulativeDistribution:
			/*
				floatVal, ok := metValue.Value.(float64)
				if !ok {
					errStatus(c, w, http.StatusBadRequest, "could not cast metric to float for non-cumulative distribution: "+metValue.Name)
					return
				}
				ncMet := tsmet.(metric.CumulativeDistribution)
				// TODO: proxy fields out of metValue.Dims. /shrug...
				ncMet.Set(c, floatVal, fields)
			*/
		case metric.String:
		// TODO
		default:
			errStatus(c, w, http.StatusBadRequest, fmt.Sprintf("Unrecognized metric type: %T ", tsmet))
			logging.Errorf(c, "unknown tsmon metric type: %T", t)
			return
		}
	}

	// Do reflection here to map fields to metric vars.
	logging.Errorf(c, "tsmon request: %+v", req)
}
