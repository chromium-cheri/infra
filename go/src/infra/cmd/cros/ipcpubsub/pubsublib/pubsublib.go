// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// pubsublib specifies an interface around pubsub.Message for testing purposes, implements
//  a wrapper type which implements that interface, and defines a readToChannel function which
//  transmits pubsub messages to a channel where they can be subscribed to in a data-hiding way

package pubsublib

import (
	"context"

	"cloud.google.com/go/pubsub"
	"go.chromium.org/luci/common/errors"
)

// Message describes the behaviors of a pubsub message.
type Message interface {
	Attributes() map[string]string
	Body() []byte
	ID() string
	Ack()
}

// Receiver is an interface wrapping pubsub.Subscription's Receive method
type Receiver interface {
	Receive(context.Context, func(context.Context, *pubsub.Message)) error
}

var _ Receiver = &pubsub.Subscription{}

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

//ID is a unique message identifier to identify messages sent more than once
func (m *realMessage) ID() string {
	return m.message.ID
}

func (m *realMessage) Ack() {
	m.message.Ack()
}

// MessageOrError is a wrapper type for channels which need to transmit both messages and errors
type MessageOrError struct {
	Message Message
	Error   error
}

// readToChannel pulls messages from a subscription sub until it gets an error or its context is closed
//  It returns the channel for messages and/or errors and is never a blocking call.
func readToChannel(ctx context.Context, sub Receiver) <-chan MessageOrError {
	ch := make(chan MessageOrError)

	handler := func(c context.Context, m *pubsub.Message) {
		select {
		case <-c.Done():
		case ch <- MessageOrError{Message: &realMessage{message: m}}:
		}
	}
	go func() {
		err := sub.Receive(ctx, handler)
		if err != nil {
			ch <- MessageOrError{Error: err}
		}
		close(ch)
	}()
	return ch
}

// subscribe pulls messageCount messages from the message stream msgs, returning each of them as unformatted bytes
func subscribe(ctx context.Context, ch <-chan MessageOrError, messageCount int, filter map[string]string) ([][]byte, error) {
	storedMessages := map[string]Message{}

	for {
		select {
		case <-ctx.Done():
			return nil, errors.New("subscribe ended without sufficient messages")
		case moe := <-ch:
			if moe.Error != nil {
				return nil, moe.Error
			}
			if moe.Message == nil {
				return nil, errors.New("malformed item on MessageOrError channel")
			}
			m := moe.Message
			if !matchesFilter(filter, m) {
				m.Ack()
				continue
			}
			storedMessages[m.ID()] = m
			m.Ack()
			if len(storedMessages) >= messageCount {
				return extractBodiesFromMap(storedMessages), nil
			}
		}
	}
}

// PubsubSubscribe pulls messages from a Cloud Pub/Sub subscription.
func PubsubSubscribe(ctx context.Context, subscription *pubsub.Subscription, msgCount int, filter map[string]string) ([][]byte, error) {
	// Test coverage for PubsubSubscribe is all in the form of tests for the two principal components, since the body of PubsubSubscribe is minimal
	cctx, cancel := context.WithCancel(ctx)
	defer cancel()
	ch := readToChannel(cctx, subscription)
	received, err := subscribe(cctx, ch, msgCount, filter)
	if err != nil {
		return nil, err
	}
	return received, nil
}

func matchesFilter(f map[string]string, m Message) bool {
	a := m.Attributes()
	if len(f) == 0 {
		return true
	}
	if len(a) == 0 {
		return false
	}
	for k, v := range f {
		if a[k] != v {
			return false
		}
	}
	return true
}

func extractBodiesFromMap(m map[string]Message) [][]byte {
	lst := make([][]byte, 0, len(m))
	for _, v := range m {
		lst = append(lst, v.Body())
	}
	return lst
}
