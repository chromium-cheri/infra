package handlers

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/golang/protobuf/ptypes"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"infra/appengine/rotang"

	apb "infra/appengine/rotang/proto/rotangapi"
)

// RotationMembers return information for all members of a rotation.
func (h *State) RotationMembers(ctx context.Context, req *apb.RotationMembersRequest) (*apb.RotationMembersResponse, error) {
	if req.GetName() == "" {
		return nil, status.Errorf(codes.InvalidArgument, "rotation name is required")
	}

	cfg, err := h.configStore(ctx).RotaConfig(ctx, req.Name)
	if err != nil {
		return nil, err
	}

	if len(cfg) != 1 {
		return nil, status.Errorf(codes.Internal, "RotaConfig did not return 1 configuration, got: %d", len(cfg))
	}

	shifts, err := h.shiftStore(ctx).AllShifts(ctx, req.Name)
	if err != nil && status.Code(err) != codes.NotFound {
		return nil, err
	}

	shiftMap := make(map[string][]rotang.ShiftEntry)
	for _, shift := range shifts {
		for _, o := range shift.OnCall {
			shiftMap[o.Email] = append(shiftMap[o.Email], shift)
		}
	}

	memberInfo, err := h.protoMember(ctx, cfg[0].Members)
	if err != nil && status.Code(err) != codes.NotFound {
		return nil, err
	}

	for _, m := range memberInfo {
		ss, ok := shiftMap[m.Member.Email]
		if !ok {
			continue
		}
		ssProto, err := h.shiftsToProto(ctx, ss)
		if err != nil {
			return nil, err
		}
		m.OncallShifts = ssProto
	}

	return &apb.RotationMembersResponse{
		Rotation: req.GetName(),
		Members:  memberInfo,
	}, nil
}

func (h *State) protoMember(ctx context.Context, shiftMembers []rotang.ShiftMember) ([]*apb.MemberInfo, error) {
	var res []*apb.MemberInfo
	memberStore := h.memberStore(ctx)
	for _, sm := range shiftMembers {
		member, err := memberStore.Member(ctx, sm.Email)
		if err != nil {
			return nil, err
		}

		var protoOOO []*apb.OOO
		for _, ooo := range member.OOO {
			protoStart, err := ptypes.TimestampProto(ooo.Start)
			if err != nil {
				return nil, err
			}
			protoEnd, err := ptypes.TimestampProto(ooo.Start.Add(ooo.Duration))
			if err != nil {
				return nil, err
			}
			protoOOO = append(protoOOO, &apb.OOO{
				Start:   protoStart,
				End:     protoEnd,
				Comment: ooo.Comment,
			})
		}

		res = append(res, &apb.MemberInfo{
			Member: &apb.OnCaller{
				Email: member.Email,
				Name:  member.Name,
				Tz:    member.TZ.String(),
			},
			Ooo: protoOOO,
		})
	}
	return res, nil
}

// UpdateOOO is a temporary method to update the OOO information for members , this due to a bug clearing OOO
// entries.
func (h *State) UpdateOOO(ctx context.Context, req *apb.UpdateOOORequest) (*apb.UpdateOOOResponse, error) {
	if req.GetEmail() == "" {
		return nil, status.Errorf(codes.InvalidArgument, "member e-mail is required")
	}

	member, err := h.memberStore(ctx).Member(ctx, req.GetEmail())
	if err != nil {
		return nil, err
	}
	if member.OOO != nil {
		return nil, status.Errorf(codes.AlreadyExists, "member: %q already have OOO entries: %v", member.Email, member.OOO)
	}

	if req.GetOOO() == "" {
		return nil, status.Errorf(codes.InvalidArgument, "OOO is required")
	}

	var ooo []rotang.OOO
	if err := json.NewDecoder(bytes.NewBufferString(req.GetOOO())).Decode(&ooo); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "Decode failed: %v", err)
	}

	member.OOO = ooo

	if err := h.memberStore(ctx).UpdateMember(ctx, member); err != nil {
		return nil, err
	}

	return &apb.UpdateOOOResponse{}, nil
}
