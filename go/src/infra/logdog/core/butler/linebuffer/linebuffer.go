// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package linebuffer

import (
	"bytes"
	"strings"
)

// LineBuffer is a buffer that coalesces stream data into lines at delimiter boundaries.
// It operates lazily, storing the stream data chunks independently and only coalescing
// on demand.
type LineBuffer struct {
	Delimiter string // The delimiter to use to differentiate lines in a stream.

	delimiter    string       // Copy of Delimiter in case the user changes it mid-usage.
	buffer       bytes.Buffer // Buffer to store line data.
	lineSizes    []uint       // An array of the sizes of lines in the buffer.
	allLinesSize uint         // The aggregate length of all lines in 'lineSizes'.
	trailingSize uint         // If True, there is text without a line terminator after the last buffered line.
}

// Resets the line buffer state. Note that this does not reduce any buffer capacities.
func (lb *LineBuffer) Reset() {
	lb.buffer.Reset()
	lb.delimiter = lb.Delimiter
	lb.lineSizes = lb.lineSizes[:0] // Don't resize the underlying array.
	lb.allLinesSize = 0
	lb.trailingSize = 0
}

// Returns the number of delimited lines currently in the buffer
func (lb *LineBuffer) Lines() int {
	return len(lb.lineSizes)
}

// Appends a string to the buffer. This string may have any number of delimiters.
func (lb *LineBuffer) Append(data string) {
	if len(data) == 0 {
		return
	}

	// Zero-state initialization.
	if lb.delimiter == "" {
		lb.delimiter = lb.Delimiter
	}

	// Calculate the size of the continuous line region in the input buffer.
	remainder := data
	trailingSize := lb.trailingSize
	for {
		idx := strings.Index(remainder, lb.delimiter)
		if idx == -1 {
			trailingSize = uint(len(remainder))
			break
		}
		lineSize := idx + len(lb.delimiter)
		lb.lineSizes = append(lb.lineSizes, uint(lineSize)+trailingSize)
		lb.allLinesSize += uint(lineSize) + trailingSize

		trailingSize = 0
		remainder = remainder[lineSize:]
	}

	// Add 'data' to our buffer.
	lb.buffer.Grow(len(data))
	lb.buffer.WriteString(data)
	lb.trailingSize = trailingSize
}

// Coalesces the buffers into an array of line bytes. If there are no lines, returns 'nil'.
// If 'all' is true, then any undelimited trailing text will also be consumed (implicit final delimiter)
func (lb *LineBuffer) Consume(all bool) []string {
	// Identify how much output memory we need to allocate.
	// - If we're consuming all, we'll allocate an array the size of our buffer.
	// - Otherwise, we'll iterate through the delimiters to identify the index of the last one.
	outputSize := lb.allLinesSize
	numLines := len(lb.lineSizes)
	if all && lb.trailingSize > 0 {
		// Formed from the remainder of the last line.
		numLines++
		outputSize += lb.trailingSize
	}

	// If we have no output, do nothing.
	if outputSize == 0 {
		return nil
	}

	// Allocate and load our output buffer
	outputBuffer := make([]byte, int(outputSize))
	outputLines := make([]string, 0, numLines)

	// Isolate and export our lines
	copy(outputBuffer, lb.buffer.String())
	output := string(outputBuffer)

	for _, lineSize := range lb.lineSizes {
		// Append the line (minus delimiter) to our output array
		outputLines = append(outputLines, output[:int(lineSize)-len(lb.delimiter)])
		output = output[int(lineSize):]
	}

	// If we're consuming all, append the last chunk as well
	lastChunk := lb.buffer.String()[lb.allLinesSize:]

	// Clear our global buffer state. This will reset our buffer size pointer, but won't actually
	// remove any data, so 'lastChunk' is still valid.
	lb.Reset()

	if len(lastChunk) > 0 {
		if all {
			outputLines = append(outputLines, lastChunk)
		} else {
			// Add 'lastChunk' back onto our (new-cleared) buffer
			lb.Append(lastChunk)
		}
	}

	return outputLines
}
