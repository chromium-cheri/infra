// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package linebuffer

import (
	"fmt"
	. "github.com/smartystreets/goconvey/convey"
	"testing"
)

// Tests that the LineBuffer is in an empty state.
func shouldBeEmpty(actual interface{}, expected ...interface{}) string {
	lb := actual.(*LineBuffer)
	if lb.buffer.Len() > 0 {
		return fmt.Sprintf("LineBuffer buffer is not empty (Len() == %v)", lb.buffer.Len())
	}

	if lb.allLinesSize != 0 {
		return fmt.Sprintf("LineBuffer has a line count (%v)", lb.allLinesSize)
	}

	if len(lb.lineSizes) != 0 {
		return fmt.Sprintf("LineBuffer has line sizes elements: %v", lb.lineSizes)
	}

	if lb.trailingSize != 0 {
		return fmt.Sprintf("LineBuffer has a trailing size: %v", lb.trailingSize)
	}

	return ""
}

// Tests that the LineBuffer is not in an empty state.
func shouldNotBeEmpty(actual interface{}, expected ...interface{}) string {
	result := shouldBeEmpty(actual, expected...)
	if result == "" {
		return "LineBuffer is empty."
	}
	return ""
}

func TestLineBuffer(t *testing.T) {
	Convey(`A linebuffer should start in a clean state.`, t, func() {
		lb := &LineBuffer{Delimiter: "\n"}
		So(lb, shouldBeEmpty)
	})

	Convey(`A linebuffer with text should not be in a clean state.`, t, func() {
		lb := &LineBuffer{Delimiter: "\n"}
		lb.Append("A\nB\nC")
		So(lb, shouldNotBeEmpty)

		Convey(`After calling Reset(), should return to a clean state.`, func() {
			lb.Reset()
			So(lb, shouldBeEmpty)
		})
	})

	Convey("Given a newline-delimited linebuffer", t, func() {
		lb := &LineBuffer{Delimiter: "\n"}

		Convey("Appending an empty string should yield an empty buffer.", func() {
			lb.Append("")
			So(lb.buffer.Len(), ShouldEqual, 0)
		})

		Convey("When appending a string without the delimiter", func() {
			var i byte
			for i = 0; i < 10; i++ {
				lb.Append(string('A' + i))
			}

			Convey("The buffer should hold 10 characters.", func() {
				So(lb.buffer.Len(), ShouldEqual, 10)
			})

			Convey("No delimiter should be detected.", func() {
				So(lb.allLinesSize, ShouldEqual, 0)
			})
		})

		Convey(`When appending TEST\n, which ends with the delimiter`, func() {
			lb.Append("TEST\n")

			// Carve off the line
			Convey("There should be exactly one line: 'TEST'.", func() {
				So(lb.Consume(false), ShouldResemble, []string{"TEST"})
			})
		})

		Convey(`When appending TEST\nTEST2\nTEST3\nTEST4`, func() {
			lb.Append("TEST\nTEST2\nTEST3\nTEST4")

			Convey(`Should contain lines: ["TEST", "TEST2", "TEST3"].`, func() {
				So(lb.Consume(false), ShouldResemble, []string{"TEST", "TEST2", "TEST3"})
			})
		})

		Convey(`Should consume properly When iteratively appending text with delimiters.`, func() {
			lb.Append("TEST")
			So(len(lb.Consume(false)), ShouldEqual, 0)

			lb.Append("ING\n")
			So(lb.Consume(false), ShouldResemble, []string{"TESTING"})

			lb.Append("\nMULTIPLE\nLINES")
			So(lb.Consume(false), ShouldResemble, []string{"", "MULTIPLE"})

			lb.Append("\n\nFIN\n")
			So(lb.Consume(false), ShouldResemble, []string{"LINES", "", "FIN"})
			So(len(lb.Consume(false)), ShouldEqual, 0)
		})

		Convey(`When terminally consuming with an empty buffer`, func() {
			Convey(`Should not contain any lines.`, func() {
				So(len(lb.Consume(true)), ShouldEqual, 0)
			})
		})

		Convey(`When terminally consuming with "TESTING\n" in the buffer`, func() {
			lb.Append("TESTING\n")

			Convey(`Should contain ["TESTING"].`, func() {
				So(lb.Consume(true), ShouldResemble, []string{"TESTING"})
			})
		})

		Convey(`When terminally consuming with "TESTING\nROUND2\nFOUR\nLINES" in the buffer`, func() {
			lb.Append("TESTING\nROUND2\nFOUR\nLINES")

			Convey(`Should contain ["TESTING", "ROUND2", "FOUR", "LINES"].`, func() {
				So(lb.Consume(true), ShouldResemble, []string{"TESTING", "ROUND2", "FOUR", "LINES"})
			})
		})

		Reset(func() {
			lb.Reset()
		})
	})

	Convey("Given a Windows newline-delimited linebuffer", t, func() {
		lb := &LineBuffer{Delimiter: "\r\n"}

		Convey(`When appending "TESTING\r\nROUND2\r\nFOUR\r\nLINES\n" in the buffer`, func() {
			lb.Append("TESTING\r\nROUND2\r\nFOUR\r\nLINES\n")

			Convey(`When non-terminally consuming`, func() {
				lines := lb.Consume(false)

				Convey(`Should contain ["TESTING", "ROUND2", "FOUR"].`, func() {
					So(lines, ShouldResemble, []string{"TESTING", "ROUND2", "FOUR"})
				})

				Convey(`Should have remainder "LINES\n".`, func() {
					So(lb.buffer.String(), ShouldEqual, "LINES\n")
				})
			})

			Convey(`Terminal should contain ["TESTING", "ROUND2", "FOUR", "LINES\n"].`, func() {
				So(lb.Consume(true), ShouldResemble, []string{"TESTING", "ROUND2", "FOUR", "LINES\n"})
			})
		})
	})
}
