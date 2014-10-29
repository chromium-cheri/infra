// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package metered

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/golang/glog"

	buttime "infra/libs/time"
	"infra/logdog/butler/output"
	"infra/logdog/butler/stream"
)

const (
	// The default size of the message buffer.
	MessageBufferSize        = 128
	MessageChannelBufferSize = 1024
)

// An OutputProvider that wraps other OutputProviders and adds message metering to the front
// of the Output. This acts as common code for configurable log message batching to optimize
// throughput and resource saturation.
//
// Logs can be metered on any or all of several factors:
// - Count: When the pool of messages reaches a specified amount.
// - Time: After a specified amount of time.
// - Size: After a specified number of bytes.
type OutputProvider struct {
	Provider output.MessageOutputProvider // The underlying OutputProvider to use for sending.

	Count     uint          // If not zero, flush after a specified number of logs has been accumulated.
	Frequency time.Duration // If not zero, flush after a specified amount of time has expired.
	Bytes     uint          // If not zero, flush when pooled logs reach a specified number of bytes.

	initOnce sync.Once      // Used to ensure this OutputProvider is initialized exactly once.
	closeC   chan struct{}  // Channel to signal to all child outputs that they must close.
	outputWG sync.WaitGroup // WaitGroup to collect child outputs.

	timerFunc func() buttime.Timer // (Testing) Generator to instantiate timer. Defualts to buttime.GoTimer.
}

// Tests if any constraints are applied to this OutputProvider.
func (op *OutputProvider) isConstrained() bool {
	return (op.Count != 0 || op.Frequency != time.Duration(0) || op.Bytes != 0)
}

func (op *OutputProvider) init() {
	op.initOnce.Do(func() {
		op.closeC = make(chan struct{})
	})
}

// Implements output.MessageOutputProvider
func (op *OutputProvider) NewOutput(params *stream.Params) (output.MessageOutput, error) {
	if op.Provider == nil {
		return nil, errors.New("No wrapped OutputProvider is configured.")
	}

	wrappedOutput, err := op.Provider.NewOutput(params)
	if err != nil {
		return nil, err
	}

	// If we're not constrained, instantiate the wrapped OutputProvider directly.
	if !op.isConstrained() {
		return wrappedOutput, nil
	}

	op.init()
	o := &meteredOutputWrapper{
		op:       op,
		wrapped:  wrappedOutput,
		messageC: make(chan []*stream.Message, MessageChannelBufferSize),
	}

	op.outputWG.Add(1)
	go func() {
		defer op.outputWG.Done()
		defer wrappedOutput.Close()
		o.run()
	}()
	return o, nil
}

// Implements output.MessageOutputProvider
func (op *OutputProvider) CloseAll() {
	// Signal that child outputs should terminate.
	if op.closeC != nil {
		close(op.closeC)
	}

	// Wait for all child Outputs to complete.
	op.outputWG.Wait()

	// Close our wrapped output.
	if op.Provider != nil {
		op.Provider.CloseAll()
	}
}

// A single output.Output wrapped that counts/accounts for messages on this Output.
type meteredOutputWrapper struct {
	op        *OutputProvider        // The parent OutputProvider.
	wrapped   output.MessageOutput   // The wrapped Output.
	messageC  chan []*stream.Message // Channel to forward messages into.
	closeOnce sync.Once              // Ensure messageC is only closed once.

	messageAckC chan stream.MessageSlice // (Testing) If not nil, acknowledge receiving messages.
}

func (o *meteredOutputWrapper) SendMessages(msg stream.MessageSlice) {
	o.messageC <- msg
}

// Implements output.MessageOutput.SendMessage
func (o *meteredOutputWrapper) GetStats() output.MessageOutputStats {
	return o.wrapped.GetStats()
}

func (o *meteredOutputWrapper) Close() {
	o.closeOnce.Do(func() {
		close(o.messageC)
	})
}

func (o *meteredOutputWrapper) String() string {
	return fmt.Sprintf("Metered[%s]", o.wrapped)
}

func (o *meteredOutputWrapper) run() {
	var timerRunning bool

	var flushTimer buttime.Timer
	if o.op.timerFunc == nil {
		flushTimer = new(buttime.GoTimer)
	} else {
		flushTimer = o.op.timerFunc()
	}
	defer func() {
		flushTimer.Stop()
	}()

	var currentByteCount uint
	flushCount := o.op.Count
	flushByteCount := o.op.Bytes
	flushTime := o.op.Frequency
	globalCloseC := o.op.closeC

	// Build our message buffer.
	messageBufferSize := MessageBufferSize
	if flushCount > 0 {
		// Will never buffer more than this many messages.
		messageBufferSize = int(flushCount)
	}
	messages := make([]*stream.Message, 0, messageBufferSize)

	glog.V(2).Infof("%s: Starting message loop", o)
	active := true
	for active {
		flushRound := false

		select {
		case msg, ok := <-o.messageC:
			if !ok {
				glog.V(1).Infof("%s: Received instance close signal; terminating.", o)

				// Don't immediately exit the loop, since there may still be buffered messages to flush.
				active = false
				flushRound = true
				break
			}

			messages = append(messages, msg...)
			// Handle message count threshold. We do this first, since it's trivial to setup/compute.
			if flushCount > 0 && uint(len(messages)) >= flushCount {
				flushRound = true
			}
			// Handle byte threshold. Only waste time counting bytes if we're not already flushing,
			// since flushing will clear the count.
			if !flushRound && flushByteCount > 0 {
				for _, m := range msg {
					currentByteCount += m.EstimateBytes()
				}
				if currentByteCount >= flushByteCount {
					flushRound = true
				}
			}
			// Start our flush timer on message receive, if it's not already ticking. Only waste time
			// doing this if we're not already flushing, since flushing will clear the timer.
			if !flushRound && flushTime > 0 && !timerRunning {
				glog.V(2).Infoln("Starting flush timer to trigger in:", flushTime)
				flushTimer.Reset(flushTime)
				timerRunning = true
			}

			// Testing: acknowledge ingesting messages.
			if o.messageAckC != nil {
				o.messageAckC <- msg
			}

		case <-flushTimer.GetC():
			glog.V(1).Infof("%s: Flush timer has triggered.", o)
			timerRunning = false
			flushRound = true

		case <-globalCloseC:
			globalCloseC = nil
			o.Close() // Will close o.messageC. The loop will exit when that is selected.
		}

		// Should we flush?
		if flushRound {
			flushTimer.Stop()
			timerRunning = false
			currentByteCount = 0

			glog.V(2).Infof("Flush triggered! Flushing %d message(s)", len(messages))
			if len(messages) > 0 {
				o.wrapped.SendMessages(messages)

				// Clear our slice size. This does not resize the underlying array; we keep that for
				// the next round.
				messages = messages[:0]
			}
		}
	}
}
