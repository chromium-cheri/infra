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
	"fmt"
	"testing"
	"time"
)
import "github.com/golang/protobuf/ptypes"

func TestGenerator(t *testing.T) {
	t.Parallel()

	images := imageStream()
	// Simulate 10 minutes.
	t0, times := timeStream(10 * time.Minute)

	w := Workload{
		AccountId:      "a1",
		CyclesPerImage: 2,
		Period:         ptypes.DurationProto(3 * time.Duration(time.Minute)),
		Num:            2,
	}

	events := make(chan *EnqueueRequest)
	StartGenerator(&w, t0, times, images, events)

	expects := []string{
		"image_0",
		"image_0",
		"image_0",
		"image_0",
		"image_1",
		"image_1",
	}
	for e := range events {
		expect := expects[0]
		expects = expects[1:]
		if len(e.Request.Labels) != 1 || e.Request.Labels[0] != expect {
			t.Errorf("LabelSet = %+v, expected [%+v]", e.Request.Labels, expect)
		}
	}
	if len(expects) > 0 {
		t.Errorf("Fewer than expected events.")
	}

}

func timeStream(d time.Duration) (time.Time, <-chan time.Time) {
	t0 := time.Unix(0, 0)
	tEnd := t0.Add(10 * time.Minute)
	times := make(chan time.Time)
	go func() {
		t := t0
		for t.Before(tEnd) {
			times <- t
			t = t.Add(time.Second)
		}
		close(times)
	}()
	return t0, times
}

func imageStream() <-chan string {
	images := make(chan string)
	go func() {
		i := 0
		for {
			images <- fmt.Sprintf("image_%d", i)
			i++
		}
	}()
	return images
}
