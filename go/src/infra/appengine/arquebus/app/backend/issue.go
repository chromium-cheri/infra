// Copyright 2019 The LUCI Authors.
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

package backend

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/ptypes/wrappers"

	"go.chromium.org/gae/service/info"
	"go.chromium.org/luci/common/logging"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"infra/appengine/arquebus/app/backend/model"
	"infra/appengine/arquebus/app/config"
	"infra/monorailv2/api/api_proto"
)

const (
	// OptOutLabel stops Arquebus updating the issue, if added.
	OptOutLabel = "Arquebus-Opt-Out"
	// IssueUpdateMaxConcurrency is the maximum number of
	// monorail.UpdateIssue()s that can be invoked in parallel.
	IssueUpdateMaxConcurrency = 2
)

func issueLink(c context.Context, issue *monorail.Issue) string {
	return fmt.Sprintf(
		"https://%s/p/%s/issues/detail?id=%d",
		config.Get(c).MonorailHostname, issue.ProjectName, issue.LocalId,
	)
}

// searchAndUpdateIssues searches and update issues for the Assigner.
func searchAndUpdateIssues(c context.Context, assigner *model.Assigner, task *model.Task) (int32, error) {
	assignee, ccs, err := findAssigneeAndCCs(c, assigner, task)
	if err != nil {
		task.WriteLog(c, "Failed to find assignees and CCs; %s", err)
		return 0, err
	}
	if assignee == nil && ccs == nil {
		// early stop if there is no one available to assign or cc issues to.
		task.WriteLog(
			c, "No one was available to be assigned or CCed; "+
				"skipping issue searches and updates",
		)
		return 0, nil
	}

	mc := getMonorailClient(c)
	issues, err := searchIssues(c, mc, assigner, task)
	if err != nil {
		task.WriteLog(c, "Failed to search issues; %s", err)
		return 0, err
	}

	nUpdated, nFailed := updateIssues(c, mc, assigner, task, issues, assignee, ccs)
	switch {
	case nUpdated > 0:
		// As long as it succeeded to update at least one issue, the task is
		// not marked as failed.
		return nUpdated, nil
	case nFailed > 0:
		return 0, errors.New("all issue updates failed")
	}
	return 0, nil
}

func searchIssues(c context.Context, mc monorail.IssuesClient, assigner *model.Assigner, task *model.Task) ([]*monorail.Issue, error) {
	task.WriteLog(c, "Started searching issues")

	// Inject -label:Arquebus-Opt-Out into the search query.
	var query strings.Builder
	s := strings.Split(assigner.IssueQuery.Q, " OR ")
	for i, q := range s {
		// Split("ABC OR ", " OR ") returns ["ABC", ""]
		if q == "" {
			continue
		}
		query.WriteString(fmt.Sprintf("%s -label:%s", q, OptOutLabel))
		if i < (len(s) - 1) {
			query.WriteString(" OR ")
		}
	}

	res, err := mc.ListIssues(c, &monorail.ListIssuesRequest{
		Query:        query.String(),
		CannedQuery:  uint32(monorail.SearchScope_OPEN),
		ProjectNames: assigner.IssueQuery.ProjectNames,

		// This assumes that the search query includes a filter to exclude
		// the previously updated issues.
		// TODO(crbug/965385) - provide a solution to write search queries
		// easier and safer.
		Pagination: &monorail.Pagination{
			Start:    0,
			MaxItems: 20,
		},
	})
	if err != nil {
		return nil, err
	}

	task.WriteLog(c, "Found %d issues", len(res.Issues))
	return res.Issues, nil
}

