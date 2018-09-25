package handlers

import (
	"infra/appengine/rotang"
	"net/http"
	"time"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"
)

// JobHandleStaging is just an experiment for now.
func (h *State) JobHandleStaging(ctx *router.Context) {
	if err := ctx.Context.Err(); err != nil {
		http.Error(ctx.Writer, err.Error(), http.StatusInternalServerError)
		return
	}

	cfg, err := h.configStore(ctx.Context).RotaConfig(ctx.Context, "Ola third rotation")
	if err != nil {
		http.Error(ctx.Writer, err.Error(), http.StatusBadRequest)
		return
	}

	g, err := h.generators.Fetch("Fair")
	if err != nil {
		http.Error(ctx.Writer, err.Error(), http.StatusBadRequest)
		return
	}

	var members []rotang.Member
	for _, m := range cfg[0].Members {
		member, err := h.memberStore(ctx.Context).Member(ctx.Context, m.Email)
		if err != nil {
			http.Error(ctx.Writer, err.Error(), http.StatusBadRequest)
			return
		}
		members = append(members, *member)
	}

	shifts, err := g.Generate(cfg[0], time.Now(), nil, members, 10)
	if err != nil {
		http.Error(ctx.Writer, err.Error(), http.StatusBadRequest)
		return
	}
	for _, s := range shifts {
		logging.Infof(ctx.Context, "Shift start: %v Shift end: %v, Duration: %v", s.StartTime, s.EndTime, s.EndTime.Sub(s.StartTime))
	}
	logging.Infof(ctx.Context, "Got shifts!")
	_, err = h.calendar.CreateEvent(ctx, cfg[0], shifts)
	if err != nil {
		http.Error(ctx.Writer, err.Error(), http.StatusBadRequest)
		return
	}

	/*
		if err := h.shiftStore(ctx.Context).DeleteAllShifts(ctx.Context, "Ola third rotation"); err != nil {
			http.Error(ctx.Writer, err.Error(), http.StatusBadRequest)
			return
		}
	*/

	if err := h.shiftStore(ctx.Context).AddShifts(ctx.Context, "Ola third rotation", shifts); err != nil {
		http.Error(ctx.Writer, err.Error(), http.StatusBadRequest)
		return
	}

	logging.Infof(ctx.Context, "Have a look at the calendar now!")
}
