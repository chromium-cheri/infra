// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package output

import (
	"infra/logdog/butler/stream"
)

// Interface that instantiates and manages a MessageOutput object.
type MessageOutputProvider interface {
	NewOutput(params *stream.Params) (MessageOutput, error)
	CloseAll()
}

type MessageOutput interface {
	SendMessages(stream.MessageSlice)
	GetStats() MessageOutputStats
	Close()
}

type MessageOutputStats struct {
	SentBytes         uint64
	SentMessages      uint64
	DiscardedMessages uint64
	Errors            uint64
}
