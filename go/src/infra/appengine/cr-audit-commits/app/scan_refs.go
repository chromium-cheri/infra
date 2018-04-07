// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package crauditcommits

import (
	"bytes"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"golang.org/x/net/context"

	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/gae/service/taskqueue"
	"go.chromium.org/luci/common/api/gitiles"
	gitilespb "go.chromium.org/luci/common/proto/gitiles"
	"go.chromium.org/luci/server/router"
	"go.chromium.org/luci/common/proto/git"
)

func getStartingCommit(ctx context.Context, cfg *RepoConfig, currentRevision string, gc *gitilespb.GitilesClient, project string) (string, time.Time, error) {
	if cfg.ParentRef != "" {
		logReq := gitilespb.LogRequest{
			Project:  project,
			Ancestor: cfg.ParentRef,
			Treeish:  cfg.BranchName,
		}
		log, err := gitiles.PagingLog(ctx, *gc, logReq, 1000)
		if err != nil || len(log) < 1 {
			logging.WithError(err).Warningf(ctx, "Could not get log for %s/%s", project, cfg.BranchName)
			return currentRevision, time.Now(), err
		}
		return log[len(log)-1].Id, time.Unix(log[len(log)-1].Author.Time.GetSeconds(), 0) nil
	}
		logReq := gitilespb.LogRequest{
			Project:  project,
			Treeish:  currentRevision,
		}
	return currentRevision, nil
}

func ensureRepo(ctx context.Context, name string, cfg *RepoConfig, currentRevision string, gc *gitilespb.GitilesClient, project string) (*RepoState, error) {
	repoState := &RepoState{Name: name}
	startingCommit, err := getStartingCommit(ctx, cfg, currentRevision, gc, project)
	if err != nil {
		return nil, err
	}
	err = ds.Get(ctx, repoState)
	if err == ds.ErrNoSuchEntity {
		repoURL := cfg.RepoURL()
		repoState = &RepoState{
			Name:            name,
			RepoURL:         repoURL,
			LastKnownCommit: startingCommit,
			LastKnownCommitTime: t
		}
		return repoState, ds.Put(ctx, repoState)
	}
	return repoState, err
}

// ScanRefs is a handler function that scans the hardcoded configs and
// repositories' lists of refs to create new RepoState entries, and
// enable/disable existing ones depending on the activity on the ref.
//
// Returns 200 http status if no errors occur.
func ScanRefs(rc *router.Context) {
	ctx, resp := rc.Context, rc.Writer

	var err error
	errors := []error{}
	// ~6 Months ago.
	inactiveTime := time.Now().Add(time.Duration(-180*24) * time.Hour)

	auditTasks := []*taskqueue.Task{}
	for name, repoCfg := range RuleMap {
		if repoCfg.MultipleBranches {
			host, project, err := gitiles.ParseRepoURL(repoCfg.BaseRepoURL)
			if err != nil {
				errors = append(errors, err)
				continue
			}

			cs, err := initializeClients(ctx, repoCfg)
			if err != nil {
				errors = append(errors, err)
				continue
			}

			client, err := cs.NewGitilesClient(host)
			if err != nil {
				errors = append(errors, err)
				continue
			}
			refsResp, err := client.Refs(ctx, &gitilespb.RefsRequest{
				Project:  project,
				RefsPath: repoCfg.RefsPath,
			})
			if err != nil {
				errors = append(errors, err)
				continue
			}

			for ref, revision := range refsResp.Revisions {
				match, err := regexp.MatchString(repoCfg.RefsPattern, ref)
				if err != nil {
					errors = append(errors, err)
					continue
				}
				if !match {
					continue
				}
				composedName := name + ":" + ref
				// Shallow copy of the hardcoded repoCfg struct.
				concreteRepoCfg := repoCfg
				concreteRepoCfg.BranchName = repoCfg.RefsPath + "/" + ref
				concreteRepoCfg.MultipleBranches = false
				repoState, err := ensureRepo(ctx, composedName, concreteRepoCfg, revision, &client, project)
				if err != nil {
					errors = append(errors, err)
					continue
				}
				if repoState.LastKnownCommit == revision &&
					!repoState.LastKnownCommitTime.IsZero() &&
					repoState.LastKnownCommitTime.Before(inactiveTime) {
					// If no commits have landed in 6 months,
					// mark this ref disabled and skip it.
					if !repoState.Disabled {
						repoState.Disabled = true
						err = ds.Put(ctx, repoState)
						if err != nil {
							errors = append(errors, err)
							continue
						}
					}
				} else if repoState.Disabled {
					// A commit landed after the ref was disabled,
					// enable it again
					repoState.Disabled = false
					err = ds.Put(ctx, repoState)
					if err != nil {
						errors = append(errors, err)
						continue
					}

				} else {
					// RepoState enabled, schedule scan immediately.
					err = taskqueue.Add(ctx, "default",
						&taskqueue.Task{
							Method: "GET",
							Path:   fmt.Sprintf("/task/commitscanner?repo=%s", url.QueryEscape(composedName)),
						})
					// Add audit task to list  and schedule at end.
					auditTasks = append(auditTasks, &taskqueue.Task{
						Method: "GET",
						Path:   fmt.Sprintf("/task/commitauditor?repo=%s", url.QueryEscape(composedName)),
					})
				}
			}
		} else {
			// The gitiles client parameter can be nil, because ParentRef
			// is not supported for single ref repo configs.
			_, err = ensureRepo(ctx, name, repoCfg, repoCfg.StartingCommit, nil, "")
			if err != nil {
				errors = append(errors, err)
				continue
			}
			err = taskqueue.Add(ctx, "default",
				&taskqueue.Task{
					Method: "GET",
					Path:   fmt.Sprintf("/task/commitscanner?repo=%s", url.QueryEscape(name)),
				})
			if err != nil {
				errors = append(errors, err)
				continue
			}
			// Add audit task to list  and schedule at end.
			auditTasks = append(auditTasks, &taskqueue.Task{
				Method: "GET",
				Path:   fmt.Sprintf("/task/commitauditor?repo=%s", url.QueryEscape(name)),
			})

		}

	}

	// Enqueue all audits, as scans have already been enqueued.
	err = taskqueue.Add(ctx, "default", auditTasks...)
	if err != nil {
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		body := bytes.Buffer{}
		for i, e := range errors {
			body.WriteString(fmt.Sprintf("Error %d: %s\n", i, e.Error()))
		}
		http.Error(resp, body.String(), 500)
	}
}
