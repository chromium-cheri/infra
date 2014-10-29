// The Butler instance that new streams will be added to.
// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package stream

import (
	"fmt"
	"time"

	buttime "infra/libs/time"
	"infra/logdog/butler/processor"
	"infra/logdog/types"
)

// A slice of messages.
type MessageSlice []*Message

// A self-descriptive annotated Stream message.
type Message struct {
	processor.Message

	Timestamp time.Time          // The timestamp associated with this message.
	Index     types.MessageIndex // The message's index in the stream.
	Terminal  bool               // Is this the last Message in the stream?
}

func (msg *Message) String() string {
	return fmt.Sprintf("Message{index=%v,terminal=%v,timestamp=%s} %+v",
		msg.Index, msg.Terminal, msg.Timestamp, msg.Message)
}

// Fills in the message's timestamp with the current time if it's not already populated.
func (msg *Message) FillTime(clock buttime.Clock) {
	if msg.Timestamp.IsZero() {
		msg.Timestamp = clock.Now()
	}
}

// Returns true if the message is empty.
func (msg *Message) Empty() bool {
	return (len(msg.Lines) == 0 && len(msg.Data) == 0)
}

// Returns this Message's UNIX-style timestamp.
func (msg *Message) GetTimestampU64() uint64 {
	unixTimestamp := msg.Timestamp.Unix()
	if unixTimestamp < 0 {
		return 0
	}
	return uint64(unixTimestamp)
}
