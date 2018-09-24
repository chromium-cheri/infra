package calendar

import (
	"bytes"
	"html/template"
	"infra/appengine/rotang"
	"strings"
	"time"

	"go.chromium.org/luci/server/router"
	"golang.org/x/oauth2"

	"google.golang.org/appengine"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	gcal "google.golang.org/api/calendar/v3"
)

// Calendar implements the rotang.Calenderer interface.
type Calendar struct {
	oauthConfig *oauth2.Config
	token       *oauth2.Token
}

var _ rotang.Calenderer = &Calendar{}

// New creates a new Calendar.
func New(oc *oauth2.Config, token *oauth2.Token) *Calendar {
	return &Calendar{
		oauthConfig: oc,
		token:       token,
	}
}

// CreateEvent creates new calendar events from the provided ShiftEntries.
func (c *Calendar) CreateEvent(ctx *router.Context, cfg *rotang.Configuration, shifts []rotang.ShiftEntry) ([]rotang.ShiftEntry, error) {
	if err := ctx.Context.Err(); err != nil {
		return nil, err
	}
	cal, err := gcal.New(c.oauthConfig.Client(appengine.NewContext(ctx.Request), c.token))
	if err != nil {
		return nil, err
	}

	events, err := shiftsToEvents(cfg, shifts)
	if err != nil {
		return nil, err
	}

	var resEvt []*gcal.Event
	for _, evt := range events {
		e, err := cal.Events.Insert(cfg.Config.Calendar, evt).Do()
		if err != nil {
			return nil, err
		}
		resEvt = append(resEvt, e)
	}

	return eventsToShifts(&gcal.Events{
		Items: resEvt,
	}, cfg.Config.Name, &cfg.Config.Shifts)
}

// Event returns the information about the provided shift from the associated calendar event.
func (c *Calendar) Event(ctx *router.Context, cfg *rotang.Configuration, shift *rotang.ShiftEntry) (*rotang.ShiftEntry, error) {
	if err := ctx.Context.Err(); err != nil {
		return nil, err
	}
	cal, err := gcal.New(c.oauthConfig.Client(appengine.NewContext(ctx.Request), c.token))
	if err != nil {
		return nil, err
	}

	event, err := cal.Events.Get(cfg.Config.Calendar, shift.EvtID).Do()
	if err != nil {
		return nil, err
	}

	events, err := eventsToShifts(&gcal.Events{
		Items: []*gcal.Event{event},
	}, cfg.Config.Name, &cfg.Config.Shifts)

	if len(events) != 1 {
		return nil, status.Errorf(codes.NotFound, "wrong mumber of shifts returned")
	}
	evt := events[0]
	return &evt, nil
}

// Events returns events from the specified time range.
func (c *Calendar) Events(ctx *router.Context, cfg *rotang.Configuration, from, to time.Time) ([]rotang.ShiftEntry, error) {
	if err := ctx.Context.Err(); err != nil {
		return nil, err
	}
	cal, err := gcal.New(c.oauthConfig.Client(appengine.NewContext(ctx.Request), c.token))
	if err != nil {
		return nil, err
	}

	events, err := cal.Events.List(cfg.Config.Calendar).
		ShowDeleted(false).SingleEvents(true).
		TimeMin(from.Format(time.RFC3339)).TimeMax(to.Format(time.RFC3339)).
		Q(cfg.Config.Name).
		OrderBy("startTime").Do()
	if err != nil {
		return nil, err
	}
	return eventsToShifts(events, cfg.Config.Name, &cfg.Config.Shifts)
}

// nameShiftSeparator is used to separate the ShiftName from the rota name in Calendar Events.
const nameShiftSeparator = " - "

