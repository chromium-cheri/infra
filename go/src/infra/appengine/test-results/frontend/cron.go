// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"time"

	"infra/appengine/test-results/model"

	"github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/common/sync/parallel"
	"github.com/luci/luci-go/server/router"
)

const (
	// timeToStoreFiles is the time after which files are deleted.
	timeToStoreFiles = 24 * 365 * time.Hour // 1 year
)

func deleteOldResultsHandler(rc *router.Context) {
	ctx := rc.Context

	storageHorizon := time.Now().Add(-timeToStoreFiles).UTC()
	q := datastore.NewQuery("TestFile").Lt("date", storageHorizon)
	parallel.RunMulti(ctx, 50, func(mr parallel.MultiRunner) error {
		return mr.RunMulti(func(taskC chan<- func() error) {
			// Buffer the channel to two batch deletions to ensure that we are not
			// sending keys faster than we can schedule deletion tasks.
			keyCh := make(chan *datastore.Key, 1000)
			done := make(chan bool)

			go func() {
				keys := make([]*datastore.Key, 0, 500)
				for {
					key, more := <-keyCh
					if key != nil {
						keys = append(keys, key)
					}

					if !more || len(keys) >= 500 {
						keys2 := keys
						taskC <- func() error {
							logging.Infof(ctx, "Deleting %d entities", len(keys2))
							if err := datastore.Delete(ctx, keys2); err != nil {
								// It may happen that a TestFile entity has been deleted, while
								// DataEntry entities referenced from it are not, which may
								// result in dangling entities that we can not delete safely.
								// Since this should not happen frequently, we are okay just
								// logging a warning here and ignoring them. Also we are now
								// adding a timestamp to all new DataEntries entities and in
								// approximately 1 year we'll be able to detect all entities
								// without a timestamp as dangling and remove them. See
								// https://crbug.com/741236 for more details.
								logging.WithError(err).Warningf(
									ctx, "failed to delete some entities")
							}
							return nil
						}
						keys = make([]*datastore.Key, 0, 500)
					}

					if !more {
						done <- true
						return
					}
				}
			}()

			progress := false
			err := datastore.Run(ctx, q, func(tf *model.TestFile) {
				for _, dataKey := range tf.DataKeys {
					keyCh <- dataKey
				}
				keyCh <- datastore.KeyForObj(ctx, tf)
				progress = true
			})

			if err != nil && !progress {
				// Normally the error would be datastore timeout from the Run operation
				// and we should not log it because we'll simply continue deleting
				// entities in the next cron job run. However, if for some chance
				// nothing got deleted before we've received the error, it may mean we
				// are not making progress and thus should log an error.
				logging.WithError(err).Errorf(ctx, "no progress was made")
			}

			close(keyCh)
			<-done
		})
	})

}
