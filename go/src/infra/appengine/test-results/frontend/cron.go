// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"time"

	"golang.org/x/net/context"

	"infra/appengine/test-results/model"

	"github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/server/router"
)

const (
	// timeToStoreFiles is the time after which files are deleted.
	timeToStoreFiles = 24 * 365 * time.Hour // 1 year
)

func deleteFiles(ctx context.Context, files *[]*model.TestFile) {
	logging.Infof(ctx, "Deleting %d TestFile entities", len(*files))
	if err := datastore.Delete(ctx, *files); err == nil {
		*files = make([]*model.TestFile, 0, 500)
	} else {
		logging.WithError(err).Warningf(ctx, "Failed to delete entities")
	}
}

func deleteOldResultsHandler(rc *router.Context) {
	ctx := rc.Context

	storageHorizon := time.Now().Add(-timeToStoreFiles).UTC()
	q := datastore.NewQuery("TestFile").Lt("date", storageHorizon)
	filesToDelete := make([]*model.TestFile, 0, 500)
	err := datastore.Run(ctx, q, func(tf *model.TestFile) error {
		keys := append(tf.DataKeys, tf.OldDataKeys...)
		if len(keys) > 0 {
			logging.Infof(
				ctx, "Scheduling a task to delete %d data keys owned by TestFile %d",
				len(keys), tf.ID)
			if err := deleteKeys(ctx, keys); err != nil {
				return err
			}
		}

		if len(filesToDelete) >= 500 {
			deleteFiles(ctx, &filesToDelete)
		}

		filesToDelete = append(filesToDelete, tf)
		return nil
	})

	if err == nil {
		if len(filesToDelete) > 0 {
			logging.Infof(ctx, "Deleting %d TestFile entities", len(filesToDelete))
			deleteFiles(ctx, &filesToDelete)
		}
	}
}