func eventsToShifts(events *gcal.Events, name string, shifts *rotang.ShiftConfig) ([]rotang.ShiftEntry, error) {
	if events == nil || shifts == nil || name == "" {
		return nil, status.Errorf(codes.InvalidArgument, "all arguments must be set")
	}
	var res []rotang.ShiftEntry
	if len(shifts.Shifts) == 0 {
		return nil, status.Errorf(codes.InvalidArgument, "no shifts")
	}
	for _, e := range events.Items {
		shift := shifts.Shifts[0].Name
		nm := strings.Split(e.Summary, nameShiftSeparator)
		if len(nm) > 1 {
			shift = nm[len(nm)-1]
		}
		start, err := calToTime(e.Start)
		if err != nil {
			return nil, err
		}
		end, err := calToTime(e.End)
		if err != nil {
			return nil, err
		}
		var members []rotang.ShiftMember
		for _, a := range e.Attendees {
			if a.ResponseStatus == "declined" {
				continue
			}
			members = append(members, rotang.ShiftMember{
				Email:     a.Email,
				ShiftName: shift,
			})
		}
		res = append(res, rotang.ShiftEntry{
			Name:      shift,
			StartTime: start,
			EndTime:   end,
			OnCall:    members,
			Comment:   "Generated from calendar event",
			EvtID:     e.Id,
		})
	}
	return res, nil
}

func shiftsToEvents(cfg *rotang.Configuration, shifts []rotang.ShiftEntry) ([]*gcal.Event, error) {
	if cfg == nil {
		return nil, status.Errorf(codes.InvalidArgument, "all arguments must be set")
	}
	var res []*gcal.Event
	for _, s := range shifts {
		var att []*gcal.EventAttendee
		sum := cfg.Config.Name + nameShiftSeparator + s.Name
		desc, err := fillCalendarDescription(cfg, s, sum)
		if err != nil {
			return nil, err
		}
		for _, m := range s.OnCall {
			att = append(att, &gcal.EventAttendee{
				Email: m.Email,
			})
		}
		res = append(res, &gcal.Event{
			Summary:     sum,
			Attendees:   att,
			Description: desc,
		})
	}
	return res, nil
}

func fillCalendarDescription(cfg *rotang.Configuration, shift rotang.ShiftEntry, summary string) (string, error) {
	info := rotang.Info{
		RotaName:    summary,
		ShiftConfig: cfg.Config.Shifts,
		ShiftEntry:  shift,
	}
	descriptionTemplate, err := template.New("Description").Parse(cfg.Config.Description)
	if err != nil {
		return "", err
	}
	var descriptionBuf bytes.Buffer
	if err := descriptionTemplate.Execute(&descriptionBuf, &info); err != nil {
		return "", err
	}
	return descriptionBuf.String(), nil
}

const dayFormat = "2006-01-02"

func calToTime(calTime *gcal.EventDateTime) (time.Time, error) {
	tz := time.UTC
	if calTime.TimeZone != "" {
		var err error
		tz, err = time.LoadLocation(calTime.TimeZone)
		if err != nil {
			return time.Time{}, err
		}
	}
	if calTime.Date != "" {
		return time.ParseInLocation(dayFormat, calTime.Date, tz)
	}
	return time.Parse(time.RFC3339, calTime.DateTime)
}

// UpdateEvent updates the calendar event with information from the provided updated shift.
func (c *Calendar) UpdateEvent(ctx *router.Context, cfg *rotang.Configuration, updated *rotang.ShiftEntry) error {
	if err := ctx.Context.Err(); err != nil {
		return err
	}

	cal, err := gcal.New(c.oauthConfig.Client(appengine.NewContext(ctx.Request), c.token))
	if err != nil {
		return err
	}

	events, err := shiftsToEvents(cfg, []rotang.ShiftEntry{*updated})
	if err != nil {
		return err
	}

	if len(events) != 1 {
		return status.Errorf(codes.NotFound, "wrong mumber of shifts returned")
	}

	_, err = cal.Events.Update(cfg.Config.Calendar, updated.EvtID, events[0]).Do()
	return err

}

// DeleteEvent deletes the calendar event matching the provided shift.
func (c *Calendar) DeleteEvent(ctx *router.Context, cfg *rotang.Configuration, shift *rotang.ShiftEntry) error {
	if err := ctx.Context.Err(); err != nil {
		return err
	}

	cal, err := gcal.New(c.oauthConfig.Client(appengine.NewContext(ctx.Request), c.token))
	if err != nil {
		return err
	}

	return cal.Events.Delete(cfg.Config.Calendar, shift.EvtID).Do()
}
