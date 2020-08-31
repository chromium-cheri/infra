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

	"infra/appengine/cr-rev/common"
	"infra/appengine/cr-rev/models"

	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/gae/service/datastore"
)

type leaser struct {
	repo common.GitRepository
	doc  *models.Repository
}

func newLeaser(repo common.GitRepository) *leaser {
	return &leaser{
		repo: repo,
		doc: &models.Repository{
			ID: models.RepoID{
				Host:       repo.Host,
				Repository: repo.Name,
			},
		},
	}
}

func (imp *leaser) WithLease(ctx context.Context, f func(ctx context.Context) error) error {
	err := imp.acquireLease(ctx)
	if err != nil {
		return err
	}
	logging.Debugf(ctx, "Lock acquired, running import of %s/%s", imp.repo.Host, imp.repo.Name)
	// Wait for go routine to finish before returning result
	wg := sync.WaitGroup{}
	wg.Add(1)

	cctx, cancel := context.WithCancel(ctx)

	go func() {
		// Refresh lock periodically, and check ownership.
		defer wg.Done()
		timer := clock.Get(ctx).NewTimer(ctx)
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
	err = f(cctx)
	cancel()
	wg.Wait()

	if err != nil {
		datastore.Delete(ctx, imp.doc)
		return err
	}

	// Indexing is completed, so stop goroutine for refreshing lock.
	imp.doc.SetIndexingCompleted(clock.Get(ctx).Now().UTC().Round(time.Millisecond))
	return datastore.Put(ctx, imp.doc)
}

// acquireLease attempts to acquire a lease which is stored in Datastore. If
// there is already an active lease, such lease may be broken only if stale
// (not renewed in deadline).
func (imp *leaser) acquireLease(ctx context.Context) error {
	return datastore.RunInTransaction(ctx, func(ctx context.Context) error {
		if err := datastore.Get(ctx, imp.doc); err != nil && err != datastore.ErrNoSuchEntity {
			return fmt.Errorf("error reading from datastore: %w", err)
		}
		now := clock.Get(ctx).Now().UTC().Round(time.Millisecond)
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
func (imp *leaser) refreshLease(ctx context.Context) error {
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
		imp.doc.FullScanLastRun = clock.Get(ctx).Now().UTC().Round(time.Millisecond)
		return datastore.Put(ctx, imp.doc)
	}, nil)

}
