// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package crauditcommits

import (
	"fmt"
	"net/http"
	"strings"

	"golang.org/x/net/context"

	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/gae/service/info"
	"go.chromium.org/gae/service/mail"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/tsmon/field"
	"go.chromium.org/luci/common/tsmon/metric"
	"go.chromium.org/luci/common/tsmon/types"
	"go.chromium.org/luci/server/router"

	"infra/monorail"
)

var (
	// NotificationFailures counts when the app fails to notify about a
	// detected violation or repeated audit failure. Any one of these
	// requires immediate attention.
	NotificationFailures = metric.NewCounter(
		"cr_audit_commits/notification_failure",
		"Audit app failed to file a bug to notify about a detected violation or audit failure",
		&types.MetricMetadata{Units: "Failure"},
		field.String("type"), // Violation or AuditFailure.
		field.String("repo"),
	)
)

// ViolationNotifier is handler meant to notify about violation to audit
// policies by filing bugs in monorail.
//
// Note that this is called directly by the commit auditor handler instead of
// being an endpoint, as this reduces the latency between the detection of the
// violation and the notification.
func ViolationNotifier(rc *router.Context) {
	ctx, resp := rc.Context, rc.Writer
	cfg, repo, err := loadConfig(rc)
	if err != nil {
		http.Error(resp, err.Error(), 500)
		return
	}

	cs, err := initializeClients(ctx, cfg)
	if err != nil {
		http.Error(resp, err.Error(), 500)
		return
	}

	repoState := &RepoState{RepoURL: cfg.RepoURL()}
	if err := ds.Get(ctx, repoState); err != nil {
		http.Error(resp, fmt.Sprintf("The specified repository %s is not configured", repo), 400)
		return
	}

	cfgk := ds.KeyForObj(ctx, repoState)

	cq := ds.NewQuery("RelevantCommit").Ancestor(cfgk).Eq("Status", auditCompletedWithViolation).Eq("NotificationsSent", false)
	ds.Run(ctx, cq, func(rc *RelevantCommit) {
		errBug := fileBugForViolation(ctx, cfg, rc, cs)
		if errBug != nil {
			logging.WithError(errBug).Errorf(ctx, "Failed to file bug for detected violation on %s.", cfg.LinkToCommit(rc.CommitHash))
			NotificationFailures.Add(ctx, 1, "Violation", repo)
		}
		errEmail := sendEmailsForViolation(ctx, cfg, rc, cs)
		if errEmail == nil {
			rc.NotificationsSent = true
		} else {
			logging.WithError(errEmail).Errorf(ctx, "Failed to send emails for detected violation on %s.", cfg.LinkToCommit(rc.CommitHash))
			NotificationFailures.Add(ctx, 1, "Violation", repo)
		}
		ds.Put(ctx, rc)
	})

	cq = ds.NewQuery("RelevantCommit").Ancestor(cfgk).Eq("Status", auditFailed).Eq("NotificationsSent", false)
	ds.Run(ctx, cq, func(rc *RelevantCommit) {
		err := reportAuditFailure(ctx, cfg, rc, cs)

		if err == nil {
			rc.NotificationsSent = true
			ds.Put(ctx, rc)
		} else {
			logging.WithError(err).Errorf(ctx, "Failed to file bug for audit failure on %s.", cfg.LinkToCommit(rc.CommitHash))
			NotificationFailures.Add(ctx, 1, "AuditFailure", repo)
		}
	})
}

// sendEmailsForViolation sends an email for every failed rule. It expects the
// failing rule to set the recipient list, subject and message. If any email
// sending operation fails, it will stop and return that error.
func sendEmailsForViolation(ctx context.Context, cfg *RepoConfig, rc *RelevantCommit, cs *Clients) error {
	for i := 0; i < len(rc.Result); i++ {
		r := rc.Result[i]
		if r.RuleResultStatus != ruleFailed || !r.SendEmail {
			continue
		}
		recipientsSlice := strings.Split(r.Recipients, ",")
		if len(recipientsSlice) == 0 {
			return fmt.Errorf("Commit %s has a violation in rule %s, but no email recipients are specified",
				r.RuleName, rc.CommitHash)
		}
		err := mail.Send(ctx, &mail.Message{
			Sender:  cfg.NotifierEmail,
			To:      recipientsSlice,
			Subject: r.Subject,
			Body:    r.Message,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// fileBugForViolation checks if the failure has already been reported to
// monorail and files a new bug if it hasn't. If a bug already exists this
// function will try to add a comment and associate it to the bug.
func fileBugForViolation(ctx context.Context, cfg *RepoConfig, rc *RelevantCommit, cs *Clients) error {
	summary := fmt.Sprintf("Audit violation detected on %q", rc.CommitHash)
	fileBug := false
	// Make sure that at least one of the rules that were violated had
	// .FileBug set to true.
	for i := 0; i < len(rc.Result); i++ {
		if rc.Result[i].FileBug && rc.Result[i].RuleResultStatus == ruleFailed {
			fileBug = true
			break
		}
	}
	if fileBug && rc.IssueID == 0 {
		sa, err := info.ServiceAccount(ctx)
		if err != nil {
			return err
		}

		existingIssue, err := getIssueBySummaryAndAccount(ctx, cfg, summary, sa, cs)
		if err != nil {
			return err
		}

		if existingIssue == nil || !isValidIssue(existingIssue, sa, cfg) {
			rc.IssueID, err = postIssue(ctx, cfg, summary, resultText(cfg, rc, false), cs, rc.NotificationComponents)
			if err != nil {
				return err
			}
		} else {
			// The issue exists and is valid, but it's not
			// associated with the datastore entity for this commit.
			rc.IssueID = existingIssue.Id

			err = postComment(ctx, cfg, existingIssue, resultText(cfg, rc, true), cs)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// reportAuditFailure is meant to file a bug about a revision that has
// repeatedly failed to be audited. i.e. one ore more rules panic on each run.
//
// This does not necessarily mean that a policy has been violated, but only
// that the audit app has not been able to determine whether one exists. One
// such failure could be due to a bug in one of the rules or an error in one of
// the services we depend on (monorail, gitiles, gerrit, milo).
func reportAuditFailure(ctx context.Context, cfg *RepoConfig, rc *RelevantCommit, cs *Clients) error {
	summary := fmt.Sprintf("Audit on %q failed over %d times", rc.CommitHash, rc.Retries)
	description := fmt.Sprintf("commit %s has caused the audit process to fail repeatedly, "+
		"please audit by hand and don't close this bug until the root cause of the failure has been "+
		"identified and resolved.", cfg.LinkToCommit(rc.CommitHash))

	var err error
	// Route any failure to audit to Findit's team as they own this tool.
	// TODO(crbug.com/798842): Use a custom component for this.
	rc.IssueID, err = postIssue(ctx, cfg, summary, description, cs, []string{"Tools>Test>Findit>Autorevert"})
	return err
}

// isValidIssue checks that the monorail issue was created by the app and
// has the correct repo-level component and summary. This is to avoid someone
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
		if cfg.MonorailComponent != "" {
			for _, c := range iss.Components {
				if c == cfg.MonorailComponent {
					return true
				}
			}
		} else {
			return true
		}
	}
	return false
}
