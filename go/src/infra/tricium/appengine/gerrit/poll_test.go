// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gerrit

import (
	"testing"
	"time"

	ds "github.com/luci/gae/service/datastore"
	tq "github.com/luci/gae/service/taskqueue"
	. "github.com/smartystreets/goconvey/convey"

	gr "golang.org/x/build/gerrit"
	"golang.org/x/net/context"

	"infra/tricium/api/v1"
	"infra/tricium/appengine/common"
	trit "infra/tricium/appengine/common/testing"
	"infra/tricium/appengine/common/track"
)

const queryChangeLimit = 10

//mockPollRestAPI allows for modification of change state returned by QueryChanges.
type mockPollRestAPI struct {
	changes map[string][]gr.ChangeInfo
}

func (m *mockPollRestAPI) QueryChanges(c context.Context, host, project string, ts time.Time, offset int) ([]gr.ChangeInfo, bool, error) {
	if m.changes == nil {
		m.changes = make(map[string][]gr.ChangeInfo)
	}
	id := gerritProjectID(host, project)
	changes, _ := m.changes[id]
	/*
		if !ok {
			return nil, false, fmt.Errorf("unknown host/project: %s", id)
		}
	*/
	more := false
	if len(changes) > queryChangeLimit {
		m.changes[id] = changes[queryChangeLimit:] // move the tail of changes not returned to the front
		changes = changes[0:queryChangeLimit]      // return the first chunk of changes
		more = true
	} else {
		m.changes[id] = make([]gr.ChangeInfo, 0) // replace with empty slice
	}
	return changes, more, nil
}

func (*mockPollRestAPI) PostReviewMessage(c context.Context, host, change, revision, msg string) error {
	// not used by the poller
	return nil
}

func (*mockPollRestAPI) PostRobotComments(c context.Context, host, change, revision string, runID int64, comments []*track.Comment) error {
	// not used by the poller
	return nil
}

func (m *mockPollRestAPI) addChanges(host, project string, c []gr.ChangeInfo) {
	if m.changes == nil {
		m.changes = make(map[string][]gr.ChangeInfo)
	}
	id := gerritProjectID(host, project)
	changes, _ := m.changes[id]
	m.changes[id] = append(changes, c...)
}

type mockConfigProvider struct {
}

func (*mockConfigProvider) GetServiceConfig(c context.Context) (*tricium.ServiceConfig, error) {
	return &tricium.ServiceConfig{
		Projects: []*tricium.ProjectDetails{
			{
				Name: "playground",
				GerritDetails: &tricium.GerritDetails{
					Host:    "https://chromium-review.googlesource.com",
					Project: "project/tricium-gerrit",
				},
			},
			{
				Name: "infra",
				GerritDetails: &tricium.GerritDetails{
					Host:    "https://chromium-review.googlesource.com",
					Project: "infra/infra",
				},
			},
			{
				Name: "non-gerrit",
			},
		},
	}, nil
}
func (*mockConfigProvider) GetProjectConfig(c context.Context, p string) (*tricium.ProjectConfig, error) {
	// not used by the poller
	return nil, nil
}

func TestPoll(t *testing.T) {
	Convey("Test Environment", t, func() {
		tt := &trit.Testing{}
		ctx := tt.Context()

		api := &mockPollRestAPI{}
		cp := &mockConfigProvider{}
		sc, err := cp.GetServiceConfig(ctx)
		So(err, ShouldBeNil)

		// No changes in mock

		Convey("First poll (no changes)", func() {
			So(poll(ctx, api, cp), ShouldBeNil)

			Convey("Creates tracking entries", func() {
				for _, pd := range sc.Projects {
					gd := pd.GetGerritDetails()
					if gd != nil {
						p := &Project{ID: gerritProjectID(gd.Host, gd.Project)}
						So(ds.Get(ctx, p), ShouldBeNil)
					}
				}
			})

			Convey("Enqueues no analyze request", func() {
				So(len(tq.GetTestable(ctx).GetScheduledTasks()[common.AnalyzeQueue]), ShouldEqual, 0)
			})
		})

		Convey("Second poll (no changes)", func() {
			So(poll(ctx, api, cp), ShouldBeNil)

			// Store lastPoll timestamps from first poll
			lastPolls := make(map[string]time.Time)
			for _, pd := range sc.Projects {
				gd := pd.GetGerritDetails()
				if gd != nil {
					p := &Project{ID: gerritProjectID(gd.Host, gd.Project)}
					So(ds.Get(ctx, p), ShouldBeNil)
					lastPolls[p.ID] = p.LastPoll
				}
			}

			So(poll(ctx, api, cp), ShouldBeNil)

			Convey("Does not update timestamp of last poll", func() {
				for _, pd := range sc.Projects {
					gd := pd.GetGerritDetails()
					if gd != nil {
						p := &Project{ID: gerritProjectID(gd.Host, gd.Project)}
						So(ds.Get(ctx, p), ShouldBeNil)
						t, _ := lastPolls[p.ID]
						So(t.Equal(p.LastPoll), ShouldBeTrue)
					}
				}
			})

			Convey("Enqueues no analyze request", func() {
				So(len(tq.GetTestable(ctx).GetScheduledTasks()[common.AnalyzeQueue]), ShouldEqual, 0)
			})
		})

		/*
			Convey("No changes cause no Analyze request", func() {
				err := poll(ctx, &mockPollRestAPI{}, &mockConfigProvider{})
				So(err, ShouldBeNil)

			})

			// Fill up with some changes

			Convey("Change results in Analyze request", func() {
				err := poll(ctx, &mockPollRestAPI{}, &mockConfigProvider{})
				So(err, ShouldBeNil)
			})

			Convey("Second poll uses timestamp of most recent change", func() {
				err := poll(ctx, &mockPollRestAPI{}, &mockConfigProvider{})
				So(err, ShouldBeNil)
			})

			// Fill up with changes causing a page

			Convey("Poller handles pages of results", func() {
				err := poll(ctx, &mockPollRestAPI{}, &mockConfigProvider{})
				So(err, ShouldBeNil)
				// multiple pages are handled with out errors
			})
		*/
	})
}
