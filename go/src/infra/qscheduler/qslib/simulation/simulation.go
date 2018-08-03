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
