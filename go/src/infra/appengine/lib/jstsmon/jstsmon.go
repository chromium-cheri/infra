// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package jstsmon

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.chromium.org/gae/service/info"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/tsmon"
	"go.chromium.org/luci/common/tsmon/target"
	"go.chromium.org/luci/common/tsmon/types"
	"go.chromium.org/luci/server/auth/xsrf"
	"go.chromium.org/luci/server/router"
)

// TSMonJSProxy proxies requests from javascript clients to ts_mon.
type TSMonJSProxy struct {
	jobName   string
	whitelist map[string]interface{}
	endpoint  *url.URL
}

// NewTSMonJSProxy creates a new ts_mon proxy handler for javascript clients.
func NewTSMonJSProxy(jobName string, whitelist ...string) *TSMonJSProxy {
	ret := &TSMonJSProxy{
		jobName:   jobName,
		whitelist: map[string]interface{}{},
	}

	for _, m := range whitelist {
		ret.whitelist[m] = nil
	}

	ep, err := url.Parse("https://prodxmon-pa.googleapis.com/v1:insert")
	if err != nil {
		panic(err)
	}

	ret.endpoint = ep
	return ret
}

type rawMetricValue struct {
	MetricInfo     types.MetricInfo
	MetricMetadata types.MetricMetadata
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

// RawHandler constructs types.Cell values for POSTed data in JSON and just sends
// it to tsmon without doing any kind of checks besides XSRF
func (p *TSMonJSProxy) RawHandler(ctx *router.Context) {
	c, w, r := ctx.Context, ctx.Writer, ctx.Request
	mon := tsmon.Monitor(c)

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

	cells := []types.Cell{}
	for _, met := range req.Metrics {
		mi := met.MetricInfo
		mm := met.MetricMetadata
		if _, ok := p.whitelist[mi.Name]; !ok {
			w.WriteHeader(http.StatusBadRequest)
			logging.Errorf(c, "%q is not a whitelisted metric.", mi.Name)
			return
		}

		tsTarget := &target.Task{
			DataCenter:  "appengine",
			ServiceName: info.AppID(c),
			JobName:     p.jobName,
			HostName:    strings.SplitN(info.VersionID(c), ".", 2)[0],
		}
		for _, rc := range met.Cells {
			t := time.Unix(rc.TimestampMs/1000, 0)
			cd := types.CellData{
				FieldVals: rc.Fields,
				Target:    tsTarget,
				ResetTime: t,
				Value:     rc.Value,
			}

			cell := types.Cell{
				MetricInfo:     mi,
				MetricMetadata: mm,
				CellData:       cd,
			}
			cells = append(cells, cell)
		}
	}

	if err := mon.Send(c, cells); err != nil {
		logging.Errorf(c, "sending metric cells: %v", err)
	}

	w.Write([]byte("ok"))
}
