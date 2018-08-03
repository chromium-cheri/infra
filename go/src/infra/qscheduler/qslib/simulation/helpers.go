package simulation

import (
	"context"
	"fmt"
	"time"
)
import (
	"github.com/golang/protobuf/ptypes"
	"github.com/golang/protobuf/ptypes/duration"
	"github.com/golang/protobuf/ptypes/timestamp"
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
