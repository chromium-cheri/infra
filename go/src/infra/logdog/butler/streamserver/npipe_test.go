// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package streamserver

import (
	"bytes"
	"io"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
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

func testNamedPipeServer(t *testing.T, npt namedPipeTester) {
	Convey(`A named pipe server will panic if closed without listening.`, t, npt.withServer(func(i *namedPipeTestInstance) {
		So(func() { i.S.Close() }, ShouldPanic)
	}))

	Convey(`A listening named pipe server will panic if double-closed.`, t, npt.withServer(func(i *namedPipeTestInstance) {
		e := i.S.Listen()
		So(e, ShouldBeNil)

		i.S.Close()
		So(func() { i.S.Close() }, ShouldPanic)
	}))

	Convey(`A listening named pipe server can receive stream data.`, t, npt.withServer(func(i *namedPipeTestInstance) {
		e := i.S.Listen()
		So(e, ShouldBeNil)
		defer i.S.Close()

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
		defer stream.Close()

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
	}))
}
