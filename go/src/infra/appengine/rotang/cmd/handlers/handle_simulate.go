package handlers;

import (
	"bytes"
	"encoding/json"
	"infra/appengine/rotang"
	"io"
	"net/http"

	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"
	"golang.org/x/net/context"
	"google.golang.org/appengine"
)

type SimulateRequest struct {
	Generator string
	Rotation string
	Start time.Time
}

type SimulateResponse struct {
  Shifts []rotang.ShiftEntry
}

// Returns JSON containing the results of simulating the specified generator for
// the specified rotation starting at the specified datetime.
// Does not modify the datastore.
func (h *State) HandleSimulate(ctx *router.Context) {
	if err := ctx.Context.Err(); err != nil {
		http.Error(ctx.Writer, err.Error(), http.StatusInternalServerError)
		return
	}

  // Parse the SimulateRequest from the post body.
	var req SimulateRequest
	if err := json.NewDecoder(ctx.Request.Body).Decode(&req); err != nil {
		return "", err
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

	fmt.Fprintln(ctx.Writer, json)
}

func simulate(h *State, req SimulateRequest) (SimulateResponse, error) {
	var res SimulateResponse
	
	// TODO Get the RotaConfig for req.Rotation

	// TODO Get a generator for req.Generator

	// TODO Generate starting at req.Start
	
	return res, nil
}
