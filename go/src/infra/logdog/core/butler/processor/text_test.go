// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package processor

import (
	"bufio"
	. "github.com/smartystreets/goconvey/convey"
	"strings"
	"testing"
)

// Implementation of 'LineProducer' for testing.
type StubLineProducer struct {
	data string
}

// Implements 'LineProducer.Append'
func (lp *StubLineProducer) Append(s string) {
	lp.data = strings.Join([]string{lp.data, s}, "")
}

// Implements 'LineProducer.Process'
func (lp *StubLineProducer) Consume(terminal bool) (result []string) {
	result = []string{}
	s := bufio.NewScanner(strings.NewReader(lp.data))
	for s.Scan() {
		result = append(result, s.Text())
	}

	// Truncate / retaun the last line if we're not terminal and it doesn't end in a delimiter.
	if !terminal && len(result) > 0 && !strings.HasSuffix(result[len(result)-1], "\n") {
		lp.data, result = result[len(result)-1], result[:len(result)-1]
	}

	// Truncate all delimiters
	for idx, l := range result {
		if strings.HasSuffix(l, "\n") {
			result[idx] = l[:len(l)-1]
		}
	}
	return result
}

// Resets the line producer to a clean state.
func (lp *StubLineProducer) Reset() {
	lp.data = ""
}

// Tests that 'msg' is well-formed for a text message and has the described lines.
func checkLinesMatch(t *testing.T, msg *Message, lines ...string) (r bool) {
	r = true

	if msg.Data != nil {
		r = false
		t.Error("Message has data")
	}

	idx := 0
	if msg.Lines == nil {
		if len(lines) > 0 {
			r = false
			t.Error("Message has no lines")
		}
	} else {
		for ; idx < len(msg.Lines); idx++ {
			if idx >= len(lines) {
				r = false
				t.Errorf("Message has superfluous line #%v: [%v]", idx, msg.Lines[idx])
				continue
			}
			if msg.Lines[idx] != lines[idx] {
				r = false
				t.Errorf("Message line #%v does not match: [%v] != [%v]", idx, msg.Lines[idx], lines[idx])
			}
		}
	}

	for ; idx < len(lines); idx++ {
		r = false
		t.Errorf("Expected addition line #%v: [%v]", idx, lines[idx])
	}
	return
}

func TestTextProcessor(t *testing.T) {
	Convey(`A new TextProcessor with a testing LineProducer`, t, func() {
		lp := new(StubLineProducer)
		tp := NewTextProcessor(lp)

		Convey(`When run with no data, yields nil.`, func() {
			So(tp.Process(false), ShouldBeNil)
		})

		Convey(`When "asdf" is appended`, func() {
			tp.Append([]byte("asdf"))

			Convey(`When processed non-terminally, yields nil.`, func() {
				So(tp.Process(false), ShouldBeNil)
			})

			Convey(`When processed terminally, yields a message`, func() {
				msg := tp.Process(true)
				So(msg, ShouldNotBeNil)

				Convey(`The message has a nil Data field.`, func() {
					So(msg.Data, ShouldBeNil)
				})

				Convey(`The message has a Lines field containing ["asdf"].`, func() {
					So(msg.Lines, ShouldResemble, []string{"asdf"})
				})
			})
		})

		Convey(`When "asdf\n1234" is appended`, func() {
			tp.Append([]byte("asdf\n1234"))

			Convey(`When processed, non-terminally, yields a message`, func() {
				msg := tp.Process(false)
				So(msg, ShouldNotBeNil)

				Convey(`The message has a nil Data field.`, func() {
					So(msg.Data, ShouldBeNil)
				})

				Convey(`The message has a Lines field containing ["asdf"].`, func() {
					So(msg.Lines, ShouldResemble, []string{"asdf"})
				})
			})

			Convey(`When processed, terminally, yields a message`, func() {
				msg := tp.Process(true)
				So(msg, ShouldNotBeNil)

				Convey(`The message has a nil Data field.`, func() {
					So(msg.Data, ShouldBeNil)
				})

				Convey(`The message has a Lines field containing ["asdf", "1234"].`, func() {
					So(msg.Lines, ShouldResemble, []string{"asdf", "1234"})
				})
			})
		})

		Reset(func() {
			tp.(*TextProcessor).reset()
		})
	})
}
