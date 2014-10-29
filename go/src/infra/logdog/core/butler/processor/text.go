// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package processor

import (
	"infra/logdog/core/butler/linebuffer"
	"infra/logdog/types"
)

// Structure that produces lines of data from input bytes. This is typically implemented
// by a 'linebuffer.LineBuffer'.
type LineProducer interface {
	Append(line string)             // Add string data to the producer.
	Consume(terminal bool) []string // Consume any pending lines. If 'terminal', consume without delimiter.
	Reset()                         // Resets the LineProducer to an empty state.
}

type TextProcessor struct {
	lp LineProducer // The text processor's line producer
}

func init() {
	// Register with the global Processor registry.
	RegisterMIMEType(types.ContentTypeText, func() Processor {
		return NewTextProcessor(&linebuffer.LineBuffer{Delimiter: "\n"})
	})
}

// Instantiates a new TextProcessor using a LineProducer.
func NewTextProcessor(lp LineProducer) Processor {
	return &TextProcessor{
		lp: lp,
	}
}

func (self *TextProcessor) Append(data []byte) error {
	if data != nil {
		self.lp.Append(string(data))
	}
	return nil
}

func (self *TextProcessor) Process(terminal bool) *Message {
	lines := self.lp.Consume(terminal)
	if len(lines) == 0 {
		return nil
	}

	return &Message{
		Lines: lines,
	}
}

// Testing function to reset the TextProcessor.
func (self *TextProcessor) reset() {
	self.lp.Reset()
}
