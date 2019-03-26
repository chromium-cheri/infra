// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package model

import (
	"context"
	"testing"
	"time"

	"github.com/golang/protobuf/ptypes/duration"
	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/gae/impl/memory"
	"go.chromium.org/gae/service/datastore"

	"infra/appengine/arquebus/app/config"
)

func createConfig(id string) *config.Assigner {
	// A sample assigner config
	return &config.Assigner{
		Id:        id,
		Owners:    []string{"foo@google.com"},
		Rotations: []string{"oncall1@google.com"},
		Interval:  &duration.Duration{Seconds: 60},
		IssueQuery: &config.IssueQuery{
			Q:            "-has:owner Ops-Alerts=test",
			ProjectNames: []string{"chromium"},
		},
	}
}

func saveAndGet(c context.Context, cfg *config.Assigner, rev string) []*Assigner {
	var cfgs []*config.Assigner
	if cfg != nil {
		cfgs = append(cfgs, cfg)
	}
	err := UpdateAssigners(c, cfgs, rev)
	So(err, ShouldBeNil)
	datastore.GetTestable(c).CatchupIndexes()

	aes, err := GetAllAssigners(c)
	So(err, ShouldBeNil)
	return aes
}

func TestUpdateAssigners(t *testing.T) {
	t.Parallel()

	Convey("UpdatedAssigner", t, func() {
		c := memory.Use(context.Background())
		rev1, rev2, rev3 := "abc", "def", "ghi"

		// Ensure empty now.
		datastore.GetTestable(c).CatchupIndexes()
		aes, err := GetAllAssigners(c)
		So(err, ShouldBeNil)
		So(len(aes), ShouldEqual, 0)

		Convey("Creates a new Assigner", func() {
			aes := saveAndGet(c, createConfig("test-a"), rev1)
			So(len(aes), ShouldEqual, 1)
			So(aes[0].ID, ShouldEqual, "test-a")
		})

		Convey("Updates an existing Assigner", func() {
			aes := saveAndGet(c, createConfig("test-a"), rev1)
			So(len(aes), ShouldEqual, 1)
			So(aes[0].ID, ShouldEqual, "test-a")

			// increase the interval just to check the Assigner
			// has been updated or not.
			cfg := createConfig("test-a")
			original := cfg.Interval.Seconds
			cfg.Interval.Seconds = original + 1
			changed := time.Duration(original+1) * time.Second

			Convey("With a new revision", func() {
				aes := saveAndGet(c, cfg, rev2)
				So(len(aes), ShouldEqual, 1)
				So(aes[0].Interval, ShouldEqual, changed)
			})

			Convey("With the same new revision", func() {
				aes := saveAndGet(c, cfg, rev1)
				So(len(aes), ShouldEqual, 1)
				du := time.Duration(original) * time.Second
				So(aes[0].Interval, ShouldEqual, du)
			})
		})

		Convey("Marks as removed if config removed", func() {
			// create
			id := "test-a"
			cfg := createConfig(id)
			aes := saveAndGet(c, cfg, rev1)
			So(aes[0].ID, ShouldEqual, id)
			So(aes[0].Status, ShouldEqual, AssignerStatus_RUNNING)

			// remove
			aes = saveAndGet(c, nil, rev2)
			So(aes[0].ID, ShouldEqual, id)
			So(aes[0].Status, ShouldEqual, AssignerStatus_REMOVED)

			// put it back
			aes = saveAndGet(c, cfg, rev3)
			So(aes[0].ID, ShouldEqual, id)
			So(aes[0].Status, ShouldEqual, AssignerStatus_RUNNING)
		})
	})
}

func TestGetLiveAssigners(t *testing.T) {
	t.Parallel()

	Convey("GetLiveAssigners", t, func() {
		c := memory.Use(context.Background())
		rev1, rev2 := "abc", "def"

		// Ensure empty now.
		datastore.GetTestable(c).CatchupIndexes()
		aes, err := GetAllAssigners(c)
		So(err, ShouldBeNil)
		So(len(aes), ShouldEqual, 0)

		Convey("Doesn't return assigners marked as removed", func() {
			// create
			id := "test-a"
			cfg := createConfig(id)
			aes := saveAndGet(c, cfg, rev1)
			So(aes[0].ID, ShouldEqual, id)
			So(aes[0].Status, ShouldEqual, AssignerStatus_RUNNING)

			// remove
			aes = saveAndGet(c, nil, rev2)
			So(aes[0].ID, ShouldEqual, id)
			So(aes[0].Status, ShouldEqual, AssignerStatus_REMOVED)

			var err error
			aes, err = GetLiveAssigners(c)
			So(err, ShouldBeNil)
			So(len(aes), ShouldEqual, 0)
		})
	})
}
