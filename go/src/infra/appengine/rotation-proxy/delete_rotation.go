// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"time"

	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/gae/service/datastore"
)

// DeleteOldRotations is called in a cron job.
// It is to delete old rotation
func DeleteOldRotations(ctx context.Context) error {
	logging.Infof(ctx, "Delete old rotations")
	// TODO (nqmtuan): Implement this after the last updated field is populated.
	// Delete entities with last updated field before 7 days ago.
	// It includes old entities with last updated field never being set.
	threshold := clock.Now(ctx).Add(-time.Hour * 24 * 7)
	q := datastore.NewQuery("Rotation").Lt("last_updated", threshold)
	rotations := []*Rotation{}
	err := datastore.GetAll(ctx, q, &rotations)
	if err != nil {
		return errors.Annotate(err, "get all rotations").Err()
	}

	for _, rotation := range rotations {
		logging.Infof(ctx, "Deleting rotation %s", rotation.Name)
	}

	// Uncomment this after verifying the log is correct.
	// err = datastore.Delete(ctx, rotations)
	// if err != nil {
	// 	return errors.Annotate(err, "delete from datastore").Err()
	// }
	return nil
}
