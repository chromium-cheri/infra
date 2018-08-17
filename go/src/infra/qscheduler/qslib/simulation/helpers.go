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
	"time"

	"github.com/golang/protobuf/ptypes"
	"github.com/golang/protobuf/ptypes/duration"
	"github.com/golang/protobuf/ptypes/timestamp"

	"infra/qscheduler/qslib/types"
	"infra/qscheduler/qslib/types/account"
	"infra/qscheduler/qslib/types/vector"
)

// tsTs is a helper to convert time.Time to *timestamp.Timestamp.
func tsTs(t time.Time) *timestamp.Timestamp {
	ts, err := ptypes.TimestampProto(t)
	if err != nil {
		panic(err)
	}
	return ts
}

// tT is a helper to convert *timestamp.Timestamp to time.Time.
func tT(t *timestamp.Timestamp) time.Time {
	ti, err := ptypes.Timestamp(t)
	if err != nil {
		panic(err)
	}
	return ti
}

// tD is a helper to convert duration.Duration to time.Duration.
func tD(d *duration.Duration) time.Duration {
	du, err := ptypes.Duration(d)
	if err != nil {
		panic(err)
	}
	return du
}

// dD is a helper to convert time.Duration to *duration.Duration.
func dD(d time.Duration) *duration.Duration {
	return ptypes.DurationProto(d)
}

// addTime is a helper that that adds a duration.Duration to a timestamp.Timestamp.
func addTime(ts *timestamp.Timestamp, d *duration.Duration) *timestamp.Timestamp {
	return tsTs(tT(ts).Add(tD(d)))
}

// DefaultConfig is a gelper that returns a default simulation config.
func DefaultConfig() *Config {
	return &Config{
		NumWorkers:       10,
		ProvisioningTime: dD(5 * time.Minute),
		ExpirationTime:   dD(60 * time.Minute),
		QsConfig: &types.Config{
			AccountConfigs: map[string]*account.Config{
				"burst": &account.Config{
					ChargeRate:       vector.New(2.5, 2.5, 2.5),
					MaxChargeSeconds: 60 * 30,
					MaxFanout:        5,
				},
				"steady": &account.Config{
					ChargeRate:       vector.New(2.5, 2.5, 2.5),
					MaxChargeSeconds: 60 * 4,
				},
				"low": &account.Config{
					ChargeRate:       vector.New(0, 1, 10),
					MaxChargeSeconds: 60 * 3,
				},
				"focus": &account.Config{
					ChargeRate:       vector.New(1.2, 1.2, 1.2),
					MaxChargeSeconds: 60 * 5,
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
			&Workload{
				AccountId:      "steady",
				CyclesPerImage: 10,
				Duration:       dD(5 * time.Minute),
				Num:            1,
				Period:         dD(3 * time.Minute),
				Tag:            "steady",
			},
			&Workload{
				AccountId:      "low",
				CyclesPerImage: 10,
				Duration:       dD(5 * time.Minute),
				Num:            2,
				Period:         dD(2 * time.Minute),
				Tag:            "low",
			},
			&Workload{
				AccountId:      "focus",
				CyclesPerImage: 1,
				Duration:       dD(25 * time.Minute),
				Num:            1,
				Period:         dD(25 * time.Minute),
				Tag:            "focus",
			},
		},
	}
}
