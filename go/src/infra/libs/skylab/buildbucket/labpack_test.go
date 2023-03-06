// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package buildbucket

import (
	"context"
	"sort"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	. "github.com/smartystreets/goconvey/convey"
	. "go.chromium.org/luci/common/testing/assertions"
	"google.golang.org/protobuf/types/known/structpb"
)

// TestAsMap tests structpb-compatibility.
//
// Make sure that we only have keys of a type that structpb understands.
//
// We will be more conservative than structpb and reject everything that isn't a bool or a string.
//
// Keep the function deterministic by sorting the keys before we check for
// values that have an unsupported type.
func TestAsMap(t *testing.T) {
	t.Parallel()
	zero := Params{}
	zeroMap := zero.AsMap()

	// Keep the function deterministic by sorting the keys before we check for
	// values that have an unsupported type.
	keys := make([]string, 0, len(zeroMap))
	for k := range zeroMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := zeroMap[k]
		switch v := v.(type) {
		case bool, string:
			// do nothing
		default:
			t.Errorf("key %q has value %v with unsupported type %T", k, v, v)
		}
	}
}

// FakeClient responds with neutral values and stores any info needed for test.
type FakeClient struct {
	startID                   int64
	LastScheduleLabpackParams *ScheduleLabpackTaskParams
}

// ScheduleLabpackTask returns plain response values and stores the params used.
func (c *FakeClient) ScheduleLabpackTask(ctx context.Context, params *ScheduleLabpackTaskParams) (string, int64, error) {
	id := c.startID
	c.startID++
	c.LastScheduleLabpackParams = params
	return "", id, nil
}

func (c *FakeClient) BuildURL(buildID int64) string {
	panic("BuildURL should not be called!")
}

// TestScheduleTask tests whether schedule task accepts or rejects its arguments, basically.
func TestScheduleTask(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	Convey("test schedule task", t, func() {
		Convey("nil params", func() {
			_, _, err := ScheduleTask(ctx, &FakeClient{}, CIPDProd, nil)
			So(err, ShouldNotBeNil)
			So(err, ShouldErrLike, "schedule task")
		})
		Convey("audit-rpm", func() {
			_, bbid, err := ScheduleTask(ctx, &FakeClient{}, CIPDProd, &Params{
				BuilderName: "audit-rpm",
			})
			So(err, ShouldBeNil)
			So(bbid, ShouldEqual, 0)
		})
	})
}

// generateProps is a utility method to make generating Structs for testing
// in an easy manner.
func (p *Params) generateProps() *structpb.Struct {
	r, _ := structpb.NewStruct(p.AsMap())
	return r
}

// TestScheduleLabpackTaskParams ensures that the ScheduleLabpackTask call is
// correctly made with expected params
func TestScheduleLabpackTaskParams(t *testing.T) {
	tests := []struct {
		name        string
		inputParams *Params
		wantCall    *ScheduleLabpackTaskParams
	}{
		{
			name:        "no params",
			inputParams: &Params{},
			wantCall: &ScheduleLabpackTaskParams{
				BuilderName:    "labpack_builder",
				BuilderBucket:  "labpack_runner",
				BuilderProject: "chromeos",
				UnitPrefix:     "crossk-",
			},
		},
		{
			name: "bb params",
			inputParams: &Params{
				BuilderName:    "eli-builder",
				BuilderBucket:  "eli-bucket",
				BuilderProject: "eli-project",
			},
			wantCall: &ScheduleLabpackTaskParams{
				BuilderName:    "eli-builder",
				BuilderBucket:  "eli-bucket",
				BuilderProject: "eli-project",
				UnitPrefix:     "crossk-",
			},
		},
		{
			name: "prefix",
			inputParams: &Params{
				UnitPrefix: "eli-",
			},
			wantCall: &ScheduleLabpackTaskParams{
				BuilderName:    "labpack_builder",
				BuilderBucket:  "labpack_runner",
				BuilderProject: "chromeos",
				UnitPrefix:     "eli-",
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := &FakeClient{}
			tt.wantCall.Props = tt.inputParams.generateProps()

			_, _, err := ScheduleTask(context.Background(), c, CIPDProd, tt.inputParams)
			if err != nil {
				t.Errorf("unexpected error in scheduling: %s", err)
			}
			if diff := cmp.Diff(*c.LastScheduleLabpackParams, *tt.wantCall, cmpopts.IgnoreUnexported(structpb.Struct{}, structpb.Value{})); diff != "" {
				t.Errorf("unexpected diff in calls, got = %v, want = %v", c.LastScheduleLabpackParams, tt.wantCall)
			}
		})
	}
}
