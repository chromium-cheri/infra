// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package butler

import (
	"fmt"
	"runtime/debug"
	"sync"

	"github.com/golang/glog"
	"infra/logdog/butler/output"
	"infra/logdog/butler/stream"
	"infra/logdog/butler/streamserver"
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

	streamServerWG    sync.WaitGroup // WaitGroup to manage running StreamServers.
	streamServerStopC chan struct{}  // Channel to signal StreamServers to stop.

	streamWG    sync.WaitGroup // WaitGroup to manage running Streams.
	streamStopC chan struct{}  // Stop signal channel for stream.
}

func (b *Butler) String() string {
	return "Butler"
}

func NewButler(o output.MessageOutputProvider) *Butler {
	return &Butler{
		Output:            o,
		streamServerStopC: make(chan struct{}),
		streamStopC:       make(chan struct{}),
	}
}

// Adds a StreamServer to the Butler. This may be called anytime before or during Butler
// execution. After this call completes, the Butler assumes ownership of the StreamServer.
func (b *Butler) AddStreamServer(streamServer streamserver.StreamServer) {
	glog.V(1).Infof("Adding stream server: %s", streamServer)
	// Pull streams from the streamserver and add them to the Butler.
	go func() {
		// StreamServer cleanup, catch panics from execution.
		defer func() {
			if r := recover(); r != nil {
				glog.Errorf("Panic while running StreamServer %s: %s\n%s", streamServer, r, debug.Stack())
			}
		}()

		for {
			s := streamServer.GetStream()
			if s == nil {
				glog.V(1).Infof("StreamServer [%s] returned nil stream; terminating", streamServer)
				return
			}

			if err := b.AddStream(s); err != nil {
				glog.Errorf("%s: Failed to add stream %s: %s", b, s, err)
				s.Close()
			}
		}
	}()

	// Monitor the StreamServer's close signal channel; terminate our server when it's set.
	b.streamServerWG.Add(1)
	stopC := b.streamServerStopC // b/c we set this to nil on close.
	go func() {
		defer b.streamServerWG.Done()
		defer streamServer.Close()

		<-stopC
		glog.V(1).Infof("Stop signal received for StreamServer [%v].", streamServer)
	}()
}

// Adds a Stream to the Butler. This may be called anytime before or during Butler
// execution. After this call completes, the Butler assumes ownership of the Stream.
func (b *Butler) AddStream(s stream.Stream) error {
	params := s.GetParams()

	// Start the stream.
	if err := s.Start(); err != nil {
		glog.Errorf("%s: Failed to start stream %s: %s", b, s, err)
		return err
	}

	// Create an Output for this stream.
	o, err := b.Output.NewOutput(&params)
	if err != nil {
		return err
	}
	// Wrap in a Butler Output.
	o = &butlerOutput{b, o}
	// Signal channel for when the stream is finished.
	messageC := make(chan stream.MessageSlice, 1)

	// Close the stream when the Butler's streamStopC is signalled or the stream is finished.
	glog.V(1).Infof("Adding stream: %+v", s.GetParams())
	stopC := b.streamStopC // b/c we set this to nil on close.
	b.streamWG.Add(1)
	go func() {
		// Release this stream's lock on the stream WaitGroup.
		defer b.streamWG.Done()
		// Close the Stream's specific Output.
		defer func() {
			o.Close()

			if glog.V(1) {
				stats := o.GetStats()
				glog.V(1).Infof("Stats for output [%s]: %+v", o, stats)
			}
		}()

		// Close the Stream.
		defer func() {
			s.Close()

			if glog.V(1) {
				stats := s.GetStats()
				glog.V(1).Infof("Stats for stream [%s]: %v messages, %v bytes in %v chunks",
					s, stats.Messages, stats.Bytes, stats.Chunks)
			}
		}()

		// Wait for either the Butler or the stream to signal that it's finished.
	MessageLoop:
		for {
			select {
			case msg, ok := <-messageC:
				if !ok {
					glog.V(2).Infof("%s: Stream %s has finished.", b, s)
					break MessageLoop
				}

				o.SendMessages(msg)
			case <-stopC:
				glog.V(2).Infof("%s: Received stop signal for stream %s.", b, s)
				break MessageLoop
			}
		}
	}()

	// Pull MessageSlice from the stream until it's closed or finished.
	go func() {
		defer func() {
			if r := recover(); r != nil {
				glog.Errorf("%s: Panic while running Stream %s: %s\n%s", b, s, r, debug.Stack())
			}
		}()
		defer close(messageC)

		for {
			messages := s.GetMessageSlice()
			if messages == nil {
				return
			}

			messageC <- messages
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
	if b.streamServerStopC != nil {
		close(b.streamServerStopC)
		b.streamServerStopC = nil
	}
}

// Forcefully stops all running StreamServer instances managed by the Butler.
func (b *Butler) StopStreams() {
	glog.Infoln("Received 'StopStreams()' command")
	if b.streamStopC != nil {
		close(b.streamStopC)
		b.streamStopC = nil
	}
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
func (o *butlerOutput) SendMessages(messages stream.MessageSlice) {
	defer func() {
		if r := recover(); r != nil {
			glog.Errorf("Panic while sending message output to [%s]: %s\n%s", o.output, r, debug.Stack())
		}
	}()
	o.output.SendMessages(messages)
}

// Implements output.MessageOutput
func (o *butlerOutput) Close() {
	o.output.Close()
}
