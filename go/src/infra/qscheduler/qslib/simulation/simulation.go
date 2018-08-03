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

func RunSimulation(config Config, d time.Duration) {
	fmt.Println("Initiating simulation of duration ", d)
	// Initialize a qscheduler state.
	state := qsForConf(&config)

	mutex := sync.Mutex{}

	cState := State{
		RequestDurations: make(map[string]*duration.Duration),
		QsState:          state,
	}

	wg := sync.WaitGroup{}
	eventChannel := make(chan Event)
	images := stringStream("image_")
	reqIds := stringStream("req_")
	t0, clock := timeStream(d)

	clockIn, clockSub := ClockBroadcast()

	for _, wc := range config.Workloads {
		// Create and start generator.
		times := clockSub.Sub()
		_, out := StartGenerator(wc, t0, times, images, reqIds)
		// Copy its output stream into the event stream.
		go func() {
			defer wg.Done()
			for event := range out {
				eventChannel <- event
			}
		}()
	}
	wg.Add(len(config.Workloads))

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

	for t := range clock {
		fmt.Println("Tick      ", t.Sub(t0))
		clockIn <- t
		mutex.Lock()
		muts := scheduler.QuotaSchedule(cState.QsState, config.QsConfig)
		for mut := range muts {
			fmt.Printf("Mutation:  %#v\n", mut)
			switch mut.(type) {
			case *mutaters.AssignIdleWorker:
				v := mut.(*mutaters.AssignIdleWorker)
				times := clockSub.Sub()
				dur, _ := ptypes.Duration(cState.RequestDurations[v.RequestId])
				events := StartWorkRunner(v.WorkerId, v.RequestId, t, dur, times)
				go func() {
					for e := range events {
						eventChannel <- e
					}
				}()
			case *mutaters.PreemptTask:
				// TODO: Handle preemption.
			}
		}

		// TODO: update accounts
		// TODO: figure out a better handshake mechanism between scheduler
		// mutations and simulation events.
		mutex.Unlock()
	}
	close(clockIn)
}

func StartWorkRunner(workerID string, requestID string, startTime time.Time, duration time.Duration, clock ClockSource) <-chan *CompleteJob {
	output := make(chan *CompleteJob)
	endTime := startTime.Add(duration)
	go func() {
		for t := range clock.Times {
			if t.After(endTime) {
				output <- &CompleteJob{RequestID: requestID, WorkerID: workerID}
				clock.Done <- true
			}
		}
	}()
	return output
}

// StartGenerator starts a workload generator in its own goroutine.
//
// The workload generator will emit workload to |out| until the input channel
// |times| is closed. The generator also consumes from a channel of image names
// |images| to use as the provisionable label for the tasks it generates.
func StartGenerator(w *Workload, startTime time.Time, clock ClockSource, images <-chan string, reqIds <-chan string) (*Generator, <-chan *EnqueueRequest) {
	out := make(chan *EnqueueRequest)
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
		for t := range clock.Times {
			for !nextCycle.After(t) {
				nextCycle = nextCycle.Add(period)
				g.NextImage--
				if g.NextImage <= 0 {
					image = <-images
					g.NextImage = w.CyclesPerImage
				}

				var i int32
				for i = 0; i < w.Num; i++ {
					dur, _ := ptypes.Duration(w.Duration)
					out <- &EnqueueRequest{
						Request: &task.Request{
							AccountId:   w.AccountId,
							EnqueueTime: ts(t),
							Labels:      []string{image},
							Id:          <-reqIds,
						},
						Duration: dur,
					}
				}
			}
		}
		close(out)
	}()

	return &g, out
}
