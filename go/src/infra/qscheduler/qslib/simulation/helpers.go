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
		NumWorkers:       100,
		ProvisioningTime: dD(5 * time.Minute),
		QsConfig: &types.Config{
			AccountConfigs: map[string]*account.Config{
				"a1": &account.Config{
					ChargeRate: vector.New(5, 5, 5),
					MaxBalance: vector.New(15, 15, 15),
					MaxFanout:  5,
				},
			},
		},
		Workloads: []*Workload{
			&Workload{
				AccountId:      "a1",
				CyclesPerImage: 1,
				Duration:       dD(5 * time.Minute),
				Num:            20000,
				Period:         dD(30 * time.Minute),
				Tag:            "a1_burst",
			},
		},
	}
}
