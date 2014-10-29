// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package processor

import (
	"fmt"

	"infra/logdog/types"
)

// A function that instantiates a new Processor.
type ProcessorFactory func() Processor

// This associates content types with ProcessorFactories that handle them.
type ProcessorRegistry struct {
	mimeMap map[types.ContentType]ProcessorFactory // MIME type registration/association
}

// Register a MIME type with its processor factory.
func (pr *ProcessorRegistry) RegisterMIMEType(mime types.ContentType, processor ProcessorFactory) {
	// Initialize on first registration.
	if pr.mimeMap == nil {
		pr.mimeMap = make(map[types.ContentType]ProcessorFactory)
	}

	if _, ok := pr.mimeMap[mime]; ok {
		panic(fmt.Sprintf("A processor is already registered for %v: %v", mime, processor))
	}
	pr.mimeMap[mime] = processor
}

// Get the processor factory for a given MIME type.
func (pr *ProcessorRegistry) GetForMIMEType(mime types.ContentType) (Processor, error) {
	if pr.mimeMap != nil {
		if factory, ok := pr.mimeMap[mime]; ok {
			proc := factory()
			if proc == nil {
				panic("Processor factory returned nil.")
			}
			return proc, nil
		}
	}
	return nil, fmt.Errorf("No processor registered for MIME type: %s", mime)
}

// A Processor buffers data and extracts Messages
type Processor interface {
	// Append data to the Processor's buffer.
	Append([]byte) error

	// Process the buffered contents, extracting available Messages. This method may be called multiple
	// times to return successive messages. If there are no more Messages in the buffer, it will return nil.
	// If terminal is true, it is regarded as a signal that the processor should aggressively return Messages
	// in an attempt to clear its buffer, even if the messages are malformed. This is useful when the backing
	// Stream has closed.
	Process(terminal bool) *Message
}

// Global ProcessorRegistry instance.
var (
	globalRegistry ProcessorRegistry
)

// Register a MIME type with its processor factory in the global registry.
func RegisterMIMEType(mime types.ContentType, processor ProcessorFactory) {
	globalRegistry.RegisterMIMEType(mime, processor)
}

// Get the processor factory for a given MIME type from the global registry.
func GetForMIMEType(mime types.ContentType) (Processor, error) {
	return globalRegistry.GetForMIMEType(mime)
}
