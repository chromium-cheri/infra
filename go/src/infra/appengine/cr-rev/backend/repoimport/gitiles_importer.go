// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package repoimport

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"sync"
	"time"

	"infra/appengine/cr-rev/backend/gitiles"
	"infra/appengine/cr-rev/common"
	"infra/appengine/cr-rev/config"
	"infra/appengine/cr-rev/models"

	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/logging"
	gitilesProto "go.chromium.org/luci/common/proto/gitiles"
	"go.chromium.org/luci/gae/service/datastore"
)

const (
	gitilesLogPageSize  = 1000
	leaseUpdateDuration = 10 * time.Minute
)

var defaultRefsPaths = []string{
	"refs/heads",
}

type gitilesImporter struct {
	gitiesClient gitilesProto.GitilesClient
	doc          *models.Repository
	repo         common.GitRepository
	config       *config.Repository
	// importedBranches keys are git refs
	importedRefs map[string]struct{}
	// importedCommits keys are git commit hashes
	importedCommits map[string]struct{}
}

// newGitilesImporter initializes gitilesImporter struct and returns its
// pointer.
func newGitilesImporter(ctx context.Context, repo common.GitRepository) importer {
	return &gitilesImporter{
		gitiesClient: gitiles.GetClient(ctx),
		doc: &models.Repository{
			ID: models.RepoID{
				Host:       repo.Host,
				Repository: repo.Name,
			},
		},
		repo:            repo,
		config:          repo.Config,
		importedRefs:    make(map[string]struct{}),
		importedCommits: make(map[string]struct{}),
	}
}

// Run starts import of desired repository. It first acquires a lease which is
// stored in datastore. If successful, it periodically refreshes the lease
// (repoLockUpdateDuration). If the datastore document has changed in any way
// (another process, manually), the lease is considered no longer valid and
// error will be returned.
// Importer will import all desired refs, as defined in repo.config.Refs.
func (imp *gitilesImporter) Run(ctx context.Context) error {
	logging.Infof(ctx, "Running import for: %s/%s", imp.doc.ID.Host, imp.doc.ID.Repository)

	clk := clock.Get(ctx)
	refsPaths := defaultRefsPaths
	if imp.config != nil && len(imp.config.Refs) > 0 {
		refsPaths = imp.config.Refs
	}
	err := imp.acquireLease(ctx)
	if err != nil {
		return err
	}
	logging.Debugf(ctx, "Lock acquired, running import of %s/%s", imp.repo.Host, imp.repo.Name)

	err = imp.withLease(ctx, func(ctx context.Context) error {
		return imp.scanRefsPaths(ctx, refsPaths)
	})
	if err != nil {
		datastore.Delete(ctx, imp.doc)
		return err
	}

	// Indexing is completed, so stop goroutine for refreshing lock.
	imp.doc.SetIndexingCompleted(clk.Now().UTC().Round(time.Millisecond))
	datastore.Put(ctx, imp.doc)
	return nil
}

func (imp *gitilesImporter) withLease(ctx context.Context, f func(ctx context.Context) error) error {
	clk := clock.Get(ctx)
	// Wait for go routine to finish before returning result
	wg := sync.WaitGroup{}
	wg.Add(1)
	defer wg.Wait()

	cctx, cancel := context.WithCancel(ctx)
	defer cancel()

	go func() {
		// Refresh lock periodically, and check ownership.
		defer wg.Done()
		timer := clk.NewTimer(ctx)
		timer.Reset(leaseUpdateDuration)
		for {
			select {
			case <-cctx.Done():
				return
			case <-timer.GetC():
				err := imp.refreshLease(cctx)
				if err != nil {
					logging.WithError(err).Errorf(ctx, "Datastore repository state is not expected")
					cancel()
					return
				}
				timer.Reset(leaseUpdateDuration)
			}
		}
	}()
	return f(cctx)
}

// acquireLease attempts to acquire a lease which is stored in Datastore. If
// there is already an active lease, such lease may be broken only if stale
// (not renewed in deadline).
func (imp *gitilesImporter) acquireLease(ctx context.Context) error {
	clk := clock.Get(ctx)
	return datastore.RunInTransaction(ctx, func(ctx context.Context) error {
		if err := datastore.Get(ctx, imp.doc); err != nil && err != datastore.ErrNoSuchEntity {
			return fmt.Errorf("error reading from datastore: %w", err)
		}
		now := clk.Now().UTC().Round(time.Millisecond)
		if !imp.doc.FullScanLastRun.IsZero() && !imp.doc.IsFullScanStalled(now) {
			return errors.New("the repository is scanned by another process")
		}
		imp.doc.FullScanLastRun, imp.doc.FullScanLeaseStartTime = now, now
		imp.doc.FullScanLeaseHostname = os.Getenv("GAE_INSTANCE")
		if err := datastore.Put(ctx, imp.doc); err != nil {
			return fmt.Errorf("error writing to datastore: %w", err)
		}
		return nil
	}, nil)
}

