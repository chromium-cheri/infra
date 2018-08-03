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
	"fmt"
	"time"

	"github.com/golang/protobuf/ptypes"
	"github.com/golang/protobuf/ptypes/duration"
	"github.com/golang/protobuf/ptypes/timestamp"

	"infra/qscheduler/qslib/types"
	"infra/qscheduler/qslib/types/account"
	"infra/qscheduler/qslib/types/vector"
)

func tsTs(t time.Time) *timestamp.Timestamp {
	ts, err := ptypes.TimestampProto(t)
	if err != nil {
		panic(err)
	}
	return ts
}

func tT(t *timestamp.Timestamp) time.Time {
	ti, err := ptypes.Timestamp(t)
	if err != nil {
		panic(err)
	}
	return ti
}

func tD(d *duration.Duration) time.Duration {
	du, err := ptypes.Duration(d)
	if err != nil {
		panic(err)
	}
	return du
}

func dD(d time.Duration) *duration.Duration {
	return ptypes.DurationProto(d)
}

func addTime(ts *timestamp.Timestamp, d *duration.Duration) *timestamp.Timestamp {
	return tsTs(tT(ts).Add(tD(d)))
}

func timeStream(ctx context.Context, d time.Duration) (time.Time, <-chan time.Time) {
	t0 := time.Unix(0, 0)
	tEnd := t0.Add(d)
	times := make(chan time.Time)
	go func() {
		defer close(times)
		t := t0
		for t.Before(tEnd) {
			select {
			case times <- t:
				t = t.Add(1 * time.Second)
			case <-ctx.Done():
				return
			}
		}
	}()
	return t0, times
}

func stringStream(ctx context.Context, prefix string) <-chan string {
	images := make(chan string)
	go func() {
		defer close(images)
		i := 0
		for {
			select {
			case images <- fmt.Sprintf("%s%d", prefix, i):
				i++
			case <-ctx.Done():
				return
			}
		}
	}()
	return images
}

func DefaultConfig() *Config {
	return &Config{
		NumWorkers:       10,
		ProvisioningTime: dD(5 * time.Minute),
		QsConfig: &types.Config{
			AccountConfigs: map[string]*account.Config{
				"burst": &account.Config{
					ChargeRate:       vector.New(2.5, 2.5, 2.5),
					MaxChargeSeconds: 60 * 30,
					MaxFanout:        5,
				},
			},
		},
		Workloads: []*Workload{
			&Workload{
				AccountId:      "burst",
				CyclesPerImage: 1,
				Duration:       dD(5 * time.Minute),
				Num:            10,
				Period:         dD(30 * time.Minute),
				Tag:            "burst",
			},
		},
	}
}
