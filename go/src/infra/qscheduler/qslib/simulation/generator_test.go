// Copyright 2018 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package simulation

import (
	"reflect"
	"testing"
	"time"

	"infra/qscheduler/qslib/types/task"
)

// Test the workload generator produces the expected output.
func TestGenerator(t *testing.T) {
	reqs := make([]task.Request, 0)
	durs := make([]time.Duration, 0)

	ti := time.Unix(0, 0)
	w := &Workload{
		AccountId:      "a1",
		CyclesPerImage: 2,
		Duration:       dD(time.Minute),
		Num:            2,
		Period:         dD(2 * time.Minute),
		Tag:            "w1",
	}
	g := NewGenerator(ti, w)

	nSeconds := 7 * 60

	for i := 0; i < nSeconds; i++ {
		ti = ti.Add(time.Second)
		r, d := g.advanceTo(ti, w)
		reqs = append(reqs, r...)
		durs = append(durs, d...)
	}

	expects := []struct {
		req task.Request
		dur time.Duration
	}{
		// Cycle 1
		{
			task.Request{
				AccountId:   "a1",
				EnqueueTime: tsTs(time.Unix(120, 0)),
				Id:          "req_w1_0",
				Labels:      []string{"image_w1_0"},
			},
			time.Minute,
		},
		{
			task.Request{
				AccountId:   "a1",
				EnqueueTime: tsTs(time.Unix(120, 0)),
				Id:          "req_w1_1",
				Labels:      []string{"image_w1_0"},
			},
			time.Minute,
		},
		// Cycle 2
		{
			task.Request{
				AccountId:   "a1",
				EnqueueTime: tsTs(time.Unix(240, 0)),
				Id:          "req_w1_2",
				Labels:      []string{"image_w1_0"},
			},
			time.Minute,
		},
		{
			task.Request{
				AccountId:   "a1",
				EnqueueTime: tsTs(time.Unix(240, 0)),
				Id:          "req_w1_3",
				Labels:      []string{"image_w1_0"},
			},
			time.Minute,
		},
		// Cycle 3 (new image)
		{
			task.Request{
				AccountId:   "a1",
				EnqueueTime: tsTs(time.Unix(360, 0)),
				Id:          "req_w1_4",
				Labels:      []string{"image_w1_1"},
			},
			time.Minute,
		},
		{
			task.Request{
				AccountId:   "a1",
				EnqueueTime: tsTs(time.Unix(360, 0)),
				Id:          "req_w1_5",
				Labels:      []string{"image_w1_1"},
			},
			time.Minute,
		},
	}

	if len(reqs) != len(durs) {
		t.Errorf("Got unequal request and durations, want same length.")
	}

	if len(expects) != len(reqs) {
		t.Errorf("Got %d reqs, want %d", len(reqs), len(expects))
	}

	for i, e := range expects {
		if e.dur != durs[i] {
			t.Errorf("Got %dth duration %v, want %v", i, durs[i], e.dur)
		}
		if !reflect.DeepEqual(e.req, reqs[i]) {
			t.Errorf("Got %dth req %v, want %v", i, reqs[i], e.req)
		}
	}
}
