// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cv

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"

	"go.chromium.org/luci/common/clock"
	cvv0 "go.chromium.org/luci/cv/api/v0"
)

// FakeClient provides a fake implementation of cvv0.RunsClient for testing.
type FakeClient struct {
}

func UseFakeClient(ctx context.Context) context.Context {
	return context.WithValue(ctx, &fakeCVClientKey, &FakeClient{})
}

// GetRun mocks cvv0.RunsClient.GetRun RPC.
func (fc *FakeClient) GetRun(ctx context.Context, req *cvv0.GetRunRequest, opts ...grpc.CallOption) (*cvv0.Run, error) {
	switch {
	case strings.HasSuffix(req.Id, "dry_run"):
		return &cvv0.Run{
			Id:         req.Id,
			Mode:       "DRY_RUN",
			CreateTime: timestamppb.New(clock.Now(ctx)),
		}, nil
	case strings.HasSuffix(req.Id, "full_run"):
		return &cvv0.Run{
			Id:         req.Id,
			Mode:       "FULL_RUN",
			CreateTime: timestamppb.New(clock.Now(ctx)),
			Tryjobs: []*cvv0.Tryjob{
				{
					Result: &cvv0.Tryjob_Result{
						Backend: &cvv0.Tryjob_Result_Buildbucket_{
							Buildbucket: &cvv0.Tryjob_Result_Buildbucket{
								Id: 1,
							},
						},
					},
				},
				{
					Result: &cvv0.Tryjob_Result{
						Backend: &cvv0.Tryjob_Result_Buildbucket_{
							Buildbucket: &cvv0.Tryjob_Result_Buildbucket{
								Id: 2,
							},
						},
					},
				},
			},
		}, nil
	case strings.HasSuffix(req.Id, "with_invalid_result"):
		return &cvv0.Run{
			Id:         req.Id,
			Mode:       "FULL_RUN",
			CreateTime: timestamppb.New(clock.Now(ctx)),
			Tryjobs: []*cvv0.Tryjob{
				{
					Result: &cvv0.Tryjob_Result{
						Backend: &cvv0.Tryjob_Result_Buildbucket_{
							Buildbucket: &cvv0.Tryjob_Result_Buildbucket{
								Id: 1,
							},
						},
					},
				},
				{
					Result: &cvv0.Tryjob_Result{},
				},
			},
		}, nil
	default:
		return &cvv0.Run{}, nil
	}
}
