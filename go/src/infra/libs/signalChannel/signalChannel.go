// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package signalChannel

import (
	"sync"
)

// A minimal channel used to send a signal on closing.
type SignalChannel chan struct{}

// A structure wrapping a SignalChannel ensuring that it will only be closed once.
type CloseOnce struct {
	C SignalChannel // The underlying signal channel.

	closeOnce sync.Once // Synchronizing unit to make sure the channel closes exactly once.
}

// Instantiates a new CloseSignalChannel.
func NewCloseOnce() *CloseOnce {
	return &CloseOnce{
		C: make(SignalChannel),
	}
}

func (c *CloseOnce) Close() {
	c.closeOnce.Do(func() {
		close(c.C)
	})
}
