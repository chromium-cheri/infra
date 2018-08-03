package simulation

import (
	"fmt"
	"time"
)
import (
	"github.com/golang/protobuf/ptypes"
	"github.com/golang/protobuf/ptypes/timestamp"
)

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

func timeStream(d time.Duration) (time.Time, <-chan time.Time) {
	t0 := time.Unix(0, 0)
	tEnd := t0.Add(d)
	times := make(chan time.Time)
	go func() {
		t := t0
		for t.Before(tEnd) {
			times <- t
			t = t.Add(1 * time.Second)
		}
		close(times)
	}()
	return t0, times
}

func stringStream(prefix string) <-chan string {
	images := make(chan string)
	go func() {
		i := 0
		for {
			images <- fmt.Sprintf("%s%d", prefix, i)
			i++
		}
	}()
	return images
}
