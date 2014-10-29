// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package butler

import (
	"fmt"
	"runtime/debug"
	"sync"

	"github.com/golang/glog"
	"infra/libs/signalChannel"
	"infra/logdog/core/butler/output"
	"infra/logdog/core/butler/stream"
	"infra/logdog/core/butler/streamserver"
)

// Core Butler instance structure. The Butler runs until closed. During operation, it acts as a system
// router, routing:
// - Messages from Streams to the attached Output.
// - Streams from a StreamServer to the Stream list (AddStream).
//
// When Closed, it terminates any running StreamServers, then waits for Streams to Close before
// terminating.
type Butler struct {
	Output output.MessageOutputProvider

	streamServerWG    sync.WaitGroup           // WaitGroup to manage running StreamServers.
	streamServerStopC *signalChannel.CloseOnce // Channel to signal StreamServers to stop.

	streamWG    sync.WaitGroup           // WaitGroup to manage running Streams.
	streamStopC *signalChannel.CloseOnce // Stop signal channel for stream.
}

func NewButler(o output.MessageOutputProvider) *Butler {
	return &Butler{
		Output:            o,
		streamServerStopC: signalChannel.NewCloseOnce(),
		streamStopC:       signalChannel.NewCloseOnce(),
	}
}

// Adds a StreamServer to the Butler. This may be called anytime before or during Butler
// execution. After this call completes, the Butler assumes ownership of the StreamServer.
func (b *Butler) AddStreamServer(streamServer streamserver.StreamServer) {
	// Create a channel to receive streams from this StreamServer. Any streams received over this
	// channel will be attached to the Butler.
	streamC := make(chan stream.Stream)
	b.streamServerWG.Add(1)
	go func() {
		// Signal that this StreamServer is done when it will no longer add new streams.
		defer b.streamServerWG.Done()

		for {
			stream, ok := <-streamC
			if !ok {
				glog.V(2).Infof("Stream channel closed for %s; terminating.", streamServer)
				break
			}

			if err := b.AddStream(stream); err != nil {
				glog.Errorln("Failed to add stream [%s] to butler: %s", stream, err)
			}
		}
	}()

	glog.V(1).Infof("Adding stream server: %s", streamServer)
	// Run the StreamServer's blocking Serve in its own goroutine.
	go func() {
		// StreamServer cleanup, catch panics from execution.
		defer func() {
			// Close our stream channel to signal the stream ingestion goroutine that we're done.
			close(streamC)

			if r := recover(); r != nil {
				glog.Errorf("Panic while running StreamServer %s: %s\n%s", streamServer, r, debug.Stack())
			}
		}()

		if err := streamServer.Serve(streamC); err != nil {
			glog.V(1).Infof("StreamServer [%s] terminated with error: %s", streamServer, err)
		} else {
			glog.V(1).Infof("StreamServer [%s] terminated successfully.", streamServer)
		}
	}()

	// Monitor the StreamServer's close signal channel; terminate our server when it's set.
	go func() {
		<-b.streamServerStopC.C

		glog.V(1).Infof("Stop signal received for StreamServer [%v].", streamServer)
		streamServer.Close()
	}()
}

// Adds a Stream to the Butler. This may be called anytime before or during Butler
// execution. After this call completes, the Butler assumes ownership of the Stream.
func (b *Butler) AddStream(s stream.Stream) error {
	params := s.GetParams()

	// Create an Output for this stream.
	o, err := b.Output.NewOutput(&params)
	if err != nil {
		return err
	}
	// Wrap in a Butler Output.
	o = &butlerOutput{b, o}

	glog.V(1).Infof("Adding stream: %+v", s.GetParams())
	b.streamWG.Add(1)
	go func() {
		// Stream cleanup, catch panics from execution.
		defer func() {
			b.streamWG.Done()

			// Close the Stream's specific Output.
			o.Close()

			if r := recover(); r != nil {
				glog.Errorf("Panic while running Stream %s: %s\n%s", s, r, debug.Stack())
			}
		}()

		// Run the stream until it terminates. This will happen either when it is finished (EOF) or when
		// the close signal channel is closed.
		if err := s.Run(o, b.streamStopC.C); err != nil {
			glog.V(1).Infof("Stream [%s] terminated with error: %s", s, err)
		} else {
			glog.V(1).Infof("Stream [%s] terminated successfully.", s)
		}

		if glog.V(1) {
			stats := s.GetStats()
			glog.V(1).Infof("Stats for stream [%s]: %v messages, %v bytes in %v chunks",
				s, stats.Messages, stats.Bytes, stats.Chunks)
		}
	}()

	return nil
}

func (b *Butler) Run(runFunc func(b *Butler) error) error {
	// Wait for the Butler's subprocesses to finish before returning.
	defer func() {
	}()

	// Execute the Butler run function.
	glog.V(2).Infoln("Starting Butler process loop...")
	if err := runFunc(b); err != nil {
		b.ShutdownAndWait()
		return err
	}

	glog.V(2).Infoln("Waiting for Butler components to finish...")
	b.WaitForAll()
	return nil
}

// Blocks until all registered StreamServer instances have completed.
func (b *Butler) WaitForStreamServers() {
	// Wait for our StreamServer to terminate. This will happen with
	glog.V(2).Infoln("Waiting for StreamServers to complete...")
	b.streamServerWG.Wait()
	glog.V(2).Infoln("StreamServers have completed.")
}

// Blocks until all registered Streams have completed.
func (b *Butler) WaitForStreams() {
	// Wait for our StreamServer to terminate. This will happen with
	glog.V(2).Infoln("Waiting for Streams to complete...")
	b.streamWG.Wait()
	glog.V(2).Infoln("Streams have completed.")
}

// Blocks until all registered Streams have completed.
func (b *Butler) WaitForAll() {
	b.WaitForStreamServers()
	b.WaitForStreams()

	glog.V(2).Infoln("Waiting for output to Close")
	b.Output.CloseAll()
	glog.V(2).Infoln("Output has closed")
}

// Forcefully stops all running StreamServer instances managed by the Butler.
func (b *Butler) StopStreamServers() {
	glog.Infoln("Received 'StopServers()' command")
	b.streamServerStopC.Close()
}

// Forcefully stops all running StreamServer instances managed by the Butler.
func (b *Butler) StopStreams() {
	glog.Infoln("Received 'StopStreams()' command")
	b.streamStopC.Close()
}

// Forcefully stops all running Stream and StreamServer instances managed by the Butler.
func (b *Butler) ShutdownAndWait() {
	glog.Infoln("Received 'ShutdownAndWait()' command")
	b.StopStreamServers()
	b.StopStreams()

	b.WaitForAll()
}

// A MessageOutput that safely forwarding messages to the actual configured MessageOutput.
type butlerOutput struct {
	b      *Butler
	output output.MessageOutput
}

func (o *butlerOutput) String() string {
	return fmt.Sprintf("ButlerOutput[%s]", o.output)
}

// Implements output.MessageOutput
func (o *butlerOutput) GetStats() output.MessageOutputStats {
	return o.output.GetStats()
}

// Implements output.MessageOutput
func (o *butlerOutput) SendMessages(messages []*stream.Message) error {
	defer func() {
		if r := recover(); r != nil {
			glog.Errorf("Panic while sending message output to [%s]: %s\n%s", o.output, r, debug.Stack())
		}
	}()
	return o.output.SendMessages(messages)
}

// Implements output.MessageOutput
func (o *butlerOutput) Close() {
	if glog.V(1) {
		stats := o.GetStats()
		glog.V(1).Infof("Stats for output [%s]: %+v", o, stats)
	}
	o.output.Close()
}
