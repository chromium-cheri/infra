// Copyright 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cloudtail

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"golang.org/x/net/context"

	"github.com/luci/luci-go/common/clock"
	"github.com/luci/luci-go/common/clock/testclock"
	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/tsmon"

	. "github.com/smartystreets/goconvey/convey"
)

func TestPushBuffer(t *testing.T) {
	Convey("Noop run", t, func() {
		ctx := testContext()
		buf := NewPushBuffer(PushBufferOptions{})
		buf.Start(ctx)
		So(buf.Stop(ctx), ShouldBeNil)
	})

	Convey("Send one, then stop", t, func() {
		ctx := testContext()
		client := &fakeClient{}
		buf := NewPushBuffer(PushBufferOptions{Client: client})
		buf.Start(ctx)
		buf.Send(ctx, Entry{})
		So(buf.Stop(ctx), ShouldBeNil)
		So(len(client.getCalls()), ShouldEqual, 1)
	})

	Convey("Send a big chunk to trigger immediate flush, then stop.", t, func() {
		ctx := testContext()
		cl := clock.Get(ctx).(testclock.TestClock)
		client := &fakeClient{ch: make(chan pushEntriesCall)}
		buf := NewPushBuffer(PushBufferOptions{
			Client:         client,
			FlushThreshold: 2,
		})
		buf.Start(ctx)
		for i := 0; i < 4; i++ {
			buf.Send(ctx, Entry{})
		}
		select {
		case <-client.ch:
		case <-time.After(5 * time.Second): // use real clock to detect stuck queue
			t.Fatalf("Timeout while waiting for a flush")
		}
		cl.Add(time.Second)
		So(buf.Stop(ctx), ShouldBeNil)
		So(len(client.getCalls()), ShouldEqual, 1)
		So(client.getCalls()[0].ts, ShouldResemble, testclock.TestRecentTimeUTC) // i.e. before Stop
	})

	Convey("Send a bunch of entries, wait for flush", t, func() {
		ctx := testContext()
		cl := clock.Get(ctx).(testclock.TestClock)
		client := &fakeClient{ch: make(chan pushEntriesCall)}
		buf := NewPushBuffer(PushBufferOptions{Client: client})
		buf.Start(ctx)
		buf.Send(ctx, Entry{})
		cl.Add(time.Second)
		buf.Send(ctx, Entry{})

		// Spin time until flush is called.
		done := false
		for !done {
			select {
			case <-client.ch:
				done = true
			default:
				cl.Add(time.Second)
			}
		}

		So(buf.Stop(ctx), ShouldBeNil)
		So(len(client.getCalls()), ShouldEqual, 1)
	})

	Convey("Send some entries that should be merged into one", t, func() {
		ctx := testContext()
		client := &fakeClient{}
		buf := NewPushBuffer(PushBufferOptions{Client: client})
		buf.Start(ctx)
		buf.Send(ctx, Entry{TextPayload: "a", ParsedBy: NullParser()})
		buf.Send(ctx, Entry{TextPayload: "b"})
		So(buf.Stop(ctx), ShouldBeNil)
		So(len(client.getCalls()), ShouldEqual, 1)
		So(client.getEntries()[0].TextPayload, ShouldEqual, "a\nb")
	})

	Convey("With mocked timer", t, func() {
		ctx := testContext()
		cl := clock.Get(ctx).(testclock.TestClock)
		cl.SetTimerCallback(func(d time.Duration, t clock.Timer) {
			if testclock.HasTags(t, "retry-timer") {
				cl.Add(d)
			}
		})

		Convey("Retry works", func() {
			client := &fakeClient{transientErrors: 4}
			buf := NewPushBuffer(PushBufferOptions{
				Client:          client,
				MaxPushAttempts: 10,
				PushRetryDelay:  500 * time.Millisecond,
			})
			buf.Start(ctx)
			buf.Send(ctx, Entry{})
			So(buf.Stop(ctx), ShouldBeNil)
			So(len(client.getCalls()), ShouldEqual, 5) // 4 failures, 1 success
		})

		Convey("Gives up retrying after N attempts", func() {
			client := &fakeClient{transientErrors: 10000}
			buf := NewPushBuffer(PushBufferOptions{
				Client:          client,
				MaxPushAttempts: 5,
				PushRetryDelay:  500 * time.Millisecond,
			})
			buf.Start(ctx)
			buf.Send(ctx, Entry{})
			So(buf.Stop(ctx), ShouldNotBeNil)
			So(len(client.calls), ShouldEqual, 5)
		})

		Convey("Gives up retrying on fatal errors", func() {
			client := &fakeClient{transientErrors: 5, fatalErrors: 1}
			buf := NewPushBuffer(PushBufferOptions{
				Client:          client,
				MaxPushAttempts: 500,
				PushRetryDelay:  500 * time.Millisecond,
			})
			buf.Start(ctx)
			buf.Send(ctx, Entry{})
			So(buf.Stop(ctx), ShouldNotBeNil)
			So(len(client.calls), ShouldEqual, 6)
		})

		Convey("Stop timeout works", func() {
			client := &fakeClient{transientErrors: 100000000}
			buf := NewPushBuffer(PushBufferOptions{
				Client:          client,
				MaxPushAttempts: 100000000,
				PushRetryDelay:  100 * time.Millisecond,
			})
			buf.Start(ctx)
			buf.Send(ctx, Entry{})

			withDeadline, _ := clock.WithTimeout(ctx, 20*time.Second)
			So(buf.Stop(withDeadline), ShouldNotBeNil)
			So(len(client.calls), ShouldBeLessThan, 100) // gives up fast enough
		})
	})
}

func testContext() context.Context {
	ctx := context.Background()
	ctx, _ = testclock.UseTime(ctx, testclock.TestRecentTimeUTC)
	ctx, _ = tsmon.WithDummyInMemory(ctx)
	return ctx
}

type pushEntriesCall struct {
	ts      time.Time
	entries []Entry
}

type fakeClient struct {
	lock            sync.Mutex
	calls           []pushEntriesCall
	ch              chan pushEntriesCall
	transientErrors int
	fatalErrors     int
}

func (c *fakeClient) PushEntries(ctx context.Context, entries []*Entry) error {
	c.lock.Lock()
	defer c.lock.Unlock()
	cpy := make([]Entry, len(entries))
	for i, e := range entries {
		cpy[i] = *e
	}
	call := pushEntriesCall{entries: cpy}
	call.ts = clock.Now(ctx)
	c.calls = append(c.calls, call)
	if c.ch != nil {
		c.ch <- call
	}
	if c.transientErrors > 0 {
		c.transientErrors--
		return errors.WrapTransient(fmt.Errorf("transient error"))
	}
	if c.fatalErrors > 0 {
		c.fatalErrors--
		return fmt.Errorf("fatal error")
	}
	return nil
}

func (c *fakeClient) getCalls() []pushEntriesCall {
	c.lock.Lock()
	defer c.lock.Unlock()
	return c.calls
}

func (c *fakeClient) getEntries() []Entry {
	c.lock.Lock()
	defer c.lock.Unlock()
	out := []Entry{}
	for _, call := range c.calls {
		out = append(out, call.entries...)
	}
	return out
}
