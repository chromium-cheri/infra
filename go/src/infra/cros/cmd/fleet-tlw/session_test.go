// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"infra/cros/fleet/access"
)

// TestSessionServer does a basic test of the session RPCs by using
// them how a simple client might.
func TestSessionServer(t *testing.T) {
	t.Parallel()
	limit := 10 * time.Second
	if deadline, ok := t.Deadline(); ok {
		if newLim := deadline.Sub(time.Now()); newLim < limit {
			limit = newLim
		}
	}
	ctx, cf := context.WithTimeout(context.Background(), limit)
	t.Cleanup(cf)

	s := newSessionServer()
	expire := tsAfter(time.Minute)

	got, err := s.CreateSession(ctx, &access.CreateSessionRequest{
		Session: &access.Session{
			ExpirationTime: expire,
		},
	})
	if err != nil {
		t.Fatalf("failed to create session: %s", err)
	}
	t.Run("check created session", func(t *testing.T) {
		want := proto.Clone(got).(*access.Session)
		want.ExpirationTime = expire
		if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
			t.Errorf("session mismatch (-want +got):\n%s", diff)
		}
	})
	name := got.GetName()
	expire = tsAfter(2 * time.Minute)
	mask, err := fieldmaskpb.New((*access.Session)(nil), "expiration_time")
	if err != nil {
		t.Fatalf("failed to make mask: %s", err)
	}
	got, err = s.UpdateSession(ctx, &access.UpdateSessionRequest{
		Session: &access.Session{
			Name:           name,
			ExpirationTime: expire,
		},
		UpdateMask: mask,
	})
	if err != nil {
		t.Fatalf("failed to update session: %s", err)
	}
	t.Run("check updated session", func(t *testing.T) {
		want := proto.Clone(got).(*access.Session)
		want.ExpirationTime = expire
		if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
			t.Errorf("session mismatch (-want +got):\n%s", diff)
		}
	})
	_, err = s.DeleteSession(ctx, &access.DeleteSessionRequest{
		Name: name,
	})
	if err != nil {
		t.Fatalf("failed to delete session: %s", err)
	}
}

// tsAfter returns a proto timestamp some time from now.
// This is a test helper.
func tsAfter(d time.Duration) *timestamppb.Timestamp {
	return timestamppb.New(time.Now().Add(time.Minute))
}
