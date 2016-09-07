// Copyright 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cloudtail

import (
	"time"

	"golang.org/x/net/context"

	"github.com/luci/luci-go/common/clock"
	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/logging"
)

// Default config for PushBuffer if none is provided.
const (
	DefaultFlushThreshold  = 1000
	DefaultFlushTimeout    = 5 * time.Second
	DefaultMaxPushAttempts = 5
	DefaultPushRetryDelay  = 1 * time.Second
)

// PushBufferOptions defines configuration for a new PushBuffer instance.
type PushBufferOptions struct {
	// Client is configured client to use to push messages.
	//
	// Required.
	Client Client

	// FlushThreshold defines how many pending messages trigger a flush.
	FlushThreshold int

	// FlushTimeout is maximum time an entry is kept in buffer before it is sent.
	FlushTimeout time.Duration

	// MaxPushAttempts is how many times to push entries when retrying errors.
	MaxPushAttempts int

	// PushRetryDelay is how long to wait before retrying a failed push.
	//
	// Will be doubled on each failed retry attempt.
	PushRetryDelay time.Duration
}

// PushBuffer batches log entries together before pushing them to the client.
//
// It accumulates entries in a buffer and flushes them when the buffer is full
// (see FlushThreshold option) or when the first pushed entry is sufficiently
// old (see FlushTimeout option).
type PushBuffer interface {
	// Start starts an internal goroutine that periodically flushes entries.
	//
	// The goroutine uses the given context for creating timers and for flushes.
	// If this context is canceled, all incoming entries are dropped. Instead use
	// Stop to shutdown gracefully.
	Start(ctx context.Context)

	// Send appends entries to the buffer of pending entries and flushes them if
	// the buffer becomes full.
	//
	// It can block, waiting for pending data to be sent. Unblocks (and drops
	// the entries) if the context is canceled.
	//
	// Since flushes may happen asynchronously, doesn't return an error. Instead
	// a failed flush attempt will be logged and the error will eventually be
	// returned by Stop().
	Send(ctx context.Context, e []Entry)

	// Stop waits for all entries to be sent and stops the flush timer.
	//
	// Aborts ASAP when the passed context is canceled. Returns an error if any of
	// pending data wasn't successfully.
	Stop(ctx context.Context) error
}

// NewPushBuffer returns PushBuffer that's ready to accept log entries.
func NewPushBuffer(opts PushBufferOptions) PushBuffer {
	if opts.FlushThreshold == 0 {
		opts.FlushThreshold = DefaultFlushThreshold
	}
	if opts.FlushTimeout == 0 {
		opts.FlushTimeout = DefaultFlushTimeout
	}
	if opts.MaxPushAttempts == 0 {
		opts.MaxPushAttempts = DefaultMaxPushAttempts
	}
	if opts.PushRetryDelay == 0 {
		opts.PushRetryDelay = DefaultPushRetryDelay
	}
	return &pushBufferImpl{PushBufferOptions: opts}
}

////////////////////////////////////////////////////////////////////////////////

type pushBufferImpl struct {
	PushBufferOptions

	// Used from main goroutine and internal goroutine.
	input  chan []Entry
	output chan error

	// Used from internal goroutine only.
	pending  []Entry       // all unacknowledged entries
	lastErr  error         // non nil if some flush failed, set in 'flush'
	timer    clock.Timer   // flush timeout timer, gets reset in 'flush'
	timerSet bool          // true if timer was Reset and hasn't fired yet
	stopCh   chan struct{} // signals that retry loop should die
}

func (b *pushBufferImpl) Start(ctx context.Context) {
	if b.input != nil {
		panic("Start was already called")
	}
	b.input = make(chan []Entry)
	b.output = make(chan error)
	b.timer = clock.NewTimer(clock.Tag(ctx, "flush-timer"))
	b.stopCh = make(chan struct{})
	go b.loop(ctx)
}

func (b *pushBufferImpl) Send(ctx context.Context, e []Entry) {
	if b.input == nil {
		panic("Start wasn't called yet")
	}
	if len(e) != 0 {
		select {
		case b.input <- append([]Entry(nil), e...):
		case <-ctx.Done():
			b.logDrop(ctx, e, ctx.Err())
		}
	}
}

func (b *pushBufferImpl) Stop(ctx context.Context) error {
	close(b.input) // panics if already closed
	go func() {
		select {
		case <-ctx.Done(): // halt the flush on context cancellation
		case <-b.output: // don't leak this goroutine on successful flush
		}
		close(b.stopCh)
	}()
	return <-b.output
}

