// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package crauditcommits

import (
	"bufio"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/net/context"

	"go.chromium.org/gae/service/info"
	"go.chromium.org/gae/service/mail"

	"infra/monorail"
)

// sendEmailsForViolation sends an email for every failed rule. It expects the
// failing rule to set the recipient list, subject and message. If any email
// sending operation fails, it will stop and return that error.
func sendEmailsForViolation(ctx context.Context, cfg *RepoConfig, rc *RelevantCommit, cs *Clients, rs RuleSet, state string) (string, error) {
	flags := map[string]bool{}
	ars := rs.(AccountRules)
	if state != "" {
		json.Unmarshal([]byte(state), flags)
	}

	for i := 0; i < len(rc.Result); i++ {
		r := rc.Result[i]
		sent, ok := flags[r.RuleName]
		if sent && ok {
			continue
		}
		if r.RuleResultStatus != ruleFailed {
			continue
		}
		if len(ars.Recipients) == 0 {
			return state, fmt.Errorf("Commit %s has a violation in rule %s, but no email recipients are specified",
				r.RuleName, rc.CommitHash)
		}
		err := mail.Send(ctx, &mail.Message{
			Sender:  cfg.NotifierEmail,
			To:      ars.Recipients,
			Subject: fmt.Sprintf(ars.Subject, rc.CommitHash, r.RuleName),
			Body:    r.Message,
		})
		if err != nil {
			return state, err
		}
		flags[r.RuleName] = true
		stateBytes, err := json.Marshal(flags)
		if err != nil {
			return state, err
		}
		state = string(stateBytes[:])
	}
	return state, nil
}

// fileBugForViolation checks if the failure has already been reported to
// monorail and files a new bug if it hasn't. If a bug already exists this
// function will try to add a comment and associate it to the bug.
func fileBugForViolation(ctx context.Context, cfg *RepoConfig, rc *RelevantCommit, cs *Clients, rs RuleSet, state string) (string, error) {
	summary := fmt.Sprintf("Audit violation detected on %q", rc.CommitHash)
	fileBug := false
	ars := rs.(AccountRules)
	// Make sure that at least one of the rules that were violated had
	// .FileBug set to true.
	for i := 0; i < len(rc.Result); i++ {
		if rc.Result[i].RuleResultStatus == ruleFailed {
			fileBug = true
			break
		}
	}
	if fileBug && state == "" {
		issueID := int32(0)
		sa, err := info.ServiceAccount(ctx)
		if err != nil {
			return "", err
		}

		existingIssue, err := getIssueBySummaryAndAccount(ctx, cfg, summary, sa, cs)
		if err != nil {
			return "", err
		}

		if existingIssue == nil || !isValidIssue(existingIssue, sa, cfg) {
			issueID, err = postIssue(ctx, cfg, summary, resultText(cfg, rc, false), cs, ars.MonorailComponents, ars.MonorailLabels)
			if err != nil {
				return "", err
			}

		} else {
			// The issue exists and is valid, but it's not
			// associated with the datastore entity for this commit.
			issueID = existingIssue.Id

			err = postComment(ctx, cfg, existingIssue.Id, resultText(cfg, rc, true), cs)
			if err != nil {
				return "", err
			}
		}
		state = fmt.Sprintf("BUG=%d", issueID)
	}
	return state, nil
}

func getBugIDFromCommitMessage(msg string) (int32, error) {
	bugID := ""
	scanner := bufio.NewScanner(strings.NewReader(msg))
	for scanner.Scan() {
		l := scanner.Text()
		if strings.Index(l, "BUG=") == 0 {
			bugID = strings.TrimSpace(strings.TrimPrefix(l, "BUG="))
			break
		}
		if strings.Index(l, "Bug:") == 0 {
			bugID = strings.TrimSpace(strings.TrimPrefix(l, "Bug:"))
			break
		}
	}
	if bugID == "" {
		return 0, fmt.Errorf("Bug ID missing in commit message")
	}
	v, err := strconv.Atoi(bugID)
	return int32(v), err
}

func commentOnBugForViolation(ctx context.Context, cfg *RepoConfig, rc *RelevantCommit, cs *Clients, rs RuleSet, state string) (string, error) {
	ars := rs.(AccountRules)
	if state != "" {
		return state, nil
	}
	failures := []string{}
	BugID, parseErr := getBugIDFromCommitMessage(rc.CommitMessage)
	for i := 0; i < len(rc.Result); i++ {
		r := rc.Result[i]
		if r.RuleResultStatus != ruleFailed {
			continue
		}
		if parseErr != nil {
			return "", fmt.Errorf("Commit %s has a violation in rule %s, but error '%s' occurred",
				r.RuleName, rc.CommitHash, parseErr.Error())
		}
		failures = append(failures, r.Message)
	}
	err := postComment(ctx, cfg, BugID, fmt.Sprintf(ars.CommentTemplate, strings.Join(failures, "\n")), cs)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("CommentPosted=%d", BugID), nil
}

// isValidIssue checks that the monorail issue was created by the app and
// has the correct summary. This is to avoid someone
// suppressing an audit alert by creating a spurious bug.
func isValidIssue(iss *monorail.Issue, sa string, cfg *RepoConfig) bool {
	for _, st := range []string{
		monorail.StatusFixed,
		monorail.StatusVerified,
		monorail.StatusDuplicate,
		monorail.StatusWontFix,
		monorail.StatusArchived,
	} {
		if iss.Status == st {
			// Issue closed, file new one.
			return false
		}
	}
	if strings.HasPrefix(iss.Summary, "Audit violation detected on") && iss.Author.Name == sa {
		return true
	}
	return false
}