// updateIssues update the issues with the desired status and property values.
//
// It is expected that Monorail may become flaky, unavailable, or slow
// temporarily. Therefore, updateIssues tries to update as many issues as
// possible.
func updateIssues(c context.Context, mc monorail.IssuesClient, assigner *model.Assigner, task *model.Task, issues []*monorail.Issue, assignee *monorail.UserRef, ccs []*monorail.UserRef) (nUpdated, nFailed int32) {
	reqC := make(
		chan *monorail.UpdateIssueRequest,
		// If UpdateIssue(s) are too slow, then don't be too aggressive on
		// invoking GetIssue(s). The context may time out before workers update
		// all the reamining issues.
		IssueUpdateMaxConcurrency*2,
	)

	// spawn up issueUpdate workers.
	var wg sync.WaitGroup
	for i := 0; i < IssueUpdateMaxConcurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for req := range reqC {
				link := issueLink(c, &monorail.Issue{
					ProjectName: req.IssueRef.ProjectName,
					LocalId:     req.IssueRef.LocalId,
				})
				task.WriteLog(c, "Updating %s", link)
				if _, err := mc.UpdateIssue(c, req); err != nil {
					logging.Errorf(c, "UpdateIssue(%s) failed: %s", link, err)
					task.WriteLog(c, "UpdateIssue(%s) failed: %s", link, err)
					atomic.AddInt32(&nFailed, 1)
					continue
				}
				atomic.AddInt32(&nUpdated, 1)
			}
		}()
	}

	// Monorail search responses often contain several minutes old snapshot
	// of Issue property values. Therefore, it is necessary to invoke
	// GetIssues() to get the fresh data before generating IssueDelta.
	//
	// TODO(crbug/monorail/5629) - If Monorail supports test-and-update API,
	// then use the API instead of GetIssue() + UpdateIssue()
	for _, issue := range issues {
		link := issueLink(c, issue)
		res, err := mc.GetIssue(c, &monorail.GetIssueRequest{
			IssueRef: &monorail.IssueRef{
				ProjectName: issue.ProjectName,
				LocalId:     issue.LocalId,
			},
		})
		if err != nil {
			// NotFound shouldn't be considered as an error. It is just that
			// the search response contained stale data.
			if status.Code(err) == codes.NotFound {
				task.WriteLog(c, "The issue(%s) no longer exists", link)
				continue
			}
			logging.Errorf(c, "GetIssue(%s) failed: %s", link, err)
			task.WriteLog(c, "GetIssue(%s) failed: %s", link, err)
			atomic.AddInt32(&nFailed, 1)
			continue
		}
		if issue = res.GetIssue(); issue == nil {
			// If a response doesn't contain a valid Issue object, then it's
			// likely a bug of Monorail.
			task.WriteLog(c, "Empty response from GetIssue(%s)", link)
			continue
		}
		delta := createIssueDelta(c, task, issue, assignee, ccs)

		switch {
		case assigner.IsDryRun:
			task.WriteLog(c, "Dry-run is set; skip updating %s", link)
			continue
		case delta == nil:
			task.WriteLog(c, "No delta found; skip updating %s", link)
			continue
		}

		reqC <- &monorail.UpdateIssueRequest{
			IssueRef: &monorail.IssueRef{
				ProjectName: issue.ProjectName,
				LocalId:     issue.LocalId,
			},
			SendEmail:      true,
			Delta:          delta,
			CommentContent: genCommentContent(c, assigner, task),
		}
	}
	close(reqC)
	wg.Wait()
	return
}

func createIssueDelta(c context.Context, task *model.Task, issue *monorail.Issue, assignee *monorail.UserRef, ccs []*monorail.UserRef) *monorail.IssueDelta {
	// Note that Arquebus never unassigns issues from the current owner.
	delta := &monorail.IssueDelta{
		Status:    &wrappers.StringValue{Value: "Assigned"},
		CcRefsAdd: findCcsToAdd(task, issue.CcRefs, ccs),
	}
	needUpdate := false
	if assignee != nil && !proto.Equal(issue.OwnerRef, assignee) {
		needUpdate = true
		delta.OwnerRef = assignee
		task.WriteLog(c, "Found a new issue owner %s", assignee.DisplayName)
	}
	if len(delta.CcRefsAdd) > 0 {
		needUpdate = true
		task.WriteLog(c, "Found %s to add in CC", delta.CcRefsAdd)
	}
	if needUpdate {
		return delta
	}
	return nil
}

// findCcsToAdd() returns a list of UserRefs that have not been cc-ed yet, but
// should be.
func findCcsToAdd(task *model.Task, existingCCs, proposedCCs []*monorail.UserRef) []*monorail.UserRef {
	if len(proposedCCs) == 0 {
		return []*monorail.UserRef{}
	}
	ccmap := make(map[uint64]*monorail.UserRef, len(existingCCs))
	for _, cc := range existingCCs {
		ccmap[cc.UserId] = cc
	}

	var ccsToAdd []*monorail.UserRef
	for _, cc := range proposedCCs {
		if _, exist := ccmap[cc.UserId]; !exist {
			ccsToAdd = append(ccsToAdd, cc)
		}
	}
	return ccsToAdd
}

func genCommentContent(c context.Context, assigner *model.Assigner, task *model.Task) string {
	taskURL := fmt.Sprintf(
		"https://%s.appspot.com/assigner/%s/task/%d",
		info.AppID(c), url.QueryEscape(assigner.ID), task.ID,
	)
	messages := []string{
		"Issue update by Arquebus.",
		"Task details: " + taskURL,
		fmt.Sprintf(
			"To stop Arquebus updating this issue, please add the label %q.",
			OptOutLabel,
		),
	}
	if assigner.Comment != "" {
		messages = append(
			messages, "-----------------------------------------------",
		)
		messages = append(messages, assigner.Comment)
	}
	return strings.Join(messages, "\n")
}
