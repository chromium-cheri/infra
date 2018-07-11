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

type DimensionValue struct {
	Name  string
	Value interface{}
}

type MetricValue struct {
	Name      string
	Value     interface{}
	Dims      []DimensionValue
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

		fields := []field.Field{}

		// Switch on the metric type.
		// TODO: Pull out timestamps from the POST data and assign to metrics using
		// types.Metric#SetFixedResetTime(...)
		switch t := tsmet.(type) {
		case metric.Bool:
			boolVal, ok := metValue.Value.(bool)
			if !ok {
				errStatus(c, w, http.StatusBadRequest, "could not cast metric to bool: "+metValue.Name)
				return
			}
			boolMet := tsmet.(metric.Bool)
			// TODO: proxy fields out of metValue.Dims. /shrug...
			boolMet.Set(c, boolVal, fields)
		case metric.Counter:
			intVal, ok := metValue.Value.(float64)
			if !ok {
				errStatus(c, w, http.StatusBadRequest, fmt.Sprintf("could not cast counter metric to int: %T", metValue.Name, metValue.Value))
				return
			}
			counterMet := tsmet.(metric.Counter)
			// TODO: proxy fields out of metValue.Dims. /shrug...
			counterMet.Add(c, int64(intVal), fields)
		case metric.CumulativeDistribution:
		case metric.Float:
		case metric.FloatCounter:
		case metric.Int:
			intVal, ok := metValue.Value.(float64)
			if !ok {
				errStatus(c, w, http.StatusBadRequest, "could not cast metric to int: "+metValue.Name)
				return
			}
			intMet := tsmet.(metric.Int)
			// TODO: proxy fields out of metValue.Dims. /shrug...
			intMet.Set(c, int64(intVal), fields)
		case metric.NonCumulativeDistribution:
		case metric.String:
		default:
			errStatus(c, w, http.StatusBadRequest, fmt.Sprintf("Unrecognized metric type: %T ", tsmet))
			logging.Errorf(c, "unknown tsmon metric type: %T", t)
			return
		}
	}

	// Do reflection here to map fields to metric vars.
	logging.Errorf(c, "tsmon request: %+v", req)
}
