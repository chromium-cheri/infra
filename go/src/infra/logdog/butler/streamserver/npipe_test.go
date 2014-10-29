// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package streamserver

import (
	"bytes"
	"io"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"infra/logdog/butler/processor"
	"infra/logdog/butler/stream"
)

// Testing interface for OS-level test routine abstraction.
type namedPipeTester interface {
	// Decorator to create and destroy a NamedPipeServer instance.
	withServer(func(i *namedPipeTestInstance)) func()
}

// Base class for a named pipe test instance, bound to a single server.
type namedPipeTestInstance struct {
	S       *NamedPipeServer
	connect func() io.WriteCloser
}

// Implementation of a Stream for testing.
type testStream struct {
	rc io.ReadCloser

	closed   bool
	messageC chan *stream.Message
}

// Implements stream.Stream
func (s *testStream) Start() error {
	s.messageC = make(chan *stream.Message)
	go func() {
		defer close(s.messageC)
		defer s.rc.Close()

		var data []byte
		buf := make([]byte, 1)
		for {
			amount, err := s.rc.Read(buf)
			if amount > 0 {
				data = append(data, buf[:amount]...)
			}
			if err != nil {
				break
			}
		}
		s.messageC <- &stream.Message{Message: processor.Message{Data: data}}
	}()
	return nil
}

// Implements stream.Stream
func (s *testStream) GetMessageSlice() stream.MessageSlice {
	msg := <-s.messageC
	if msg != nil {
		return stream.MessageSlice{msg}
	}
	return nil
}

func (s *testStream) Close() {
	s.closed = true
}

func (s *testStream) GetParams() stream.Params {
	panic("Not Implemented.")
}

func (s *testStream) GetStats() stream.Stats {
	panic("Not Implemented.")
}

func testNamedPipeServer(t *testing.T, npt namedPipeTester) {
	SkipConvey(`A named pipe server will panic if closed without listening.`, t, npt.withServer(func(i *namedPipeTestInstance) {
		So(func() { i.S.Close() }, ShouldPanic)
	}))

	SkipConvey(`A listening named pipe server will panic if double-closed.`, t, npt.withServer(func(i *namedPipeTestInstance) {
		e := i.S.Listen()
		So(e, ShouldBeNil)

		i.S.Close()
		So(func() { i.S.Close() }, ShouldPanic)
	}))

	Convey(`A listening named pipe server can receive stream data.`, t, npt.withServer(func(i *namedPipeTestInstance) {
		// Configure the 'newStream' function.
		i.S.newStream = func(rc io.ReadCloser, _ *stream.Config, _ processor.Processor) stream.Stream {
			return &testStream{rc: rc}
		}

		e := i.S.Listen()
		So(e, ShouldBeNil)

		handshake := `{"content-type": "application/octet-stream"}`
		content := bytes.Repeat([]byte("THIS IS A TEST STREAM "), 100)

		// Connect in a separate goroutine.
		doneC := make(chan struct{})
		go func() {
			defer close(doneC)

			// Create a connection to our server instance.
			w := i.connect()
			defer w.Close()

			// Negotitate and write our data as a binary stream.
			w.Write([]byte(HandshakeProtocolV1FrameHeaderMagic))
			w.Write(makeHandshake(len(handshake), handshake))
			w.Write(content)
		}()

		stream := i.S.GetStream()
		So(stream, ShouldNotBeNil)
		So(stream.Start(), ShouldBeNil)

		// Consume all of the messages in the stream.
		var recvData []byte
		for {
			m := stream.GetMessageSlice()
			if m == nil {
				break
			}

			// Aggregate our data.
			for _, message := range m {
				t.Log("Message Data:", string(message.Data))
				recvData = append(recvData, message.Data...)
			}
		}

		// Reap the goroutine.
		<-doneC

		// Does the data match?
		So(recvData, ShouldResemble, content)

		Reset(func() {
			stream.Close()
			i.S.Close()
		})
	}))
}
