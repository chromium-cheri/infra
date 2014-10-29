// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package streamserver

import (
	"errors"
	"fmt"
	"net"
	"runtime/debug"
	"sync"
	"time"

	"github.com/golang/glog"
	"infra/logdog/core/butler/stream"
)

// High-level stream server interface
type StreamServer interface {
	Connect() error                   // Performs initial connection and setup
	Serve(chan<- stream.Stream) error // Serves streams, blocking until 'Close()' is called
	Close()                           // Closes the stream server
}

// Error that occurs when a frame's magic number is invalid or unrecognized.
var InvalidFrameMagicError = errors.New("Unknown magic number / version constant in frame header")

// Error that occurs when a stream configuration is malformed or invalid
var StreamConfigError = errors.New("Failed to read stream configuration")

// Error that occurs when a stream configuration is malformed or invalid
var MalformedConfigError = errors.New("Malformed or invalid stream configuration")

// An client ID, used for logging only
type ClientId uint

type nPipeStreamServer struct {
	name      string  // The name of the stream server, used for logging only
	config    *Config // Configuration
	listener  net.Listener
	closeC    chan struct{} // Channel used to close clients that haven't been served (handshaking, etc.)
	closeOnce sync.Once
}

// Wrapper around a net.Conn that applies a stream properties on 'Read()' and 'Close()' boundaries.
type deadlineReader struct {
	conn     net.Conn      // The underlying connection
	deadline time.Duration // The read deadline to apply prior to each 'Read()'
}

func NewStreamServer(name string, config Config) StreamServer {
	s := nPipeStreamServer{
		name:   name,
		config: &config,
		closeC: make(chan struct{}),
	}
	return &s
}

// Output a nice string representation.
func (s *nPipeStreamServer) String() string {
	return fmt.Sprintf("NPipe[%s]", s.name)
}

// Implements StreamServer.Connect
func (s *nPipeStreamServer) Connect() error {
	listener, err := s.createListener()
	if err != nil {
		return err
	}
	s.listener = listener
	return nil
}

// StreamServer.Serve
func (s *nPipeStreamServer) Serve(streamC chan<- stream.Stream) error {
	if s.listener == nil {
		panic("Cannot 'Serve()' before a successful 'Connect()'")
	}

	// Run our 'Accept()' in a goroutine so we can monitor for 'closeC' signals.
	connC := make(chan net.Conn)
	go func() {
		glog.V(2).Infoln("Entering 'Accept()' loop")
		for {
			conn, err := s.listener.Accept()
			if err != nil {
				glog.Errorln("Error during Listener 'Accept()':", err)
				break
			}
			connC <- conn
		}
		glog.V(2).Infoln("Exiting 'Accept()' loop")

		// Signal that we're finished 'Accept()'ing by closing our connection channel
		close(connC)
	}()

	var clientWaitGroup sync.WaitGroup
	clientId := ClientId(0)

	glog.V(2).Infoln("Entering 'Serve()' loop")
ServeLoop:
	for {
		select {
		case <-s.closeC:
			// We have been signalled to close. Terminate our serve loop.
			glog.V(2).Infoln("Received 'close' signal in serve loop")
			break ServeLoop

		case conn, ok := <-connC:
			if !ok {
				glog.Errorln("Error during 'Accept()' loop; terminating")
				break ServeLoop
			}

			// We have received a new connection. Wrap it in a managed client and begin processing
			client := newStreamClient(clientId, conn, s.closeC)
			clientId += 1

			// Begin client handshake. When the client is finished handshaking, it will register its
			// as a stream with 'streamC'. If we are 'Close()'d before handshaking is complete, our
			// 'closeC' will alert the client that we are closed and it will refrain from
			// registering.
			clientWaitGroup.Add(1)
			go func(client *streamClient) {
				defer func() {
					if r := recover(); r != nil {
						glog.Errorf("Failed to negotiate client stream: %s", debug.Stack())
					}
				}()
				defer client.Close()
				defer clientWaitGroup.Done()

				stream := client.NegotiateStream()

				glog.V(1).Infoln("Successfully negotiated client stream")
				streamC <- stream
			}(client)
		}
	}
	glog.V(2).Infoln("Exiting 'Serve()' loop")

	// Reap any connections between closing our Listener and the 'Accept()' goroutine terminating.
	for {
		conn, ok := <-connC
		if !ok {
			break
		}
		glog.Warningln("Termianting client connection that connected after 'Close()':", conn)
		conn.Close()
	}

	// Wait until all clients have finished. If we are here because of an 'Accept()' error instead
	// of a 'Close()' call, this could be a while!
	clientWaitGroup.Wait()

	return nil
}

// Implements StreamServer.Close
func (s *nPipeStreamServer) Close() {
	s.closeOnce.Do(func() {
		// Close our 'closeC' channel. This will cause all client handshakes to terminate and our
		// main 'Serve()' loop to exit.
		close(s.closeC)

		// Close our Listener. This will cause our 'Accept' goroutine to terminate.
		s.listener.Close()
	})
}
