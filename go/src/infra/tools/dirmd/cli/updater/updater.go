// Copyright 2020 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package updater

import (
	"context"
	"io/ioutil"
	"path/filepath"

	"cloud.google.com/go/storage"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"golang.org/x/sync/errgroup"

	"infra/tools/dirmd"
	dirmdpb "infra/tools/dirmd/proto"
)

// Updater computed metadata from a Chromium checkout and uploads it to GCS.
type Updater struct {
	// ChromiumCheckout is a path to chromium/src.git checkout.
	ChromiumCheckout string

	// LegacyGSBucket is the destination GSBucket for legacy files.
	LegacyGCSBucket *storage.BucketHandle

	// OutDir is a path to the directory where to write output files
	// in addition to writing to uploading to the cloud.
	OutDir string
}

// Run updates the metadata stored in GCS.
func (u *Updater) Run(ctx context.Context) error {
	eg, ctx := errgroup.WithContext(ctx)
	eg.Go(func() error {
		return u.runLegacy(ctx, "component_map.json", dirmdpb.MappingForm_COMPUTED)
	})
	eg.Go(func() error {
		return u.runLegacy(ctx, "component_map_subdirs.json", dirmdpb.MappingForm_FULL)
	})
	return eg.Wait()
}

func (u *Updater) runLegacy(ctx context.Context, name string, form dirmdpb.MappingForm) error {
	mapping, err := dirmd.ReadMapping(u.ChromiumCheckout, form)
	if err != nil {
		return err
	}

	legacyData := toLegacyFormat(mapping)
	if u.OutDir != "" {
		fullPath := filepath.Join(u.OutDir, name)
		if err := ioutil.WriteFile(fullPath, legacyData, 0666); err != nil {
			return err
		}
		logging.Infof(ctx, "wrote %s", fullPath)
	}

	if u.LegacyGCSBucket != nil {
		obj := u.LegacyGCSBucket.Object(name)
		writerCtx, cancelWriting := context.WithCancel(ctx)
		defer cancelWriting()
		w := obj.NewWriter(writerCtx)
		defer func() {
			w.Close()
			cancelWriting()
		}()
		if _, err := w.Write(legacyData); err != nil {
			cancelWriting() // cancel writing before closing
			return errors.Annotate(err, "failed to write to GCS").Err()
		}
		logging.Infof(ctx, "wrote gs://%s/%s", obj.BucketName(), obj.ObjectName())
	}

	return nil
}
