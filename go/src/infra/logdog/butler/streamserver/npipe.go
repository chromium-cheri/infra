// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package streamserver

import (
	"errors"
	"fmt"
	"io"
	"net"
	//"runtime/debug"

	"github.com/golang/glog"
	"infra/logdog/butler/processor"
	"infra/logdog/butler/stream"
)

type newStreamFunc func(rc io.ReadCloser, c *stream.Config, proc processor.Processor) stream.Stream

// Base class for OS-specific stream server implementations.
type namedPipeServerBase struct {
	streamC chan stream.Stream
	closeC  chan struct{}
	l       net.Listener // The Listener to use for client connections.

	// Override how a new stream is created (for testing). Will default to stream.NewStream.
	newStream newStreamFunc
}

// Implements StreamServer.Connect
func (s *NamedPipeServer) Listen() error {
	// Initialize our stream channel.
	s.streamC = make(chan stream.Stream)
	s.closeC = make(chan struct{})

	// Create a listener (OS-specific).
	var err error
	s.l, err = s.createListener()
	if err != nil {
		return err
	}

	// Poll the Listener for new connections in a separate goroutine. This will terminate when
	// the server is Close()d.
	go s.serve()
	return nil
}

// StreamServer.GetStream
func (s *NamedPipeServer) GetStream() stream.Stream {
	if s.streamC == nil {
		panic("The stream server must be Listen()ing.")
	}

	closeC := s.closeC // Retained b/c close sets this to nil.
	select {
	case <-closeC:
		glog.V(0).Infof("%s: Received close signal.", s)
		return nil

	case stream := <-s.streamC:
		if stream != nil {
			glog.V(0).Infof("%s: Delivering new stream: %s", s, stream)
			return stream
		}
	}

	return nil
}

// Implements StreamServer.Close
func (s *NamedPipeServer) Close() {
	if s.closeC == nil {
		panic("Cannot close; server is not open.")
	}

	// Close our Listener. This will cause our 'Accept' goroutine to terminate.
	s.l.Close()

	// Close our closeC to signal that we're closed. Any blocking GetStream will return with nil.
	close(s.closeC)
	s.closeC = nil
}

// Continuously pulls connections from the supplied Listener and returns them as connections
// to streamC for consumption by GetStream().
func (s *NamedPipeServer) serve() {
	// Identify our 'newStream' function.
	ns := s.newStream
	if ns == nil {
		ns = stream.NewStream
	}

	nextId := clientId(0)
	for {
		glog.V(2).Infof("%s: Beginning Accept() loop cycle", s)
		conn, err := s.l.Accept()
		if err != nil {
			glog.Errorf("%s: Error during Accept(): %s", s, err)
			break
		}

		// Spawn a goroutine to handle this connection. This goroutine will take ownership of the
		// connection, closing it as appropriate.
		npConn := &namedPipeConn{
			id:   nextId,
			conn: conn,
			name: conn.RemoteAddr().String(),
		}
		glog.V(0).Infof("%s: Received connection %s", s, npConn)
		go func(conn *namedPipeConn) {
			// Catch panics during connection negotiation.
			defer func() {
				/*
					if r := recover(); r != nil {
						glog.Errorf("%s: Panic while handling %s: %s\n%s", s, conn, r, debug.Stack())
					}
				*/
			}()
			// Close the connection as a failssafe. If we have punted it through streamC, the decoupling
			// will make this into a no-op.
			defer conn.closeConn()

			config, err := conn.getStreamConfig()
			if err != nil {
				glog.Warningf("%s: Failed to negotitate stream config: %s", conn, err)
				return
			}

			proc, err := processor.GetForMIMEType(config.ContentType)
			if err != nil {
				glog.Warningf("%s: Failed to get processor for stream: %s", conn, err)
				return
			}

			s.streamC <- ns(conn.decoupleConn(), config, proc)
		}(npConn)
		nextId += 1
	}
	glog.V(2).Infof("%s: Exiting 'Accept()' loop (served %d connection(s))", s, nextId)
}

//
// namedPipeClient
//

// Manages a single named pipe connection.
type namedPipeConn struct {
	id   clientId      // Client ID, used for debugging correlation.
	conn io.ReadCloser // The underlying client connection.
	name string        // The name of this connection, for debugging purposes.
}

// String conversion (for logging).
func (c *namedPipeConn) String() string {
	return fmt.Sprintf("(%d %s)", c.id, c.name)
}

// Handles the handshaking and registration of a single connection. If the connection successfully
// handshakes, it will be registered as a stream and supplied to the local streamC; otherwise, it
// will be closed.
//
// The client connection opens with a handshake protocol. Once complete, the connection itself becomes the
// stream.
func (c *namedPipeConn) getStreamConfig() (*stream.Config, error) {
	// Read the handshake header.
	glog.V(1).Infof("%s: Beginning handshake", c)

	// Determine which protocol we're using by reading the first (magic) bytes.
	protocol, err := getProtocolFromMagic(c.conn)
	if err != nil {
		glog.Errorf("%s: Failed to determine protocol from header: %s", c, err)
		return nil, errors.New("Failed to determine protocol.")
	}

	// Load the stream configuration from the protocol.
	config, err := protocol.LoadStreamConfig(c.conn)
	if err != nil {
		glog.Errorf("%s: Failed to read stream config: %s", c, err)
		return nil, StreamConfigError
	}
	return config, nil
}

// Closes the underlying connection.
func (c *namedPipeConn) closeConn() {
	conn := c.decoupleConn()
	if conn != nil {
		if err := conn.Close(); err != nil {
			glog.Warningf("%s: Error on Close(): %s", c, err)
		}
	}
}

// Decouples the active connection, returning it and setting the connection to nil.
func (c *namedPipeConn) decoupleConn() (conn io.ReadCloser) {
	conn, c.conn = c.conn, nil
	return
}
