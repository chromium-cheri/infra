// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// pubsublib specifies an interface around pubsub.Message for testing purposes, implements
//  a wrapper type which implements that interface, and defines a Receive function which
//  transmits pubsub messages to a channel where they can be subscribed to in a data-hiding way

package pubsublib

import (
	"context"

	"cloud.google.com/go/pubsub"
)

// realMessage wraps pubsub messages as a Message
type realMessage struct {
	message *pubsub.Message
}

var _ Message = &realMessage{}

// Attributes of the message
func (m *realMessage) Attributes() map[string]string {
	return m.message.Attributes
}

// Body of message, as unformatted bytes
func (m *realMessage) Body() []byte {
	return m.message.Data
}

//ID is a unique message identifier to identify messages being sent more than once
func (m *realMessage) ID() string {
	return m.message.ID
}

func (m *realMessage) Ack() {
	m.message.Ack()
}

// Message describes the behaviors of a pubsub message.
type Message interface {
	Attributes() map[string]string
	Body() []byte
	ID() string
	Ack()
}

// Receive pulls messages from a subsription sub until it gets an error or it is closed by the context or the done channel
//  All pulled messages are put on the messages channel msgs, and any error is placed on the channel errs.
//  Receive is never a blocking call.
func Receive(ctx context.Context, sub *pubsub.Subscription, msgs chan<- Message, errs chan<- error, done <-chan interface{}) {
	cctx, cancel := context.WithCancel(ctx)
	go func() {
		<-done
		cancel()
	}()
	handler := func(c context.Context, m *pubsub.Message) {
		select {
		case <-done:
		case <-c.Done():
		case msgs <- &realMessage{message: m}:
		}
	}
	go func() {
		errs <- sub.Receive(cctx, handler)
		close(msgs)
		close(errs)
	}()
}
