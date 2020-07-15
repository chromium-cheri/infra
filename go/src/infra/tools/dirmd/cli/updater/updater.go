// Copyright 2020 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package updater

import (
	"context"
	"io/ioutil"
	"path/filepath"

	"cloud.google.com/go/storage"
	"golang.org/x/sync/errgroup"
	"google.golang.org/protobuf/encoding/protojson"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"infra/tools/dirmd"
	dirmdpb "infra/tools/dirmd/proto"
)

// Updater computed metadata from a Chromium checkout and uploads it to GCS.
type Updater struct {
	// ChromiumCheckout is a path to chromium/src.git checkout.
	ChromiumCheckout string

	// GCSBucket is the destination bucket for metadata.
	GCSBucket *storage.BucketHandle

	// LegacyGSBucket is the destination bucket for metadata in legacy format.
	LegacyGCSBucket *storage.BucketHandle

	// OutDir is a path to the directory where to write output files.
	OutDir string
}

// Run updates the metadata stored in GCS.
func (u *Updater) Run(ctx context.Context) error {
	eg, ctx := errgroup.WithContext(ctx)
	eg.Go(func() error {
		return u.runComputed(ctx)
	})
	eg.Go(func() error {
		return u.runLegacyFull(ctx)
	})
	return eg.Wait()
}

func (u *Updater) runComputed(ctx context.Context) error {
	mapping, err := dirmd.ReadMapping(u.ChromiumCheckout, dirmdpb.MappingForm_COMPUTED)
	if err != nil {
		return err
	}

	// Write in legacy format.
	if err := u.writeOutput(ctx, u.LegacyGCSBucket, "component_map.json", toLegacyFormat(mapping)); err != nil {
		return err
	}

	// Write in new format.
	contents, err := protojson.Marshal(mapping.Proto())
	if err != nil {
		return err
	}
	if err := u.writeOutput(ctx, u.GCSBucket, "metadata_computed.json", contents); err != nil {
		return err
	}

	// Write in new format, in reduced form.
	mapping.Reduce()
	if err := u.writeOutput(ctx, u.GCSBucket, "metadata_reduced.json", contents); err != nil {
		return err
	}

	return nil
}

func (u *Updater) runLegacyFull(ctx context.Context) error {
	mapping, err := dirmd.ReadMapping(u.ChromiumCheckout, dirmdpb.MappingForm_FULL)
	if err != nil {
		return err
	}

	return u.writeOutput(ctx, u.LegacyGCSBucket, "component_map_subdirs.json", toLegacyFormat(mapping))
}

func (u *Updater) writeOutput(ctx context.Context, bucket *storage.BucketHandle, name string, contents []byte) error {
	if u.OutDir != "" {
		if err := u.writeOutputFile(ctx, name, contents); err != nil {
			return err
		}
	}

	if bucket != nil {
		if err := upload(ctx, bucket.Object(name), contents); err != nil {
			return errors.Annotate(err, "failed to upload to GCS").Err()
		}
	}

	return nil
}

func (u *Updater) writeOutputFile(ctx context.Context, name string, data []byte) error {
	fullPath := filepath.Join(u.OutDir, name)
	if err := ioutil.WriteFile(fullPath, data, 0666); err != nil {
		return err
	}
	logging.Infof(ctx, "wrote %s", fullPath)
	return nil
}

func upload(ctx context.Context, obj *storage.ObjectHandle, data []byte) error {
	ctx, cancel := context.WithCancel(ctx)
	w := obj.NewWriter(ctx)
	defer func() {
		w.Close()
		cancel()
	}()
	if _, err := w.Write(data); err != nil {
		cancel() // cancel writing before closing
		return err
	}

	logging.Infof(ctx, "wrote gs://%s/%s", obj.BucketName(), obj.ObjectName())
	return nil
}