////////////////////////////////////////////////////////////////////////////////

// logDrop logs how many entries were dropped.
//
// May be called from multiple goroutines.
func (b *pushBufferImpl) logDrop(ctx context.Context, e []Entry, err error) {
	// TODO(vadimsh): Report to the monitoring.
	if len(e) != 0 {
		logging.Errorf(ctx, "dropping %d log entries - %s", len(e), err)
	}
}

// loop runs internal flush loop as a separate goroutine.
func (b *pushBufferImpl) loop(ctx context.Context) {
	defer func() {
		b.logDrop(ctx, b.pending, errors.New("exiting"))
		b.output <- b.lastErr
		close(b.output)
	}()

outer:
	for {
		select {
		case chunk, alive := <-b.input:
			if !alive {
				break outer
			}
			if len(chunk) != 0 {
				b.pending = append(b.pending, chunk...)
				if len(b.pending) >= b.FlushThreshold {
					b.flush(ctx) // drops them if the context is already canceled
				}
				// Have pending data? Make sure it's flushed by timeout.
				if len(b.pending) > 0 && !b.timerSet {
					b.timer.Reset(b.FlushTimeout)
					b.timerSet = true
				}
			}
		case <-b.timer.GetC():
			b.flush(ctx)
		}
	}

	// The final flush.
	b.flush(ctx)
}

// mergeEntries uses parser's MergeLogLine to combine a bunch of sequential
// log entries into one, if appropriate.
//
// Mutates b.pending in place.
func (b *pushBufferImpl) mergeEntries() {
	merged := make([]Entry, 0, len(b.pending))

	for i, e := range b.pending {
		// Always skip the first one - there's nothing to merge it into.
		if i == 0 {
			merged = append(merged, e)
			continue
		}

		last := &merged[len(merged)-1]

		// This literally means: if 'e' wasn't recognized by a parser, but 'last'
		// was, try to merge 'e' into 'last'. Otherwise keep 'e' as a standalone
		// entry.
		if e.ParsedBy == nil && last.ParsedBy != nil && last.ParsedBy.MergeLogLine(e.TextPayload, last) {
			continue
		} else {
			merged = append(merged, e)
		}
	}

	b.pending = merged
}

// flush sends all buffered entries and stops the flush timeout timer.
func (b *pushBufferImpl) flush(ctx context.Context) {
	// The flush timer will be restarted next time we have an item in the buffer.
	if b.timerSet {
		b.timer.Stop()
		b.timerSet = false
	}
	if len(b.pending) == 0 {
		return
	}

	b.mergeEntries()
	logging.Debugf(ctx, "flushing %d entries...", len(b.pending))

	// Don't even try to flush if the context is canceled already.
	if err := ctx.Err(); err != nil {
		b.lastErr = err
		b.logDrop(ctx, b.pending, b.lastErr)
		b.pending = nil
		return
	}

	// Give up trying to flush as soon as b.stopCh is closed.
	ctx, cancel := context.WithCancel(ctx)
	go func() {
		select {
		case <-b.stopCh:
			cancel()
		case <-ctx.Done():
		}
	}()
	defer cancel() // to terminate 'go func()' above

	// Push all that we have. This respects context deadline and cancellation.
	if err := b.pushWithRetries(ctx, b.pending); err != nil {
		b.lastErr = err
		b.logDrop(ctx, b.pending, b.lastErr)
	}
	b.pending = nil
}

// pushWithRetries sends messages through the client.
//
// It retries on errors at most MaxPushAttempts number of times or before the
// context is canceled.
func (b *pushBufferImpl) pushWithRetries(ctx context.Context, entries []Entry) error {
	attempt := 0
	delay := b.PushRetryDelay
	for {
		attempt++
		err := b.Client.PushEntries(ctx, entries)
		switch {
		case err == nil:
			return nil
		case ctx.Err() != nil:
			return ctx.Err()
		case attempt >= b.MaxPushAttempts || !errors.IsTransient(err):
			return err
		}
		logging.Warningf(ctx, "failed to send %d entries (%s), retrying in %s...", len(entries), err, delay)
		select {
		case res := <-clock.After(clock.Tag(ctx, "retry-timer"), delay):
			if res.Err != nil {
				return res.Err // the context was canceled
			}
			delay *= 2
		}
	}
}
