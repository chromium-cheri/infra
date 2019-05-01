package handlers

import (
	"context"
	"time"

	"github.com/golang/protobuf/ptypes"
	"go.chromium.org/luci/common/clock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"infra/appengine/rotang"

	opb "infra/appengine/rotang/proto/oncallinfo"
)

// Oncall returns the current oncaller for the specified shift.
func (h *State) Oncall(ctx context.Context, req *opb.OncallRequest) (*opb.OncallResponse, error) {
	if req.GetName() == "" {
		return nil, status.Errorf(codes.InvalidArgument, "Rotation name is required")
	}
	shift, err := h.shiftStore(ctx).Oncall(ctx, clock.Now(ctx), req.Name)
	if err != nil {
		return nil, err
	}

	s, err := shiftsToProto([]rotang.ShiftEntry{*shift})
	if err != nil {
		return nil, err
	}
	if len(s) != 1 {
		return nil, status.Errorf(codes.Internal, "Oncall returned: %d shifts, should be 1", len(s))
	}

	return &opb.OncallResponse{
		Shift: s[0],
	}, nil
}

// Rotations returns a list of all rotations known to RotaNG.
func (h *State) Rotations(ctx context.Context, _ *opb.RotationsRequest) (*opb.RotationsResponse, error) {
	rotations, err := h.configStore(ctx).RotaConfig(ctx, "")
	if err != nil {
		return nil, err
	}
	var res []*opb.Rotation
	for _, r := range rotations {
		var shiftCfg []*opb.ShiftConfiguration
		for _, s := range r.Config.Shifts.Shifts {
			shiftCfg = append(shiftCfg, &opb.ShiftConfiguration{
				Name:     s.Name,
				Duration: ptypes.DurationProto(s.Duration),
			})
		}
		res = append(res, &opb.Rotation{
			Name:                r.Config.Name,
			OwnersEmails:        r.Config.Owners,
			Enabled:             r.Config.Enabled,
			Calendar:            r.Config.Calendar,
			ShiftConfigurations: shiftCfg,
		})
	}
	return &opb.RotationsResponse{
		Rotations: res,
	}, nil
}

// Shifts returns a list of shift for the specified rotation and period.
func (h *State) Shifts(ctx context.Context, req *opb.ShiftsRequest) (*opb.ShiftsResponse, error) {
	if req.GetName() == "" {
		return nil, status.Errorf(codes.InvalidArgument, "rota name is required")
	}
	start, end := time.Time{}, time.Time{}
	if ps := req.GetStart(); ps != nil {
		s, err := ptypes.Timestamp(req.GetStart())
		if err != nil {
			return nil, err
		}
		start = s
	}
	if pe := req.GetEnd(); pe != nil {
		e, err := ptypes.Timestamp(req.GetEnd())
		if err != nil {
			return nil, err
		}
		end = e
	}

	shifts, err := h.shiftStore(ctx).ShiftsFromTo(ctx, req.GetName(), start, end)
	if err != nil {
		return nil, err
	}
	res, err := shiftsToProto(shifts)
	if err != nil {
		return nil, err
	}
	return &opb.ShiftsResponse{
		Shifts: res,
	}, nil
}

func shiftsToProto(shifts []rotang.ShiftEntry) ([]*opb.ShiftEntry, error) {
	var res []*opb.ShiftEntry
	for _, s := range shifts {
		protoStart, err := ptypes.TimestampProto(s.StartTime)
		if err != nil {
			return nil, err
		}
		protoEnd, err := ptypes.TimestampProto(s.EndTime)
		if err != nil {
			return nil, err
		}
		var oncall []*opb.OnCaller
		for _, o := range s.OnCall {
			oncall = append(oncall, &opb.OnCaller{
				Email: o.Email,
			})
		}
		res = append(res, &opb.ShiftEntry{
			Name:      s.Name,
			Oncallers: oncall,
			Start:     protoStart,
			End:       protoEnd,
			Comment:   s.Comment,
			EventId:   s.EvtID,
		})
	}
	return res, nil
}
