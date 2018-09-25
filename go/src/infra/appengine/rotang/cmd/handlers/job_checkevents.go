package handlers

import (
	"infra/appengine/rotang"
	"net/http"
	"time"

	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"
)

// JobHandleEvents reads oncall information from the shared calendar events.
func (h *State) JobHandleEvents(ctx *router.Context) {
	if err := ctx.Context.Err(); err != nil {
		http.Error(ctx.Writer, err.Error(), http.StatusInternalServerError)
		return
	}

	now := clock.Now(ctx.Context)
	configs, err := h.configStore(ctx.Context).RotaConfig(ctx.Context, "")
	if err != nil {
		http.Error(ctx.Writer, err.Error(), http.StatusInternalServerError)
		return
	}

	for _, cfg := range configs {
		if err := h.checkShifts(ctx, cfg, now); err != nil {
			logging.Infof(ctx.Context, "checkShifts for rota: %q failed: %v", cfg.Config.Name, err)
		}
	}
}

func (h *State) checkShifts(ctx *router.Context, cfg *rotang.Configuration, t time.Time) error {
	shifts, err := h.shiftStore(ctx.Context).AllShifts(ctx.Context, cfg.Config.Name)
	if err != nil {
		return err
	}

	var current []rotang.ShiftEntry
	for _, s := range shifts {
		if s.EndTime.Before(t) {
			continue
		}
		current = append(current, s)
	}

	for _, s := range current {
		shift, err := h.calendar.Event(ctx, cfg, &s)
		if err != nil {
			logging.Warningf(ctx.Context, "Rota: %q Shift: %v not found", cfg.Config.Name, s)
			continue
		}
		if eq := shiftsEqual(s, *shift); eq {
			logging.Infof(ctx.Context, "Rota: %q Shift: %v not changed", cfg.Config.Name, s)
			continue
		}
		if err := h.shiftStore(ctx.Context).UpdateShift(ctx.Context, cfg.Config.Name, shift); err != nil {
			logging.Warningf(ctx.Context, "Shift: %v failed to update, err: %v")
		}
		logging.Infof(ctx.Context, "Updated, s:%v, shift: %v", s, shift)
	}
	return nil
}

func shiftsEqual(a, b rotang.ShiftEntry) bool {
	if a.Name == b.Name && a.StartTime.Equal(b.StartTime) {
		if len(a.OnCall) != len(b.OnCall) {
			return false
		}
		for i, o := range a.OnCall {
			if o.Email == b.OnCall[i].Email && o.ShiftName == b.OnCall[i].ShiftName {
				return true
			}
		}
	}
	return false
}
