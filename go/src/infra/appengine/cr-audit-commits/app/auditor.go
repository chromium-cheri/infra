// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package crauditcommits

import (
	"fmt"
	"net/http"
	"time"

	"golang.org/x/net/context"

	"github.com/golang/protobuf/ptypes"
	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/api/gitiles"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/proto/git"
	gitilespb "go.chromium.org/luci/common/proto/gitiles"
	"go.chromium.org/luci/common/tsmon/distribution"
	"go.chromium.org/luci/common/tsmon/field"
	"go.chromium.org/luci/common/tsmon/metric"
	"go.chromium.org/luci/common/tsmon/types"
	"go.chromium.org/luci/server/router"
)

var (
	// ScannedCommits counts commits that have been scanned by this
	// handler.
	ScannedCommits = metric.NewCounter(
		"cr_audit_commits/scanned",
		"Commits that have been scanned by the audit app",
		&types.MetricMetadata{Units: "Commit"},
		field.Bool("relevant"),
		field.String("repo"),
	)

	// AuditedCommits counts commits that have been scanned by this
	// handler.
	//
	// The valid values for the result field are:
	//   - passed: the audit found no problems with the commit,
	//   - violation: the audit found one or more policy violations,
	//   - failed: the audit failed to complete due to errors.
	AuditedCommits = metric.NewCounter(
		"cr_audit_commits/audited",
		"Commits that have been audited by the audit app",
		&types.MetricMetadata{Units: "Commit"},
		field.String("result"),
		field.String("repo"),
	)

	// PerCommitAuditDuration keeps track of how long it takes to run all
	// the rules for a given commit.
	PerCommitAuditDuration = metric.NewCumulativeDistribution(
		"cr_audit_commits/per_commit_audit_duration",
		"Time it takes to apply all rules to a single commit",
		&types.MetricMetadata{Units: types.Milliseconds},
		distribution.DefaultBucketer,
		field.String("result"),
		field.String("repo"),
	)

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

// Auditor is the main entry point for scanning the commits on a given ref and
// auditing those that are relevant to the configuration.
//
// It takes as a parameter the url to the ref to audit, finds the state of the
// ref in the datastore and locates the appropriate audit configuration in the
// hardcoded RuleMap global.
//
// CommitAuditor is a handler meant to be periodically run to get all commits
// designated by the CommitScanner handler as needing to be audited.
//
// It expects the 'repo' form parameter to contain the name of a configured
// repository.
//
// Using a pool of worker goroutines it will execute a list of rules, gather the
// results and update the RelevantCommit entries in the datastore inside a
// transaction.
func Auditor(rc *router.Context) {
	outerCtx, resp := rc.Context, rc.Writer

	// Create a derived context with a 4:30 timeout s.t. we have enough
	// time to save results for at least some of the audited commits,
	// considering that a run of this handler will be scheduled every 5
	// minutes.
	ctx, cancelInnerCtx := context.WithTimeout(outerCtx, time.Second*time.Duration(4.5*60))
	defer cancelInnerCtx()

	cfg, repoState, err := loadConfig(rc)
	if err != nil {
		http.Error(resp, err.Error(), 400)
		return
	}

	cs, err := initializeClients(ctx, cfg)
	if err != nil {
		http.Error(resp, err.Error(), 500)
		return
	}

	fl, err := getCommitLog(ctx, cfg, repoState, cs)
	if err != nil {
		http.Error(resp, err.Error(), 500)
		return
	}

	// Iterate over the log, creating relevantCommit entries as appropriate
	// and updating repoState.
	err = scanCommits(ctx, fl, cfg, repoState)
	if err != nil && err != context.DeadlineExceeded {
		logging.WithError(err).Errorf(ctx, "Could not save new relevant commit")
		http.Error(resp, err.Error(), 500)
		return
	}
	// Save progress with an unexpired context.
	if putErr := ds.Put(outerCtx, repoState); putErr != nil {
		logging.WithError(putErr).Errorf(outerCtx, "Could not save last known/interesting commits")
		http.Error(resp, putErr.Error(), 500)
		return
	}
	if err == context.DeadlineExceeded {
		// If the context has expired do not proceed with auditing.
		return
	}

	auditedCommits, err := performScheduledAudits(ctx, cfg, repoState, cs)
	if err != nil && err != context.DeadlineExceeded {
		http.Error(resp, err.Error(), 500)
		return
	}
	if putErr := saveAuditedCommits(outerCtx, auditedCommits, cfg, repoState); putErr != nil {
		http.Error(resp, err.Error(), 500)
		return
	}
	if err == context.DeadlineExceeded {
		// If the context has expired do not proceed with notifications.
		return
	}

	err = notifyAboutViolations(ctx, cfg, repoState, cs)
	if err != nil {
		http.Error(resp, err.Error(), 500)
		return
	}

}

func getCommitLog(ctx context.Context, cfg *RepoConfig, repoState *RepoState, cs *Clients) ([]*git.Commit, error) {
	result := []*git.Commit{}
	rev := repoState.LastKnownCommit

	host, project, err := gitiles.ParseRepoURL(cfg.BaseRepoURL)
	if err != nil {
		return result, err
	}
	logReq := gitilespb.LogRequest{
		Project:  project,
		Ancestor: repoState.LastKnownCommit,
		Treeish:  cfg.BranchName,
	}

	gc, err := cs.NewGitilesClient(host)
	if err != nil {
		logging.WithError(err).Errorf(ctx, "Could not create new gitiles client")
		return result, err
	}
	fl, err := gitiles.PagingLog(ctx, gc, logReq, 6000)
	if err != nil {
		logging.WithError(err).Errorf(ctx, "Could not get gitiles log from revision %s", rev)
		return result, err
	}
	// Reverse the log to get revisions after `rev` time-ascending order.
	for i, j := 0, len(fl)-1; i < j; i, j = i+1, j-1 {
		fl[i], fl[j] = fl[j], fl[i]
	}

	// Make sure the log reaches the last known commit.
	if len(fl) > 0 && rev != "" && len(fl[0].Parents) > 0 && fl[0].Parents[0] != rev {
		panic("There is a gap between the last known commit and the beginning of the forward log")

	}
	return fl, nil
}

func scanCommits(ctx context.Context, fl []*git.Commit, cfg *RepoConfig, repoState *RepoState) error {
	for _, commit := range fl {
		relevant := false
		for _, ruleSet := range cfg.Rules {
			if ruleSet.MatchesCommit(commit) {
				n, err := saveNewRelevantCommit(ctx, repoState, commit)
				if err != nil {
					return err
				}
				repoState.LastRelevantCommit = n.CommitHash
				repoState.LastRelevantCommitTime = n.CommitTime
				// If the commit matches one ruleSet that's
				// enough. Break to move on to the next commit.
				relevant = true
				break
			}
		}
		ScannedCommits.Add(ctx, 1, relevant, repoState.ConfigName)
		repoState.LastKnownCommit = commit.Id
		// Ignore possible error, this time is used for display purposes only.
		if commit.Committer != nil {
			ct, _ := ptypes.Timestamp(commit.Committer.Time)
			repoState.LastKnownCommitTime = ct
		}

	}
	return nil
}

func saveNewRelevantCommit(ctx context.Context, state *RepoState, commit *git.Commit) (*RelevantCommit, error) {
	rk := ds.KeyForObj(ctx, state)

	commitTime, err := ptypes.Timestamp(commit.GetCommitter().GetTime())
	if err != nil {
		logging.WithError(err).Errorf(ctx, "Invalid commit time: %s", commitTime)
		return nil, err
	}
	rc := &RelevantCommit{
		RepoStateKey:           rk,
		CommitHash:             commit.Id,
		PreviousRelevantCommit: state.LastRelevantCommit,
		Status:                 auditScheduled,
		CommitTime:             commitTime,
		CommitterAccount:       commit.Committer.Email,
		AuthorAccount:          commit.Author.Email,
		CommitMessage:          commit.Message,
	}

	if err := ds.Put(ctx, rc, state); err != nil {
		logging.WithError(err).Errorf(ctx, "Could not save %s", rc.CommitHash)
		return nil, err
	}
	logging.Infof(ctx, "saved %s", rc)

	return rc, nil
}

func performScheduledAudits(ctx context.Context, cfg *RepoConfig, repoState *RepoState, cs *Clients) (map[string]*RelevantCommit, error) {
	auditedCommits := make(map[string]*RelevantCommit)

	cfgk := ds.KeyForObj(ctx, repoState)

	ap := AuditParams{
		RepoCfg:   cfg,
		RepoState: repoState,
	}

	cq := ds.NewQuery("RelevantCommit").Ancestor(cfgk).Eq("Status", auditScheduled).Limit(MaxWorkers * CommitsPerWorker)

	wp := &workerParams{rules: cfg.Rules, clients: cs}

	// Count the number of commits to be analyzed to estimate a reasonable
	// number of workers for the load.
	nCommits, err := ds.Count(ctx, cq)
	if err != nil {
		return auditedCommits, err
	}
	if nCommits == 0 {
		logging.Infof(ctx, "No relevant commits to audit")
		return auditedCommits, nil
	}
	logging.Infof(ctx, "Auditing %d commits", nCommits)

	// Make the number of workers proportional to the number of commits
	// that need auditing.
	nWorkers := 1 + int(nCommits)/2
	// But make sure they don't exceed a certain limit.
	if nWorkers > MaxWorkers {
		nWorkers = MaxWorkers
	}

	logging.Infof(ctx, "Starting %d workers", nWorkers)
	startAuditWorkers(ctx, ap, wp, nWorkers, repoState.ConfigName)

	// Send audit jobs to workers.
	ds.Run(ctx, cq, func(rc *RelevantCommit) {
		logging.Infof(ctx, "Sending %s to worker pool", rc.CommitHash)
		wp.jobs <- rc
	})
	// Signal that no more jobs will be sent.
	close(wp.jobs)
	// Wait for all workers to finish.
	for i := 0; i < nWorkers; i++ {
		<-wp.workerFinished
	}
	// Read results into a map.
	close(wp.audited)
	for auditedCommit := range wp.audited {
		auditedCommits[auditedCommit.CommitHash] = auditedCommit
	}

	select {
	case <-ctx.Done():
		return auditedCommits, context.DeadlineExceeded
	default:
		return auditedCommits, nil
	}
}

func saveAuditedCommits(ctx context.Context, auditedCommits map[string]*RelevantCommit, cfg *RepoConfig, repoState *RepoState) error {
	// We will read the relevant commits into this slice before modifying
	// them, to ensure that we don't overwrite changes that may have been
	// saved to the datastore between the time the query `cq` above ran and
	// the beginning of the transaction below.
	originalCommits := []*RelevantCommit{}
	for _, auditedCommit := range auditedCommits {
		originalCommits = append(originalCommits, &RelevantCommit{
			CommitHash:   auditedCommit.CommitHash,
			RepoStateKey: auditedCommit.RepoStateKey,
		})
	}

	// We save all the results produced by the workers in a single
	// transaction. We do it this way because there is rate limit of 1 QPS
	// in a single entity group. (All relevant commits for a single repo
	// are contained in a single entity group)
	return ds.RunInTransaction(ctx, func(ctx context.Context) error {
		commitsToPut := make([]*RelevantCommit, 0, len(auditedCommits))
		if err := ds.Get(ctx, originalCommits); err != nil {
			return err
		}
		for _, currentCommit := range originalCommits {
			if auditedCommit, ok := auditedCommits[currentCommit.CommitHash]; ok {
				// Only save those that are still in the
				// auditScheduled state in the datastore to
				// avoid racing a possible parallel run of
				// this handler.
				if currentCommit.Status == auditScheduled {
					commitsToPut = append(commitsToPut, auditedCommit)
				}
			}
		}
		if err := ds.Put(ctx, commitsToPut); err != nil {
			return err
		}
		for _, c := range commitsToPut {
			if c.Status != auditScheduled {
				AuditedCommits.Add(ctx, 1, c.Status.ToShortString(), repoState.ConfigName)
			}
		}
		return nil
	}, nil)
}

// notifyAboutViolations is meant to notify about violations to audit
// policies by calling the notification functions registered for each ruleSet
// that matches a commit in the auditCompletedWithViolation status.
func notifyAboutViolations(ctx context.Context, cfg *RepoConfig, repoState *RepoState, cs *Clients) error {

	cfgk := ds.KeyForObj(ctx, repoState)

	cq := ds.NewQuery("RelevantCommit").Ancestor(cfgk).Eq("Status", auditCompletedWithViolation).Eq("NotifiedAll", false)
	err := ds.Run(ctx, cq, func(rc *RelevantCommit) error {
		errors := []error{}
		var err error
		for ruleSetName, ruleSet := range cfg.Rules {
			if ruleSet.MatchesRelevantCommit(rc) {
				state := rc.GetNotificationState(ruleSetName)
				state, err = ruleSet.NotificationFunction()(ctx, cfg, rc, cs, state)
				if err == context.DeadlineExceeded {
					return err
				} else if err != nil {
					errors = append(errors, err)
				}
				rc.SetNotificationState(ruleSetName, state)
			}
		}
		if len(errors) == 0 {
			rc.NotifiedAll = true
		}
		for _, e := range errors {
			logging.WithError(e).Errorf(ctx, "Failed notification for detected violation on %s.",
				cfg.LinkToCommit(rc.CommitHash))
			NotificationFailures.Add(ctx, 1, "Violation", repoState.ConfigName)
		}
		err = ds.Put(ctx, rc)
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return err
	}

	cq = ds.NewQuery("RelevantCommit").Ancestor(cfgk).Eq("Status", auditFailed).Eq("NotifiedAll", false)
	return ds.Run(ctx, cq, func(rc *RelevantCommit) error {
		err := reportAuditFailure(ctx, cfg, rc, cs)

		if err == nil {
			rc.NotifiedAll = true
			err = ds.Put(ctx, rc)
			if err != nil {
				logging.WithError(err).Errorf(ctx, "Failed to save notification state for failed audit on %s.",
					cfg.LinkToCommit(rc.CommitHash))
				NotificationFailures.Add(ctx, 1, "AuditFailure", repoState.ConfigName)
			}
		} else {
			logging.WithError(err).Errorf(ctx, "Failed to file bug for audit failure on %s.", cfg.LinkToCommit(rc.CommitHash))
			NotificationFailures.Add(ctx, 1, "AuditFailure", repoState.ConfigName)
		}
		return nil
	})
}

// reportAuditFailure is meant to file a bug about a revision that has
// repeatedly failed to be audited. i.e. one or more rules panic on each run.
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
	issueID := int32(0)
	issueID, err = postIssue(ctx, cfg, summary, description, cs, []string{"Tools>Test>Findit>Autorevert"}, []string{"AuditFailure"})
	if err == nil {
		rc.SetNotificationState("AuditFailure", fmt.Sprintf("BUG=%d", issueID))
		// Do not sent further notifications for this commit. This needs
		// to be audited by hand.
		rc.NotifiedAll = true
	}
	return err
}
