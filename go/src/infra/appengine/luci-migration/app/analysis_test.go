// Copyright 2018 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package app

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"golang.org/x/net/context"
	"golang.org/x/oauth2"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/clock/testclock"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/auth/authtest"
	"go.chromium.org/luci/server/router"

	"infra/appengine/luci-migration/config"
	"infra/appengine/luci-migration/storage"

	. "github.com/smartystreets/goconvey/convey"
)

func TestHandleAnalyzeBuilder(t *testing.T) {
	t.Parallel()

	Convey("Analyze builder", t, func() {
		c := testContext()

		c = auth.WithState(c, &authtest.FakeState{
			Identity:       "user:user@example.com",
			IdentityGroups: []string{changeBuilderSettingsGroup},
		})

		c = config.Use(c, &config.Config{
			Masters: []*config.Master{
				{
					Name:       "tryserver.chromium.linux",
					LuciBucket: "luci.chromium.try",
				},
			},
			BuildbucketHostname: "bbhost",
		})

		datastore.GetTestable(c).Consistent(true)

		id := storage.BuilderID{
			Master:  "tryserver.chromium.linux",
			Builder: "linux_chromium_rel_ng",
		}
		issueID := storage.IssueID{
			Hostname: "monorail.example.com",
			Project:  "chromium",
			ID:       54,
		}
		expectedMonorailURL := fmt.Sprintf(
			"https://%s/_ah/api/monorail/v1/projects/%s/issues/%d",
			issueID.Hostname,
			issueID.Project,
			issueID.ID,
		)
		migrationStatus := storage.BuilderMigration{
			AnalysisTime: testclock.TestRecentTimeUTC,
			Status:       storage.StatusLUCIWAI,
			Correctness:  1.0,
			Speed:        1.1,
		}
		builder := &storage.Builder{
			ID:                   id,
			IssueID:              issueID,
			Migration:            migrationStatus,
			ExperimentPercentage: 10,
		}
		err := datastore.Put(c, builder)
		So(err, ShouldBeNil)

		rec := httptest.NewRecorder()
		values := url.Values{}
		values.Set("master", "linux_chromium_rel_ng")
		values.Set("builder", id.String())
		rc := &router.Context{
			Context: c,
			Request: &http.Request{Form: values},
			Writer:  rec,
		}

		Convey("builder bug marked fixed", func() {
			mock := &clientRPCTransportMock{
				cb: func(req *http.Request, body string) string {
					return `{"status": "Fixed"}`
				},
			}
			rc = updateRouter(rc, mock)

			err := handleAnalyzeBuilder(rc)
			So(err, ShouldBeNil)
			So(len(mock.reqs), ShouldEqual, 1)
			So(mock.reqs[0].URL.String(), ShouldEqual, expectedMonorailURL)

			updatedBuilder := &storage.Builder{ID: id}
			err = datastore.Get(c, updatedBuilder)
			So(err, ShouldBeNil)
			So(updatedBuilder.Migration.Status, ShouldEqual, storage.StatusMigrated)

			// Analysis time and status should be updated but not the rest.
			actualMigration := updatedBuilder.Migration
			expectedMigration := builder.Migration
			expectedMigration.AnalysisTime = actualMigration.AnalysisTime
			expectedMigration.Status = storage.StatusMigrated
			So(actualMigration, ShouldResemble, expectedMigration)
		})

		Convey("builder not marked fixed", func() {
			mock := &clientRPCTransportMock{
				cb: func(req *http.Request, body string) string {
					return `{"status": "Started"}`
				},
			}
			rc = updateRouter(rc, mock)

			// No mock for Analyze(), so just check that it got that far.
			err := handleAnalyzeBuilder(rc)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldStartWith, "analysis failed")
		})
	})
}

func updateRouter(rc *router.Context, m *clientRPCTransportMock) *router.Context {
	rc.Context = auth.ModifyConfig(rc.Context, func(cfg auth.Config) auth.Config {
		cfg.AccessTokenProvider = m.getAccessToken
		cfg.AnonymousTransport = m.getTransport
		return cfg
	})
	return rc
}

type clientRPCTransportMock struct {
	reqs []*http.Request

	cb func(req *http.Request, body string) string
}

func (m *clientRPCTransportMock) getAccessToken(c context.Context, scopes []string) (*oauth2.Token, error) {
	return &oauth2.Token{
		AccessToken: "blah:" + strings.Join(scopes, ","),
		TokenType:   "Bearer",
	}, nil
}

func (m *clientRPCTransportMock) getTransport(c context.Context) http.RoundTripper {
	return m
}

func (m *clientRPCTransportMock) RoundTrip(req *http.Request) (*http.Response, error) {
	m.reqs = append(m.reqs, req)
	code := 500
	resp := "internal error"
	if req.Body != nil {
		body, err := ioutil.ReadAll(req.Body)
		req.Body.Close()
		if err != nil {
			return nil, err
		}
		if m.cb != nil {
			code = 200
			resp = m.cb(req, string(body))
		}
	}
	return &http.Response{
		StatusCode: code,
		Body:       ioutil.NopCloser(bytes.NewReader([]byte(resp))),
	}, nil
}
