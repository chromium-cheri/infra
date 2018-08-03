package simulation

import (
	"fmt"
	"time"
)

type ClockSource struct {
	Times <-chan time.Time
	Done  chan<- bool
}

type ClockSink struct {
	Times chan<- time.Time
	Done  <-chan bool
}

type ClockSubscriber struct {
	newSouce <-chan ClockSource
	sub      chan<- bool
}

func (s *ClockSubscriber) Sub() ClockSource {
	s.sub <- true
	return <-s.newSouce
}

func ClockBroadcast() (chan<- time.Time, *ClockSubscriber) {
	times := make(chan time.Time)
	sinks := make(map[int]ClockSink)
	newSource := make(chan ClockSource)
	sub := make(chan bool)

	// Clock subscription goroutine.
	go func() {
		idGen := counter()
		for range sub {
			times := make(chan time.Time)
			done := make(chan bool)
			id := <-idGen
			if _, ok := sinks[id]; ok {
				panic(fmt.Sprintf("id %d already present in sink map ", id))

			}
			sinks[id] = ClockSink{times, done}
			newSource <- ClockSource{times, done}
		}
	}()

	// Clock broadcast goroutine.
	go func() {
		for t := range times {
			for id, sink := range sinks {
				select {
				case sink.Times <- t:
					// pass
				case <-sink.Done:
					delete(sinks, id)
					close(sink.Times)
				}
			}
		}
		for _, sink := range sinks {
			close(sink.Times)
		}
	}()

	return times, &ClockSubscriber{newSource, sub}
}

func counter() <-chan int {
	i := 0
	c := make(chan int)
	go func() {
		for {
			c <- i
			i++
		}
	}()
	return c
}
