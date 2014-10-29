// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package stream

import (
	"errors"
	"fmt"
	"io"
	"sync"
	"testing"
	"unicode/utf8"

	. "github.com/smartystreets/goconvey/convey"

	"infra/logdog/butler/processor"
	"infra/logdog/types"
)

// Test Processor implementation. All data is appended to a central buffer and returned
// rune-by-rune as individual strings.
type testProcessor struct {
	E error
	S bool // If true, the processor will not return messages until terminal.

	data []byte
}

func (p *testProcessor) Append(data []byte) error {
	if p.E == nil {
		p.data = append(p.data, data...)
	}
	return p.E
}

func (p *testProcessor) Process(terminal bool) (msg *processor.Message) {
	if p.S && !terminal {
		return
	}

	r, size := utf8.DecodeRune(p.data)
	if r == utf8.RuneError {
		return
	}

	msg = &processor.Message{Lines: []string{fmt.Sprintf("%c", r)}}
	p.data = p.data[size:]
	return
}

// Fake implementation of a net.Error
type fakeNetError struct {
	err       string
	temporary bool
	timeout   bool
}

// Implements net.Error
func (f *fakeNetError) Error() string {
	return f.err
}

// Implements net.Error
func (f *fakeNetError) Temporary() bool {
	return f.temporary
}

// Implements net.Error
func (f *fakeNetError) Timeout() bool {
	return f.timeout
}

type testReaderError struct {
	E error // The error code to return.
	R bool  // If True, perform the read anyway.
}

// An implementation of an io.ReadCloser that is controllable by the test.
type testReader struct {
	C      chan string
	Errors []testReaderError

	closeOnce sync.Once
	buf       []byte
}

func newTestReader() *testReader {
	return &testReader{
		C: make(chan string, 1),
	}
}

func (r *testReader) shiftError() (error, bool) {
	if len(r.Errors) > 0 {
		var e testReaderError
		e, r.Errors = r.Errors[0], r.Errors[1:]
		return e.E, e.R
	}
	return nil, true
}

// Implements io.ReadCloser
func (r *testReader) Read(buf []byte) (int, error) {
	err, doAction := r.shiftError()
	if !doAction {
		return 0, err
	}

	if len(r.buf) == 0 {
		data := <-r.C
		if len(data) > 0 {
			r.buf = append(r.buf, []byte(data)...)
		}
	}

	if len(r.buf) == 0 {
		return 0, io.EOF
	}

	amount := len(r.buf)
	if amount > len(buf) {
		amount = len(buf)
	}
	copy(buf[:amount], r.buf[:amount])
	r.buf = r.buf[amount:]
	return amount, err
}

// Implements io.ReadCloser
func (r *testReader) Close() error {
	err, doAction := r.shiftError()
	if doAction {
		r.finish()
	}
	return err
}

func (r *testReader) finish() {
	r.closeOnce.Do(func() {
		close(r.C)
	})
}

type accumulatingTestWriter struct {
	D []byte
}

func (w *accumulatingTestWriter) Write(data []byte) (int, error) {
	w.D = append(w.D, data...)
	return len(data), nil
}

