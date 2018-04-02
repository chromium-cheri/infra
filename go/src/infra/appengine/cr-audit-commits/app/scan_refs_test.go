//
// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package crauditcommits

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/net/context"

	"github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/gae/impl/memory"
	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/gae/service/taskqueue"
	"go.chromium.org/luci/common/proto/git"
	"go.chromium.org/luci/server/router"

	gitilespb "go.chromium.org/luci/common/proto/gitiles"
)

func TestScanRefs(t *testing.T) {
	Convey("Scan refs handler test", t, func() {
		ctx := memory.Use(context.Background())

		scanRefsPath := "/_cron/scanrefs"

		withTestingContext := func(c *router.Context, next router.Handler) {
			c.Context = ctx
			ds.GetTestable(ctx).CatchupIndexes()
			next(c)
		}

		r := router.New()
		r.GET(scanRefsPath, router.NewMiddlewareChain(withTestingContext), ScanRefs)
		srv := httptest.NewServer(r)
		client := &http.Client{}

		Convey("MultipleBranches false", func() {
			Convey("Brand new config", func() {
				RuleMap = map[string]*RepoConfig{
					"new-repo": &RepoConfig{
						BaseRepoURL:    "https://new.googlesource.com/new.git",
						GerritURL:      "https://new-review.googlesource.com",
						BranchName:     "master",
						StartingCommit: "000000",
						Rules: map[string]RuleSet{"rules": AccountRules{
							Account: "new@test.com",
							Funcs: []RuleFunc{func(c context.Context, ap *AuditParams, rc *RelevantCommit, cs *Clients) *RuleResult {
								return &RuleResult{"Dummy rule", rulePassed, ""}
							}},
							notificationFunction: fileBugForFinditViolation,
						}},
					},
				}
				resp, err := client.Get(srv.URL + scanRefsPath)
				So(err, ShouldBeNil)
				So(resp.StatusCode, ShouldEqual, 200)
				rc := &RepoState{
					Name: "new-repo",
				}
				err = ds.Get(ctx, rc)
				So(err, ShouldBeNil)
				So(rc.RepoURL, ShouldEqual, "https://new.googlesource.com/new.git/+/master")
				t := taskqueue.GetTestable(ctx)
				So(t, ShouldNotBeNil)
				So(len(t.GetScheduledTasks()["default"]), ShouldEqual, 2)
				t.ResetTasks()

			})
			Convey("Existing config", func() {
				RuleMap = map[string]*RepoConfig{
					"old-repo": &RepoConfig{
						BaseRepoURL:    "https://old.googlesource.com/old/old.git",
						GerritURL:      "https://old-review.googlesource.com",
						BranchName:     "master",
						StartingCommit: "000000",
						Rules: map[string]RuleSet{"rules": AccountRules{
							Account: "old@test.com",
							Funcs: []RuleFunc{func(c context.Context, ap *AuditParams, rc *RelevantCommit, cs *Clients) *RuleResult {
								return &RuleResult{"Dummy rule", rulePassed, ""}
							}},
							notificationFunction: fileBugForFinditViolation,
						}},
					},
				}
				ds.Put(ctx, &RepoState{
					Name:            "old-repo",
					LastKnownCommit: "000000",
					RepoURL:         "https://old.googlesource.com/old/old.git/+/master",
				})
				resp, err := client.Get(srv.URL + scanRefsPath)
				So(err, ShouldBeNil)
				So(resp.StatusCode, ShouldEqual, 200)
				t := taskqueue.GetTestable(ctx)
				So(t, ShouldNotBeNil)
				So(len(t.GetScheduledTasks()["default"]), ShouldEqual, 2)
				t.ResetTasks()
			})
		})
		Convey("MultipleBranches true", func() {
			// multirepo config
			// no matches
			// matches brand new
			// matches existing, recent
			// matches existing, no activity
			testClients = &Clients{}

			RuleMap = map[string]*RepoConfig{
				"new-repo": &RepoConfig{
					BaseRepoURL:      "https://new.googlesource.com/new/new.git",
					GerritURL:        "https://new-review.googlesource.com",
					MultipleBranches: true,
					RefsPath:         "refs/branch-heads",
					RefsPattern:      "3[8-9][0-9][0-9]|[4-9][0-9]{3}", // 3800 <= x < 10000
					ParentRef:        "refs/heads/master",
					Rules: map[string]RuleSet{"rules": AccountRules{
						Account: "new@test.com",
						Funcs: []RuleFunc{func(c context.Context, ap *AuditParams, rc *RelevantCommit, cs *Clients) *RuleResult {
							return &RuleResult{"Dummy rule", rulePassed, ""}
						}},
						notificationFunction: fileBugForFinditViolation,
					}},
				},
			}
			// mock refs
			gitilesMockClient := gitilespb.NewMockGitilesClient(gomock.NewController(t))
			testClients.gitilesFactory = func(host string, httpClient *http.Client) (gitilespb.GitilesClient, error) {
				return gitilesMockClient, nil
			}
			Convey("Empty refs", func() {
				gitilesMockClient.EXPECT().Refs(gomock.Any(), &gitilespb.RefsRequest{
					Project:  "new/new",
					RefsPath: "refs/branch-heads",
				}).Return(&gitilespb.RefsResponse{
					Revisions: map[string]string{},
				}, nil)
				t := taskqueue.GetTestable(ctx)
				So(t, ShouldNotBeNil)
				t.ResetTasks()
				_, err := client.Get(srv.URL + scanRefsPath)
				So(err, ShouldBeNil)
				So(len(t.GetScheduledTasks()["default"]), ShouldEqual, 0)
			})
			Convey("Match found with parent ref", func() {
				gitilesMockClient.EXPECT().Refs(gomock.Any(), &gitilespb.RefsRequest{
					Project:  "new/new",
					RefsPath: "refs/branch-heads",
				}).Return(&gitilespb.RefsResponse{
					Revisions: map[string]string{
						"5000": "0123456789ABCDEF0123456789ABCDEF01234567",
					},
				}, nil)
				gitilesMockClient.EXPECT().Log(gomock.Any(), &gitilespb.LogRequest{
					Project:  "new/new",
					Treeish:  "refs/branch-heads/5000",
					PageSize: 1000,
					Ancestor: "refs/heads/master",
				}).Return(&gitilespb.LogResponse{
					Log: []*git.Commit{
						{
							Id: "0123456789ABCDEF0123456789ABCDEF01234567",
							Committer: &git.Commit_User{
								Time: mustGitilesTime("Fri Aug 25 07:00:00 2018"),
							},
						},
					},
				}, nil)
				t := taskqueue.GetTestable(ctx)
				So(t, ShouldNotBeNil)
				t.ResetTasks()
				_, err := client.Get(srv.URL + scanRefsPath)
				So(err, ShouldBeNil)
				So(len(t.GetScheduledTasks()["default"]), ShouldEqual, 2)
			})
			Convey("Match found no parent ref", func() {
				gitilesMockClient.EXPECT().Refs(gomock.Any(), &gitilespb.RefsRequest{
					Project:  "new/new",
					RefsPath: "refs/branch-heads",
				}).Return(&gitilespb.RefsResponse{
					Revisions: map[string]string{
						"5000": "0123456789ABCDEF0123456789ABCDEF01234567",
					},
				}, nil)
				RuleMap["new-repo"].ParentRef = ""
				t := taskqueue.GetTestable(ctx)
				So(t, ShouldNotBeNil)
				t.ResetTasks()
				_, err := client.Get(srv.URL + scanRefsPath)
				So(err, ShouldBeNil)
				So(len(t.GetScheduledTasks()["default"]), ShouldEqual, 2)
			})

		})
		srv.Close()
	})
}
