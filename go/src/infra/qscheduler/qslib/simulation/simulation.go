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
	"sync"
	"time"
)
import (
	"github.com/golang/protobuf/ptypes"
	"github.com/golang/protobuf/ptypes/duration"
)
import (
	"infra/qscheduler/qslib/mutaters"
	"infra/qscheduler/qslib/scheduler"
	"infra/qscheduler/qslib/simulation/clock"
	"infra/qscheduler/qslib/types"
	"infra/qscheduler/qslib/types/task"
	"infra/qscheduler/qslib/types/vector"
)

// Event is an interface implemented by simulation agents (such as generation
// of new task requests, or completion of running tasks).
type Event interface {
	ApplyTo(*State)
}

// EnqueueRequest is an event emitted by a workload generator, which creates
// a new enqueued task request.
// TODO: Turn this into a proto.
type EnqueueRequest struct {
	// The request to enqueue.
	Request  *task.Request
	Duration time.Duration
}

func (e *EnqueueRequest) ApplyTo(state *State) {
	state.RequestDurations[e.Request.Id] = ptypes.DurationProto(e.Duration)
	state.QsState.RequestQueue[e.Request.Id] = e.Request
	// TODO: implement me.
}

type CompleteJob struct {
	RequestID string
	WorkerID  string
}

func (e *CompleteJob) ApplyTo(state *State) {
	worker := state.QsState.Workers[e.WorkerID]
	if worker.RunningTask.Request.Id == e.RequestID {
		worker.Labels = worker.RunningTask.Request.Labels
		worker.RunningTask = nil
	}
}

func qsForConf(conf *Config) *types.State {
	state := types.NewState()
	for accountId := range conf.QsConfig.AccountConfigs {
		state.Balances[accountId] = vector.New()
	}
	for i := int32(0); i < conf.NumWorkers; i++ {
		id := fmt.Sprintf("worker_%d", i)
		state.Workers[id] = &types.Worker{
			Id:     id,
			Labels: []string{},
		}
	}
	return state
}

func RunSimulation(config Config) {
	fmt.Println("Initiating simulation.")
	// ignore the cancel function for now
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	clk := clock.NewSystemClock()
	t0 := clk.Now()

	// Initialize a qscheduler state.
	state := qsForConf(&config)

	mutex := sync.Mutex{}

	cState := State{
		RequestDurations: make(map[string]*duration.Duration),
		QsState:          state,
	}

	wg := sync.WaitGroup{}
	eventChannel := make(chan Event)
	images := stringStream(ctx, "image_")
	reqIds := stringStream(ctx, "req_")

	for _, wc := range config.Workloads {
		StartGenerator(ctx, wc, clk, images, reqIds, eventChannel, &wg)
	}

	// When all eventstream writers close, then close the channel.
	go func() {
		wg.Wait()
		close(eventChannel)
	}()

	// While events are arriving, apply them.
	go func() {
		for e := range eventChannel {
			mutex.Lock()
			fmt.Printf("Event:     %#v\n", e)
			e.ApplyTo(&cState)
			mutex.Unlock()
		}
	}()

	for {
		t, ok := <-clk.After(ctx, 100*time.Millisecond)
		if !ok {
			return
		}
		fmt.Println("Tick      ", t.Sub(t0))
		mutex.Lock()
		muts := scheduler.QuotaSchedule(cState.QsState, config.QsConfig)
		for mut := range muts {
			fmt.Printf("Mutation:  %#v\n", mut)
			switch mut.(type) {
			case *mutaters.AssignIdleWorker:
				v := mut.(*mutaters.AssignIdleWorker)
				dur, _ := ptypes.Duration(cState.RequestDurations[v.RequestId])
				StartWorkRunner(ctx, clk, v.WorkerId, v.RequestId, dur, eventChannel, &wg)
			case *mutaters.PreemptTask:
				// TODO: Handle preemption.
			}
		}

		// TODO: update accounts
		// TODO: figure out a better handshake mechanism between scheduler
		// mutations and simulation events.
		mutex.Unlock()
	}
}

func StartWorkRunner(ctx context.Context, clk clock.Clock, workerID string, requestID string, duration time.Duration, events chan<- Event, eventWriters *sync.WaitGroup) {
	eventWriters.Add(1)
	go func() {
		defer eventWriters.Done()
		_, ok := <-clk.After(ctx, duration)
		// use a for-range here instead
		if ok {
			events <- &CompleteJob{RequestID: requestID, WorkerID: workerID}
		}
	}()
}

// StartGenerator starts a workload generator in its own goroutine.
//
// The workload generator will emit workload to |out| until the input channel
// |times| is closed. The generator also consumes from a channel of image names
// |images| to use as the provisionable label for the tasks it generates.
func StartGenerator(ctx context.Context, w *Workload, clk clock.Clock, images <-chan string, reqIds <-chan string, events chan<- Event, eventWriters *sync.WaitGroup) {
	period := *dr(*w.Period)
	duration := *dr(*w.Duration)

	eventWriters.Add(1)

	g := Generator{}

	// Create the first After waiter prior to entering goroutine, to ensure that
	// it is set up from the beginning. This is a bit of a hack.
	waitChan := clk.After(ctx, period)

	go func() {
		defer eventWriters.Done()
		var image string
		for {
			t, ok := <-waitChan
			if !ok {
				return
			}
			waitChan = clk.After(ctx, period)

			g.NextImage--
			if g.NextImage <= 0 {
				var ok bool
				image, ok = <-images
				if !ok {
					return
				}
				g.NextImage = w.CyclesPerImage
			}

			var i int32
			for i = 0; i < w.Num; i++ {
				id, ok := <-reqIds
				if !ok {
					return
				}
				e := &EnqueueRequest{
					Request: &task.Request{
						AccountId:   w.AccountId,
						EnqueueTime: ts(t),
						Labels:      []string{image},
						Id:          id,
					},
					Duration: duration,
				}
				select {
				case events <- e:
					// pass
				case <-ctx.Done():
					return
				}
			}
		}
	}()
}
