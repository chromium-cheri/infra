// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package jstsmon

import (
	"context"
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

// TSMonJSProxy proxies requests from javascript clients to ts_mon.
type TSMonJSProxy struct {
	jobName string
	metrics map[string]types.Metric
}

// NewTSMonJSProxy creates a new ts_mon proxy handler for javascript clients.
func NewTSMonJSProxy(jobName string, metrics ...types.Metric) *TSMonJSProxy {
	ret := &TSMonJSProxy{
		jobName: jobName,
		metrics: map[string]types.Metric{},
	}

	for _, m := range metrics {
		ret.metrics[m.Info().Name] = m
	}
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

func getFields(c context.Context, info types.MetricInfo, in ...interface{}) ([]interface{}, error) {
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

func applyMetric(c context.Context, tsmet types.Metric, metValue rawMetricCell, fields ...interface{}) error {
	info := tsmet.Info()
	switch tsmet.(type) {
	case metric.Bool:
		boolVal, ok := metValue.Value.(bool)
		if !ok {
			return fmt.Errorf("could not cast metric %s to bool: %T", info.Name, metValue.Value)
		}
		boolMet := tsmet.(metric.Bool)
		boolMet.Set(c, boolVal, fields...)
	case metric.Counter:
		intVal, ok := metValue.Value.(float64)
		if !ok {
			return fmt.Errorf("could not cast counter metric %s to int: %T", info.Name, metValue.Value)
		}
		counterMet := tsmet.(metric.Counter)
		// TODO(CL): Should this also be .Set?
		counterMet.Add(c, int64(intVal), fields...)
	case metric.CumulativeDistribution:
		floatVal, ok := metValue.Value.(float64)
		if !ok {
			return fmt.Errorf("could not cast non-cumulative distribution metric %s to float :%T"+info.Name, metValue.Value)
		}
		cMet := tsmet.(metric.CumulativeDistribution)
		cMet.Set(c, floatVal, fields...)
	case metric.Float:
		floatVal, ok := metValue.Value.(float64)
		if !ok {
			return fmt.Errorf("could not cast float metric %s to float: %T", info.Name, metValue.Value)
		}
		counterMet := tsmet.(metric.Float)
		// Using .Set not .Add since we assume the client pre-accumulates these
		// metrics at the approximate resolution of 1-minute increments.
		counterMet.Set(c, floatVal, fields...)
	case metric.FloatCounter:
		floatVal, ok := metValue.Value.(float64)
		if !ok {
			return fmt.Errorf("could not cast float counter metric %s to float: %T", info.Name, metValue.Value)
		}
		counterMet := tsmet.(metric.Counter)
		// TODO(CL): Should this also be .Set?
		counterMet.Add(c, int64(floatVal), fields...)
	case metric.Int:
		intVal, ok := metValue.Value.(float64)
		if !ok {
			return fmt.Errorf("could not cast metric %s to int: %T", info.Name, metValue.Value)
		}
		intMet := tsmet.(metric.Int)
		intMet.Set(c, int64(intVal), fields...)
	case metric.String:
		strVal, ok := metValue.Value.(string)
		if !ok {
			return fmt.Errorf("could not cast metric %s to string: %T", info.Name, metValue.Value)
		}
		strMet := tsmet.(metric.String)
		strMet.Set(c, strVal, fields...)
	default:
		return fmt.Errorf("Unrecognized metric type for %s: %T ", info.Name, tsmet)
	}
	return nil
}

// GetMetricDefinitions is a GET handler that returns the metric definitions
// for use by the JavaScript ts_mon client.
func (p *TSMonJSProxy) GetMetricDefinitions(ctx *router.Context) {
	if err := json.NewEncoder(ctx.Writer).Encode(p.metrics); err != nil {
		ctx.Writer.WriteHeader(http.StatusInternalServerError)
		ctx.Writer.Write([]byte(err.Error()))
		return
	}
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
		tsmet, ok := p.metrics[met.MetricInfo.Name]
		// TODO: compare the MetricInfo passed from js client to what we have
		// in p.metrics. They should be the same. Version skew during deployment
		// may create conditions where the definition on the server has changed from
		// what is running in currently loaded browser clients.
		if !ok {
			w.Write([]byte(fmt.Sprintf("unrecognized metric: %q", met.MetricInfo.Name)))
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		info := tsmet.Info()

		for _, metValue := range met.Cells {
			// Proxy the client-side timestamp for the measurement.
			// TODO: sanity-check these since client timestamps can be all kindsa wack
			// and not always trustworthy.
			t := time.Unix(metValue.TimestampMs/1000, 0)
			tsmet.SetFixedResetTime(t)

			fields, err := getFields(c, info, metValue.Fields...)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(fmt.Sprintf("couldn't parse metric field values for %s: %s", info.Name, err.Error())))
				return
			}

			if err := applyMetric(c, tsmet, metValue, fields...); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(err.Error()))
				return
			}
		}
	}

	w.Write([]byte("ok"))
}
