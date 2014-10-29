// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package processor

import (
	"bytes"

	"infra/logdog/types"
)

// A BinaryProcessor reads a series of chunks (byte slices) from a source. It buffers those
// chunks and presents them as a single continuous binary slice when the stream is terminated.
type BinaryProcessor struct {
	chunks [][]byte // Set of appended binary chunks, disjoint (pre-combination).
}

func init() {
	RegisterMIMEType(types.ContentTypeBinary, func() Processor {
		return &BinaryProcessor{}
	})
}

func (self *BinaryProcessor) Append(data []byte) error {
	if len(data) > 0 {
		dataClone := make([]byte, len(data))
		copy(dataClone, data)
		self.chunks = append(self.chunks, dataClone)
	}
	return nil
}

func (self *BinaryProcessor) Process(terminal bool) *Message {
	// If more data is coming, or if we have no buffered data, return 'nil'.
	if !terminal || len(self.chunks) == 0 {
		return nil
	}

	// Join our chunk sections together into a single contiguous data block.
	var messageData []byte
	if len(self.chunks) > 0 {
		messageData = bytes.Join(self.chunks, []byte{})
	}
	self.chunks = nil
	return &Message{
		Data: messageData,
	}
}

// Internal function to reset the BinaryProcessor to a clean state.
func (self *BinaryProcessor) reset() {
	self.chunks = nil
}
