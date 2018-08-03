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

import "time"
import (
	"github.com/golang/protobuf/ptypes"
	"github.com/golang/protobuf/ptypes/timestamp"
)
import "infra/qscheduler/qslib/types/task"

type Event interface{}

type EnqueueRequest struct {
	Request *task.Request
}

func StartGenerator(w *Workload, startTime time.Time, times <-chan time.Time, images <-chan string, out chan<- *EnqueueRequest) *Generator {
	period, err := ptypes.Duration(w.Period)
	if err != nil {
		panic(err)
	}

	nextCycle := startTime.Add(period)
	g := Generator{
		NextCycle: ts(nextCycle),
	}

	go func() {
		var image string
		for t := range times {
			for t.After(nextCycle) {
				nextCycle = nextCycle.Add(period)
				g.NextImage--
				if g.NextImage <= 0 {
					image = <-images
					g.NextImage = w.CyclesPerImage
				}

				var i int32
				for i = 0; i < w.Num; i++ {
					out <- &EnqueueRequest{
						Request: &task.Request{
							AccountId:   w.AccountId,
							EnqueueTime: ts(t),
							Labels:      []string{image},
						},
					}
				}
			}
		}
		close(out)
	}()

	return &g
}

func ts(t time.Time) *timestamp.Timestamp {
	ts, err := ptypes.TimestampProto(t)
	if err != nil {
		panic(err)
	}
	return ts
}

func ti(t timestamp.Timestamp) *time.Time {
	ti, err := ptypes.Timestamp(&t)
	if err != nil {
		panic(err)
	}
	return &ti
}
