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
	"github.com/golang/protobuf/ptypes/duration"
	"github.com/golang/protobuf/ptypes/timestamp"
	"time"

	"infra/qscheduler/qslib/tutils"
	"infra/qscheduler/qslib/types/task"
)

// GeneratedTask describes a task that has been emitted by a generator.
type GeneratedTask struct {
	Request  *task.Request
	Duration time.Duration
	Id       string
}

// advanceTo runs a generator forward to time t, and returns a slice
// of GeneratedTasks.
func (g *Generator) advanceTo(t time.Time, w *Workload) []GeneratedTask {
	gens := make([]GeneratedTask, 0)

	for !t.Before(tutils.Timestamp(g.NextCycle)) {
		// Generate new image if necessary.
		if g.ImageIn <= 0 {
			g.ImageCount++
			g.ImageIn = w.CyclesPerImage
		} else {
			g.ImageIn--
		}

		image := fmt.Sprintf("image_%s_%d", w.Tag, g.ImageCount)

		// Generate and emit new jobs.
		for i := int32(0); i < w.Num; i++ {
			rid := fmt.Sprintf("req_%s_%d", w.Tag, g.ReqCount)
			gens = append(gens,
				GeneratedTask{
					Request: &task.Request{
						AccountId:   w.AccountId,
						EnqueueTime: tutils.TimestampProto(t),
						Labels:      []string{image},
					},
					Id:       rid,
					Duration: tutils.Duration(w.Duration),
				},
			)
			g.ReqCount++
		}

		g.NextCycle = addTime(g.NextCycle, w.Period)
	}
	return gens
}

// NewGenerator creates a new Generator instance for supplied workload.
func NewGenerator(t0 time.Time, w *Workload) *Generator {
	return &Generator{
		NextCycle: tutils.TimestampProto(t0.Add(tutils.Duration(w.Period))),
		ImageIn:   w.CyclesPerImage,
	}
}

// addTime adds duration d to time t, in protos.
func addTime(t *timestamp.Timestamp, d *duration.Duration) *timestamp.Timestamp {
	return tutils.TimestampProto(tutils.Timestamp(t).Add(tutils.Duration(d)))
}
