// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package fluentd

import (
	"fmt"
	"runtime/debug"
	"sync"
	"time"

	"infra/logdog/core/butler/output"
	"infra/logdog/core/butler/stream"
	"infra/logdog/types"

	"github.com/golang/glog"
	"github.com/t-k/fluent-logger-golang/fluent"
)

// Butler MessageOutput provider that sends messages to `fluentd'.
type OutputProvider struct {
	Session    types.SessionName // The session ID (used as tag prefix).
	FluentPort int               // The port of the `fluentd' daemon.
	FluentHost string            // The name of the host to upload to.

	initOnce        sync.Once      // Once instance to protect initialize().
	closeOnce       sync.Once      // Once instance to protect CloseAll().
	outputWaitGroup sync.WaitGroup // WaitGroup to manage child Output goroutines.
	closeSignalC    chan struct{}  // Channel that, when closed, signals child Outputs to terminate.
}

// Implements output.MessageOutputProvider.NewOutput
func (op *OutputProvider) NewOutput(params *stream.Params) (output.MessageOutput, error) {
	// Initialize (once).
	op.initialize()

	o := messageOutput{
		FluentConfig: op.fluentConfig(),
		Params:       *params,

		messageC: make(chan []*stream.Message),
	}

	// Run in a managed goroutine.
	op.outputWaitGroup.Add(1)
	go func() {
		// Always release this lock.
		defer func() {
			op.outputWaitGroup.Done()

			if r := recover(); r != nil {
				glog.Errorf("Panic while executing `fluentd' output for %v: %s\n%s", params.Name, r, debug.Stack())
			}
			o.Close()
		}()

		o.process(op.closeSignalC)
	}()

	return &o, nil
}

func (op *OutputProvider) initialize() {
	op.initOnce.Do(func() {
		op.closeSignalC = make(chan struct{})
	})
}

func (op *OutputProvider) fluentConfig() *fluent.Config {
	return &fluent.Config{
		FluentPort: op.FluentPort,
		FluentHost: op.FluentHost,
		TagPrefix:  string(op.Session),
	}
}

// Implements output.MessageOutputProvider.CloseAll
func (op *OutputProvider) CloseAll() {
	op.closeOnce.Do(func() {
		// Signal that our Outputs should stop.
		close(op.closeSignalC)

		op.outputWaitGroup.Wait()
	})
}

// A single MessageOutput instance. This is instantiated for each unique stream.
type messageOutput struct {
	Params       stream.Params  // The stream parameters.
	FluentConfig *fluent.Config // The underlying Fluent configuration.

	stats output.MessageOutputStats // Collected stats for this output instance.

	messageC  chan []*stream.Message // Channel used to forward incoming messages from SendMessages.
	closeOnce sync.Once              // Used to ensure our Close() is executed at most once.
}

// Interface to describe a message poster. This maps the posting methods of a fluent.Fluent object.
type messagePoster interface {
	Post(string, interface{})
	PostWithTime(string, time.Time, interface{})
}

// Implements output.MessageOutput
func (o *messageOutput) SendMessages(msg []*stream.Message) (err error) {
	// We will return an error if the 'messageC' channel has been closed.
	defer func() {
		if recover() != nil {
			err = fmt.Errorf("`fluentd' output %v.%v is closed.", o.FluentConfig.TagPrefix, o.Params.Name)
		}
	}()
	o.messageC <- msg

	return
}

// Implements output.MessageOutput
func (o *messageOutput) GetStats() output.MessageOutputStats {
	return o.stats
}

// Implements output.MessageOutput
func (o *messageOutput) Close() {
	o.closeOnce.Do(func() {
		close(o.messageC)
	})
}

// Main processing loop. Processes messages until closed.
func (o *messageOutput) process(closeSignalC chan struct{}) {
	// Instantiate our connection to the Fluent server.
	conn, err := fluent.New(*o.FluentConfig)
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to Fluent server: %v", err))
	}
	defer func() {
		if err := conn.Close(); err != nil {
			glog.Errorln("Failed to close `fluentd' connection:", err)
		}
	}()

	// Loop until we're closed or our Provider closes us.
	for {
		select {
		case <-closeSignalC:
			o.Close()

		case messages, ok := <-o.messageC:
			if !ok {
				return
			}

			// Post all received messages.
			for _, message := range messages {
				o.postMessage(conn, message)
			}
		}
	}
}

func (o *messageOutput) postMessage(poster messagePoster, msg *stream.Message) {
	var messages []interface{}

	switch o.Params.ContentType {
	case types.ContentTypeText:
		messages = make([]interface{}, len(msg.Lines))
		for idx, line := range msg.Lines {
			messages[idx] = textLogEntry{line}
			o.stats.SentBytes += uint64(len(line))
		}

	default:
		glog.Warningf("Content type `%v' not supported.", o.Params.ContentType)
		o.stats.DiscardedMessages += 1
		return
	}

	glog.V(2).Infof("Sending messages to `fluentd': %+v", messages)
	for _, message := range messages {
		poster.PostWithTime(string(o.Params.Name), msg.Timestamp, message)
	}
	o.stats.SentMessages += uint64(len(messages))
}

// Fluentd log entry for a types.ContentTypeText message.
type textLogEntry struct {
	Line string `codec:"line"`
}
