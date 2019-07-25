// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"infra/appengine/rotang"
	"net/http"
	"time"

	"go.chromium.org/luci/server/router"
)

// SimulateRequest is parsed from the post body.
type SimulateRequest struct {
	Generator string
	Rotation  string
	Start     time.Time
}

// SimulateResponse is returned as JSON.
type SimulateResponse struct {
	Shifts []rotang.ShiftEntry
}

// HandleSimulate returns JSON containing the results of simulating the
// specified generator for the specified rotation starting at the specified
// datetime. This does not modify the datastore.
func (h *State) HandleSimulate(ctx *router.Context) {
	if err := ctx.Context.Err(); err != nil {
		http.Error(ctx.Writer, err.Error(), http.StatusInternalServerError)
		return
	}

	// Parse the SimulateRequest from the post body.
	var req SimulateRequest
	if err := json.NewDecoder(ctx.Request.Body).Decode(&req); err != nil {
		http.Error(ctx.Writer, err.Error(), http.StatusInternalServerError)
		return
	}

	// Run the simulation.
	res, err := simulate(h, req)
	if err != nil {
		http.Error(ctx.Writer, err.Error(), http.StatusInternalServerError)
		return
	}

	// Serialize the SimulateResponse.
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	if err := enc.Encode(res); err != nil {
		http.Error(ctx.Writer, err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Fprintln(ctx.Writer, enc)
}

func simulate(h *State, req SimulateRequest) (SimulateResponse, error) {
	var res SimulateResponse

	// TODO Get the RotaConfig for req.Rotation

	// TODO Get a generator for req.Generator

	// TODO Generate starting at req.Start

	return res, nil
}
