// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package processor

// A container for a single logged message line.
type Message struct {
	Lines []string // Message lines.
	Data  []byte   // Message data bytes.
}

// Estimate the number of data bytes in the message. This is intended for accounting only.
func (msg *Message) EstimateBytes() uint {
	var count uint
	for _, line := range msg.Lines {
		count += uint(len(line))
	}
	count += uint(len(msg.Data))
	return count
}
