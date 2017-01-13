// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package tracker implements HTTP handlers for the tracker module.
package tracker

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"

	"github.com/golang/protobuf/jsonpb"

	"golang.org/x/net/context"

	ds "github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/server/router"

	admin "infra/tricium/api/admin/v1"
	"infra/tricium/appengine/common"
	"infra/tricium/appengine/common/pipeline"
	"infra/tricium/appengine/common/track"
)

func workflowLaunchedHandler(ctx *router.Context) {
	c, r, w := ctx.Context, ctx.Request, ctx.Writer
	defer r.Body.Close()
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		logging.WithError(err).Errorf(c, "[tracker] Workflow launched queue handler failed to read request body")
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	wr := &admin.WorkflowLaunchedRequest{}
	if err := proto.Unmarshal(body, wr); err != nil {
		logging.WithError(err).Errorf(c, "[tracker] Workflow launched queue handler failed to unmarshal request")
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	logging.Infof(c, "[tracker] Workflow launched request (run ID: %d, Worker: %s)", wr.RunId, wr.Worker)
	_, err = server.WorkflowLaunched(c, wr)
	if err == nil {
		logging.Infof(c, "[tracker] Successfully tracked workflow launched")
		w.WriteHeader(http.StatusOK)
		return
	}
	logging.WithError(err).Errorf(c, "[tracker] Failed to call Tracker.WorkflowLaunched")
	switch grpc.Code(err) {
	case codes.InvalidArgument:
		w.WriteHeader(http.StatusBadRequest)
	default:
		w.WriteHeader(http.StatusInternalServerError)
	}
}
// TODO(emso): workerLaunchedHandler
// TODO(emso): workerDoneHandler