func TestReaderStream(t *testing.T) {
	Convey(`Given basic stream parameters`, t, func() {
		proc := new(testProcessor)
		config := Config{
			Params: Params{
				Name:        "Test",
				ContentType: types.ContentTypeText,
				Tags:        nil,
			},
			Tee:        TeeNone,
			BufferSize: 0,
		}
		rc := newTestReader()

		Convey(`Should panic when created with an empty reader.`, func() {
			So(func() { NewStream(nil, &config, proc) }, ShouldPanic)
		})

		Convey(`Should panic when created with an empty configuration.`, func() {
			So(func() { NewStream(rc, nil, proc) }, ShouldPanic)
		})

		Convey(`Should panic when created with an empty processor.`, func() {
			So(func() { NewStream(rc, &config, nil) }, ShouldPanic)
		})

		Convey(`A new stream`, func() {
			s := NewStream(rc, &config, proc)
			rs := s.(*readerStream)
			streamClosed := false

			Convey(`Should have correct static properties.`, func() {
				So(rs.String(), ShouldEqual, "Test")
				So(rs.config.BufferSize, ShouldEqual, DefaultBufferSize)
				So(s.GetParams(), ShouldResemble, config.Params)
				So(s.GetStats(), ShouldResemble, Stats{})
			})

			Convey(`When started`, func() {
				So(s.Start(), ShouldBeNil)

				Convey(`Should return a single terminal message with an empty Reader.`, func() {
					rc.finish()
					messages := rs.GetMessageSlice()
					So(len(messages), ShouldEqual, 1)

					msg := messages[0]
					Convey(`The message should be empty and terminal.`, func() {
						So(msg.Empty(), ShouldBeTrue)
						So(msg.Terminal, ShouldBeTrue)
					})

					Convey(`And should return nil slices afterwards.`, func() {
						So(rs.GetMessageSlice(), ShouldBeNil)
						So(rs.GetMessageSlice(), ShouldBeNil)
					})
				})

				Convey(`Should handle 3 messages, the last one termina.`, func() {
					rc.C <- "ab"
					messages := s.GetMessageSlice()
					So(len(messages), ShouldEqual, 2)
					msg0, msg1 := messages[0], messages[1]

					Convey(`Reads two available messages, then one terminal message.`, func() {

						Convey(`The first message should be non-terminal and contain "a".`, func() {
							Printf("MESSAGES: %p %d", messages, len(messages))
							So(msg0.Terminal, ShouldBeFalse)
							So(msg0.Lines, ShouldResemble, []string{"a"})
						})

						Convey(`The second message should be non-terminal and contain "b".`, func() {
							So(msg1.Terminal, ShouldBeFalse)
							So(msg1.Lines, ShouldResemble, []string{"b"})
						})

						// Read a third, terminal message.
						proc.S = true
						rc.C <- "c"
						rc.finish()

						messages = s.GetMessageSlice()
						So(len(messages), ShouldEqual, 1)
						msg2 := messages[0]

						Convey(`The third message should be terminal and contain "c".`, func() {
							So(msg2.Terminal, ShouldBeTrue)
							So(msg2.Lines, ShouldResemble, []string{"c"})
						})
					})
				})

				Convey(`Should return a nil message slice when the stream is closed.`, func() {
					s.Close()
					streamClosed = true // So we don't close in Reset.

					messages := s.GetMessageSlice()
					So(len(messages), ShouldEqual, 1)
					So(messages[0].Terminal, ShouldBeTrue)
					So(messages[0].Empty(), ShouldBeTrue)
				})

				Convey(`When configured to time out, then read`, func() {
					rc.Errors = []testReaderError{
						testReaderError{&fakeNetError{timeout: true}, false},
					}
					rc.C <- "a"
					rc.finish()

					messages := s.GetMessageSlice()
					So(len(messages), ShouldEqual, 1)
					So(messages[0].Empty(), ShouldBeFalse)
				})

				Convey(`When configured to fail with a net.Error`, func() {
					rc.Errors = []testReaderError{
						testReaderError{&fakeNetError{err: "ERROR!"}, false},
					}
					rc.C <- "a"
					rc.finish()

					messages := s.GetMessageSlice()
					So(len(messages), ShouldEqual, 1)
					So(messages[0].Empty(), ShouldBeTrue)
					So(messages[0].Terminal, ShouldBeTrue)
				})

				Convey(`When configured to fail with a regular error`, func() {
					rc.Errors = []testReaderError{
						testReaderError{errors.New("ERROR!"), false},
					}
					rc.C <- "a"
					rc.finish()

					messages := s.GetMessageSlice()
					So(len(messages), ShouldEqual, 1)
					So(messages[0].Empty(), ShouldBeTrue)
					So(messages[0].Terminal, ShouldBeTrue)
				})

				Convey(`When configured to fail to close`, func() {
					rc.Errors = []testReaderError{
						testReaderError{errors.New("Read Error"), false},
						testReaderError{errors.New("Close Error"), true},
					}
					rc.finish()
				})
			})

			Convey(`When configured with a Tee writer and started`, func() {
				tw := new(accumulatingTestWriter)
				rs.teeWriter = tw
				So(s.Start(), ShouldEqual, nil)

				proc.S = true
				rc.C <- "abc"
				rc.finish()
				messages := s.GetMessageSlice()
				So(len(messages), ShouldEqual, 3)
				So(tw.D, ShouldResemble, []byte("abc"))
			})

			Reset(func() {
				if !streamClosed {
					s.Close()
				}
			})
		})
	})
}
