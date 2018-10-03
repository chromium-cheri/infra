// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package handlers

import (
	"infra/appengine/rotang"
	"infra/appengine/rotang/pkg/algo"
	"infra/appengine/rotang/pkg/calendar"
	"infra/appengine/rotang/pkg/datastore"
	"testing"

	"golang.org/x/net/context"
)

func testSetup(t *testing.T) *State {
	t.Helper()
	// Sort out the generators.
	gs := algo.New()
	gs.Register(algo.NewLegacy())
	gs.Register(algo.NewFair())
	gs.Register(algo.NewRandomGen())

	fake := &fakeCal{}

	opts := Options{
		URL:         "http://localhost:8080",
		Generators:  gs,
		Calendar:    fake,
		MailSender:  &testableMail{},
		MailAddress: "admin@example.com",
		ProdENV:     "production",
	}
	setupStoreHandlers(&opts, datastore.New)
	h, err := New(&opts)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	return h
}

func TestNew(t *testing.T) {

	tests := []struct {
		name string
		fail bool
		opts *Options
	}{{
		name: "Success",
		opts: &Options{
			URL:        "http://localhost:8080",
			ProdENV:    "production",
			Generators: &algo.Generators{},
			MemberStore: func(ctx context.Context) rotang.MemberStorer {
				return datastore.New(ctx)
			},
			ShiftStore: func(ctx context.Context) rotang.ShiftStorer {
				return datastore.New(ctx)
			},
			ConfigStore: func(ctx context.Context) rotang.ConfigStorer {
				return datastore.New(ctx)
			},
			Calendar: &calendar.Calendar{},
		},
	}, {
		name: "Options nil",
		fail: true,
	}, {
		name: "URL empty",
		fail: true,
		opts: &Options{
			Generators: &algo.Generators{},
			ProdENV:    "production",
			MemberStore: func(ctx context.Context) rotang.MemberStorer {
				return datastore.New(ctx)
			},
			ShiftStore: func(ctx context.Context) rotang.ShiftStorer {
				return datastore.New(ctx)
			},
			ConfigStore: func(ctx context.Context) rotang.ConfigStorer {
				return datastore.New(ctx)
			},
			Calendar: &calendar.Calendar{},
		},
	}, {
		name: "Generators Empty",
		fail: true,
		opts: &Options{
			URL:     "http://localhost:8080",
			ProdENV: "production",
			MemberStore: func(ctx context.Context) rotang.MemberStorer {
				return datastore.New(ctx)
			},
			ShiftStore: func(ctx context.Context) rotang.ShiftStorer {
				return datastore.New(ctx)
			},
			ConfigStore: func(ctx context.Context) rotang.ConfigStorer {
				return datastore.New(ctx)
			},
			Calendar: &calendar.Calendar{},
		},
	}, {
		name: "Store empty",
		fail: true,
		opts: &Options{
			URL:        "http://localhost:8080",
			ProdENV:    "production",
			Generators: &algo.Generators{},
			Calendar:   &calendar.Calendar{},
			ConfigStore: func(ctx context.Context) rotang.ConfigStorer {
				return datastore.New(ctx)
			},
		},
	}, {
		name: "No Calendar",
		fail: true,
		opts: &Options{
			URL:        "http://localhost:8080",
			ProdENV:    "production",
			Generators: &algo.Generators{},
			MemberStore: func(ctx context.Context) rotang.MemberStorer {
				return datastore.New(ctx)
			},
			ShiftStore: func(ctx context.Context) rotang.ShiftStorer {
				return datastore.New(ctx)
			},
			ConfigStore: func(ctx context.Context) rotang.ConfigStorer {
				return datastore.New(ctx)
			},
		},
	}, {
		name: "No ProdENV",
		fail: true,
		opts: &Options{
			URL:        "http://localhost:8080",
			Generators: &algo.Generators{},
			MemberStore: func(ctx context.Context) rotang.MemberStorer {
				return datastore.New(ctx)
			},
			ShiftStore: func(ctx context.Context) rotang.ShiftStorer {
				return datastore.New(ctx)
			},
			ConfigStore: func(ctx context.Context) rotang.ConfigStorer {
				return datastore.New(ctx)
			},
			Calendar: &calendar.Calendar{},
		},
	}}

	for _, tst := range tests {
		_, err := New(tst.opts)
		if got, want := (err != nil), tst.fail; got != want {
			t.Errorf("%s: New(_) = %t want: %t, err: %v", tst.name, got, want, err)
			continue
		}
	}
}
