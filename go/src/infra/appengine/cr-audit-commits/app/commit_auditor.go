// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"net/http"

	"golang.org/x/net/context"

	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/api/gerrit"
	"go.chromium.org/luci/common/api/gitiles"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"
)

const (
	// MaxWorkers is how many worker threads to spawn. There's nothing
	// special about 16, but it seems like a reasonable number of threads
	// to share a cpu while waiting for i/o.
	MaxWorkers = 16
	// MaxCommits is 10 commits per thread. To keep the life of the cron job
	// short. It is unlikely that we'll ever have to audit more than this
	// many commits in a single run of the cron job.
	MaxCommits = 160
)

// To send tasks to the worker threads.
var jobs chan *RelevantCommit

// To receive results from the worker threads.
var audited chan *RelevantCommit

// Every worker is guaranteed to signal this channel.
var workerFinished chan bool

// But only those that finish cleanly will signal this one.
var finishedCleanly chan bool

// These read-only globals are meant to be read by the threads.
var rules []AccountRules
var baseRepoURL string

// CommitAuditor is a handler meant to be periodically run to get all commits
// designated by the CommitScanner handler as needing to be audited.
//
// It expects the 'repo' form parameter to contain the name of a configured
// repository.
//
// Using a pool of worker threads it will execute a list of rules, gather the
// results and update the RelevantCommit entries in the datastore inside a
// transaction.
func CommitAuditor(rc *router.Context) {
	ctx, resp, req := rc.Context, rc.Writer, rc.Request
	repo := req.FormValue("repo")
	cfg := &RepoConfig{Name: repo}
	if err := ds.Get(ctx, cfg); err != nil {
		http.Error(resp, err.Error(), 500)
		return
	}
	baseRepoURL = cfg.BaseRepoURL
	cfgk, err := ds.KeyForObjErr(ctx, cfg)
	if err != nil {
		http.Error(resp, err.Error(), 500)
		return
	}

	gi, err := getGitilesClient(ctx)
	if err != nil {
		http.Error(resp, err.Error(), 500)
		return
	}
	// Re-use the authenticated transport that getGitilesClient has.
	ge, err := gerrit.NewClient(gi.Client, cfg.GerritURL)
	if err != nil {
		http.Error(resp, err.Error(), 500)
		return
	}
	ap := AuditParams{
		GitilesClient: gi,
		GerritClient:  ge,
		RepoCfg:       cfg,
	}
	cq := ds.NewQuery("RelevantCommit").Ancestor(cfgk).Eq("Status", auditScheduled).Limit(MaxCommits)
	rules = RuleMap[repo]
	startAuditWorkers(ctx, ap)
	// Send audit jobs to workers.
	ds.Run(ctx, cq, scheduleAudit)
	// Signal that no more jobs will be sent.
	close(jobs)
	// Wait for all workers to finish.
	for i := 0; i < MaxWorkers; i++ {
		<-workerFinished
	}
	// We will read the relevant commits into this slice before modifying
	// them, to ensure that we don't overwrite changes that may have been
	// saved to the datastore between the time the query `cq` above ran and
	// the beginning of the transaction below.
	originalCommits := []*RelevantCommit{}
	// Read results into a map.
	auditedCommits := make(map[string]*RelevantCommit)
	close(audited)
	for rc := range audited {
		auditedCommits[rc.CommitHash] = rc
		originalCommits = append(originalCommits, &RelevantCommit{CommitHash: rc.CommitHash, RepoConfigKey: rc.RepoConfigKey})
	}

	// We save all the results produced by the workers in a single
	// transaction. We do it this way because there is rate limit of 1 QPS
	// in a single entity group. (All relevant commits for a single repo
	// are contained in a single entity group)
	err = ds.RunInTransaction(ctx, func(ctx context.Context) error {
		commitsToPut := make([]*RelevantCommit, len(auditedCommits))
		if err = ds.Get(ctx, originalCommits); err != nil {
			return err
		}
		for _, currentCommit := range originalCommits {
			if auditedCommit, ok := auditedCommits[currentCommit.CommitHash]; ok {
				// Only save those that are still in the
				// auditScheduled state.
				if currentCommit.Status == auditScheduled {
					currentCommit.Status = auditCompleted
					// TODO(robertocn): Increment a metric
					// based on this result
					currentCommit.Result = auditedCommit.Result
					commitsToPut = append(commitsToPut, currentCommit)
				}
			}
		}
		if err = ds.Put(ctx, commitsToPut); err != nil {
			return err
		}
		return nil
	}, nil)

	if err != nil {
		http.Error(resp, err.Error(), 500)
	} else if len(finishedCleanly) != MaxWorkers {
		http.Error(resp, "At least one of the audit workers did not finish cleanly", 500)
	}
}

// scheduleAudit gets run by datastore for each entity in the query's result.
func scheduleAudit(rc *RelevantCommit) {
	jobs <- rc
}

// Initialize the channels and spawn the threads.
func startAuditWorkers(ctx context.Context, ap AuditParams) {
	jobs = make(chan *RelevantCommit, MaxCommits)
	audited = make(chan *RelevantCommit, MaxCommits)
	workerFinished = make(chan bool, MaxWorkers)
	finishedCleanly = make(chan bool, MaxWorkers)
	for i := 0; i < MaxWorkers; i++ {
		go audit(ctx, i, ap)
	}
}

// This is the main goroutine for each auditing thread.
func audit(ctx context.Context, n int, ap AuditParams) {
	defer func() { workerFinished <- true }()
	// Each thread gets its own client.
	g, err := getGitilesClient(ctx)
	if err == nil {
		for job, hasJobs := <-jobs; hasJobs; {
			runRules(ctx, job, g, ap)
		}
		finishedCleanly <- true
	}
}

// The worker threads call this for each commit.
//
// It will run each rule on the commit, aggregate the results save them to the
// datastore entity and finally write it to the audited channel for a
// transaction to persist it when all workers are done.
//
// It swallows any panic, only logging an error in order to move to the next
// commit.
func runRules(ctx context.Context, rc *RelevantCommit, g *gitiles.Client, ap AuditParams) {
	defer func() {
		r := recover()
		if r != nil {
			//TODO(robertocn): Increment a metric to keep track of
			//these panics.
			logging.Errorf(ctx, "Some rule panicked while auditing %s with message: %s", rc.CommitHash, r)
		}
	}()

	for _, rs := range rules {
		switch rs.Account {
		case rc.CommitterAccount, rc.AuthorAccount:
			ap.TriggeringAccount = rs.Account
			for _, f := range rs.Funcs {
				rc.Result = append(rc.Result, f(ctx, &ap, rc))
			}
		}
	}
	audited <- rc
}
