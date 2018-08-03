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
	"context"
	"sync"
	"testing"
	"time"
)
import (
	"infra/qscheduler/qslib/simulation/clock"
)

func TestGenerator(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	clk := clock.NewMockClock(time.Unix(100, 100))

	t.Parallel()

	images := stringStream(ctx, "image_")
	reqIds := stringStream(ctx, "req_")
	// Simulate 10 minutes.

	w := &Workload{
		AccountId:      "a1",
		CyclesPerImage: 2,
		Period:         dp(3 * time.Minute),
		Num:            2,
		Duration:       dp(2 * time.Minute),
	}

	events := make(chan Event)
	wg := sync.WaitGroup{}

	StartGenerator(ctx, w, clk, images, reqIds, events, &wg)

	go func() {
		wg.Wait()
		close(events)
	}()

	expects := []string{
		"image_0",
		"image_0",
		"image_0",
		"image_0",
		"image_1",
		"image_1",
	}

	nSeconds := 10 * 60

	go func() {
		defer cancel()
		for i := 0; i < nSeconds; i++ {
			clk.Add(time.Second)
		}
	}()

	for e := range events {
		expect := expects[0]
		expects = expects[1:]
		actual := e.(*EnqueueRequest)
		if len(actual.Request.Labels) != 1 || actual.Request.Labels[0] != expect {
			t.Errorf("LabelSet = %+v, expected [%+v]", actual.Request.Labels, expect)
		}
	}
	if len(expects) > 0 {
		t.Errorf("Fewer than expected events, %d remain", len(expects))
	}

}