// refreshLease attempts to extend the lease. If the document is modified by
// external process, the lease won't be renewed and error will be returned.
func (imp *gitilesImporter) refreshLease(ctx context.Context) error {
	clk := clock.Get(ctx)
	dst := models.Repository{
		ID: imp.doc.ID,
	}

	return datastore.RunInTransaction(ctx, func(ctx context.Context) error {
		if err := datastore.Get(ctx, &dst); err != nil {
			return err
		}
		if !reflect.DeepEqual(*imp.doc, dst) {
			return errors.New("some other process claimed the lock, aborting import")
		}
		imp.doc.FullScanLastRun = clk.Now().UTC().Round(time.Millisecond)
		return datastore.Put(ctx, imp.doc)
	}, nil)

}

// scanRefsPaths returns a list of revisions of all references that match
// refsPaths.
func (imp *gitilesImporter) scanRefsPaths(ctx context.Context, refsPaths []string) error {
	revsToScan := []string{}
	for _, refsPath := range refsPaths {
		in := &gitilesProto.RefsRequest{
			Project:  imp.doc.ID.Repository,
			RefsPath: refsPath,
		}

		out, err := imp.gitiesClient.Refs(ctx, in)
		if err != nil {
			return err
		}
		logging.Infof(ctx, "Found %d branches in %s/%s",
			len(out.GetRevisions()), imp.doc.ID.Host, imp.doc.ID.Repository)
		for ref, rev := range out.GetRevisions() {
			if rev == "" {
				logging.Warningf(ctx, "Reference %s points to empty commit in %s/%s", ref, imp.doc.ID.Host, imp.doc.ID.Repository)
				continue
			}
			revsToScan = append(revsToScan, rev)
		}
	}

	logging.Infof(ctx, "Collected %d revisions from branches in %s/%s",
		len(revsToScan), imp.doc.ID.Host, imp.doc.ID.Repository)
	for _, rev := range revsToScan {
		err := imp.traverseRev(ctx, rev)
		if err != nil {
			return err
		}
	}
	return nil
}

// traverseRev traverses desired revision and persists commits to Datastore.
// All visited revisions by this importer are stored in-memory. If revisions is
// found in memory while traversing, it means some previous traversal has seen
// this path. In that case, we can stop traversal.
func (imp *gitilesImporter) traverseRev(ctx context.Context, ref string) error {
	logging.Infof(ctx, "Scanning ref %s of %s/%s/",
		ref, imp.doc.ID.Host, imp.doc.ID.Repository)
	in := &gitilesProto.LogRequest{
		Project:    imp.doc.ID.Repository,
		Committish: ref,
		PageSize:   gitilesLogPageSize,
	}
	wg := sync.WaitGroup{}

	for done := false; !done; {
		resp, err := imp.gitiesClient.Log(ctx, in)
		if err != nil {
			return fmt.Errorf("error querying Gitiles: %w", err)
		}

		logging.Infof(ctx, "Found %d commits in %s/%s, ref: %s",
			len(resp.GetLog()), imp.doc.ID.Host, imp.doc.ID.Repository, ref)

		commits := []*common.GitCommit{}
		for _, log := range resp.GetLog() {
			commit := common.GitCommit{
				Repository:    imp.repo,
				CommitMessage: log.GetMessage(),
				Hash:          log.GetId(),
			}
			if _, ok := imp.importedCommits[commit.ID()]; ok {
				// We already imported this commit, and
				// therefore all parent commits.
				done = true
				break
			}
			commits = append(commits, &commit)
			imp.importedCommits[commit.ID()] = struct{}{}
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			imp.persist(ctx, commits)
		}()

		if resp.GetNextPageToken() == "" {
			done = true
		} else {
			in.PageToken = resp.GetNextPageToken()
		}
	}
	wg.Wait()
	return nil
}

// persist converts list of commits to Datastore structs and stores them in
// Datastore.
func (imp *gitilesImporter) persist(ctx context.Context, commits []*common.GitCommit) {
	docs := make([]*models.Commit, len(commits), len(commits))
	for i, commit := range commits {
		docs[i] = &models.Commit{
			ID:            commit.ID(),
			CommitHash:    commit.Hash,
			CommitMessage: commit.CommitMessage,
			Host:          commit.Repository.Host,
			Repository:    commit.Repository.Name,
		}
		position, err := commit.GetPositionNumber()
		switch err {
		case nil:
			docs[i].PositionRef = position.Name
			docs[i].PositionNumber = position.Number
		case common.ErrNoPositionFooter:
			logging.Infof(ctx, "No position footer for commit: %s", docs[i].ID)
		case common.ErrInvalidPositionFooter:
			logging.Warningf(ctx, "Malformed position footer for commit: %s", docs[i].ID)
		}
	}
	datastore.Put(ctx, docs)
}
