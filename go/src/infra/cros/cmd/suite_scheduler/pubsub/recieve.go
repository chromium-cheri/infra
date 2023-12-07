// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package pubsub wraps all the pubsub API interactions that will be required by SuiteScheduler.
package pubsub

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"cloud.google.com/go/pubsub"
)

const (
	// MaxIdleTime is the maximum amount of time we will let the Pub/Sub receive
	// client sit idle.
	MaxIdleTime = 3 * time.Second

	// loopDuration = 100 * time.Millisecond
	loopDuration = 500 * time.Millisecond
)

var (
	stderr = log.New(os.Stderr, "", log.Default().Flags())
)

// ReceiveClient defines the minimum requires that this project will need of a
// Pub/Sub API.
type ReceiveClient interface {
	initClient(projectID string) error
	initSubscription(subscriptionID string) error
	ingestMessage(ctx context.Context, msg *pubsub.Message)
	PullMessages() ([]*pubsub.Message, error)
	AckMessages(messages []*pubsub.Message)
	NackMessages(messages []*pubsub.Message)
}

// ReceiveTimer defines an interface with for an auto-decrementing timer.
type ReceiveTimer interface {
	Start(parentCtxCancel context.CancelFunc)
	Refresh()
	Decrement(duration time.Duration)
	checkMillisecondsLeft() int64
}

// Timer implements the ReceiveTimer interface with thread-safe functionality.
type Timer struct {
	mutex            sync.Mutex
	maxSeconds       time.Duration
	millisecondsLeft int64
}

// checkMillisecondsLeft returns the amount of milliseconds left in a thread-safe manner.
func (t *Timer) checkMillisecondsLeft() int64 {
	t.mutex.Lock()
	retMilliseconds := t.millisecondsLeft
	t.mutex.Unlock()

	return retMilliseconds
}

// Start is a busy loop that will auto decrement the timer and call the provided
// cancel function when it has fully expired.
func (t *Timer) Start(parentCtxCancel context.CancelFunc) {
	lastTick := time.Now()

	for {
		timeSince := time.Since(lastTick)
		t.Decrement(time.Duration(timeSince))
		lastTick = time.Now()

		if t.checkMillisecondsLeft() < 0 {
			// Cancel the parent context controlling this timer.
			parentCtxCancel()
			stderr.Println("Cancelled the context")
			return
		}
		stderr.Println("Sleeping")
		time.Sleep(loopDuration)
		stderr.Println("Waking up")
	}
}

// Decrement is a thread-safe function to reduce the amount of time left in the
// timer.
func (t *Timer) Decrement(duration time.Duration) {
	t.mutex.Lock()
	t.millisecondsLeft = t.millisecondsLeft - duration.Milliseconds()
	t.mutex.Unlock()
}

// Refresh sets the timer to the maximum amount of allotted time.
func (t *Timer) Refresh() {
	t.mutex.Lock()
	t.millisecondsLeft = t.maxSeconds.Milliseconds()
	t.mutex.Unlock()
}

// InitTimer returns a waiting Timer set to the maximum amount of milliseconds
// provided.
func InitTimer(maxSeconds time.Duration) *Timer {
	t := &Timer{
		mutex:      sync.Mutex{},
		maxSeconds: maxSeconds,
	}

	// Set the time left using a thread-safe function.
	t.Refresh()

	return t
}

// ReceiveWithTimer implements the ReceiveClient interface with an
// auto-decrementing timer to cap idle time.
//
// NOTE: An idle timer is being implemented because the build reporting Pub/Sub
// feed is not a high QPS service so once we flush the channel, we do not expect
// more to arrive within the next hour. If any unexpectedly arrive after the
// receive is closed then they will be picked up in the next run.
type ReceiveWithTimer struct {
	ctx           context.Context
	cancel        context.CancelFunc
	client        *pubsub.Client
	subscription  *pubsub.Subscription
	messages      chan *pubsub.Message
	handleMessage func(*pubsub.Message) error
	idleTimer     ReceiveTimer
}

// InitReceiveClient returns a newly created Pub/Sub Client interface.
// TODO(juahurta): Pass in a build handing function that can be run
// asynchronously.
func InitReceiveClientWithTimer(ctx context.Context, projectID, subscriptionID string, handleMessage func(*pubsub.Message) error) (ReceiveClient, error) {
	psClient := &ReceiveWithTimer{
		messages:      make(chan *pubsub.Message),
		handleMessage: handleMessage,
	}

	psClient.ctx, psClient.cancel = context.WithCancel(ctx)

	err := psClient.initClient(projectID)
	if err != nil {
		return nil, err
	}

	err = psClient.initSubscription(subscriptionID)
	if err != nil {
		return nil, err
	}

	psClient.idleTimer = InitTimer(MaxIdleTime)

	return psClient, nil
}

// initClient creates the client interface for the current Pub/Sub Client.
func (r *ReceiveWithTimer) initClient(projectID string) error {
	if r.client != nil {
		return fmt.Errorf("client is already initialized")
	}

	var err error
	r.client, err = pubsub.NewClient(r.ctx, projectID)
	if err != nil {
		return err
	}
	return nil
}

// initSubscription creates the client interface for the current Pub/Sub Client.
func (r *ReceiveWithTimer) initSubscription(subscriptionID string) error {
	if r.subscription != nil {
		return fmt.Errorf("subscription is already initialized")
	}

	rSettings := pubsub.ReceiveSettings{
		MaxOutstandingMessages: 10000,
	}

	r.subscription = r.client.Subscription(subscriptionID)
	r.subscription.ReceiveSettings = rSettings

	return nil
}

// ingestMessage places all messages into a channel buffer where they will wait
// to be processed.
func (r *ReceiveWithTimer) ingestMessage(ctx context.Context, msg *pubsub.Message) {

	// fmt.Println("Refreshing")
	// r.messages <- msg

	r.handleMessage(msg)

	// msg.Nack()
	// Refresh the internal idle timer.
	// r.idleTimer.Refresh()
}

// PullMessages does a streaming pull of all messages in the release pubsub
// feed.
func (r *ReceiveWithTimer) PullMessages() ([]*pubsub.Message, error) {
	// Begin the timer. When it expires it'll cancel the Receive client's
	// context ending the blocking receive.
	go r.idleTimer.Start(r.cancel)

	// Blocking pull all messages in the feed.
	err := r.subscription.Receive(r.ctx, r.ingestMessage)
	stderr.Println("Done receiving")
	if err != nil {
		return nil, err
	}

	if len(r.messages) <= 0 {
		stderr.Println("No messages")
		return nil, nil
	}
	stderr.Println("Reading Messages")

	// Flush the channel to gather all messages to be processed.
	messages := []*pubsub.Message{}

	for msg := range r.messages {
		messages = append(messages, msg)
	}

	return messages, nil
}

// AckMessages acknowledges all given messages.
func (r *ReceiveWithTimer) AckMessages(messages []*pubsub.Message) {
	for _, msg := range messages {
		msg.Ack()
	}
}

// NackMessages marks all messages as having failed so they can be re-ingested.
func (r *ReceiveWithTimer) NackMessages(messages []*pubsub.Message) {
	for _, msg := range messages {
		msg.Nack()
	}
}
