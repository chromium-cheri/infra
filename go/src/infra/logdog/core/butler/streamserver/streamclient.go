// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package streamserver

import (
	"bufio"
	"fmt"
	"io"
	"net"

	"github.com/golang/glog"
	"infra/logdog/core/butler/stream"
)

type streamClient struct {
	Id           ClientId
	StreamConfig *stream.Config // The stream configuration. This is 'nil' until the handshake is complete.
	conn         net.Conn
	closeC       <-chan struct{}
}

func newStreamClient(id ClientId, conn net.Conn, closeC chan struct{}) *streamClient {
	client := streamClient{
		Id:     id,
		conn:   conn,
		closeC: closeC,
	}
	return &client
}

// Closes the underlying connection, if it is still attached.
func (c *streamClient) Close() {
	conn := c.decouple()
	if conn != nil {
		if err := conn.Close(); err != nil {
			glog.Errorln("Failed to close connection:", err)
		}
	}
}

func (c *streamClient) NegotiateStream() stream.Stream {
	glog.V(2).Infoln("Beginning client handshake")

	// Do the actual handshake in a separate goroutine so we can monitor for server shutdown.
	handshakeC := make(chan error)
	go func() {
		handshakeC <- c.handshake()
	}()

	// Monitor for events. We will catch a server close event first. If this happens, the handshake
	// will be cancelled (ideally) and ignored (regardless).
	select {
	case <-c.closeC:
		// The server has been closed! Terminate the client and complete.
		glog.V(2).Infoln("Server closed during handshake")
		c.conn.Close()

	case err := <-handshakeC:
		if err != nil {
			glog.Errorln("Failed to complete handshake:", err)
			panic("Failed to complete handshake.")
		}

		// Successfully completed client handshake; return the underying stream!
		return c.getStream()
	}

	// We haven't reaped our handshake goroutine (server closed); wait for it to finish
	err := <-handshakeC
	glog.V(1).Infoln("Reaped closed client handshake with:", err)
	panic("Reaped closed client handshake.")
}

func (c *streamClient) handshake() error {
	br := bufio.NewReader(c.conn)

	// Read the frame header magic number (version)
	magicBuf := make([]byte, len(HandshakeProtocolV1FrameHeaderMagic))
	if n, err := io.ReadFull(br, magicBuf); (n != len(magicBuf)) || (err != nil) {
		return fmt.Errorf("Failed to read frame header magic number: %v", err)
	}

	// Check the magic number/version
	magic := string(magicBuf)
	var protocol HandshakeProtocol
	switch magic {
	case HandshakeProtocolV1FrameHeaderMagic:
		protocol = &HandshakeProtocolV1{}

	default:
		glog.Errorf("Unrecognized frame header magic number: %#X", magic)
		return InvalidFrameMagicError
	}

	// Load the stream configuration
	config, err := protocol.LoadStreamConfig(br)
	if err != nil {
		glog.Errorf("Failed to read stream config: %v", err)
		return StreamConfigError
	}

	c.StreamConfig = config
	return err
}

// Detaches the underlying connection from a client and returns it. If the connection has
// already been detached, 'nil' will be returned.
func (c *streamClient) decouple() (conn net.Conn) {
	conn = c.conn
	if conn != nil {
		c.conn = nil
	}
	return
}

// Decouples the underlying connection and returns it as a Butler Stream.
func (c *streamClient) getStream() stream.Stream {
	conn := c.decouple()
	if conn == nil {
		panic("Cannot create stream from decoupled connection")
	}

	r := newDeadlineReader(conn)
	return stream.NewStream(r, c.StreamConfig, nil)
}
