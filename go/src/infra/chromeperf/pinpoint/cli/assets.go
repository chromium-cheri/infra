// Copyright 2021 The Chromium Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cli

import (
	"context"
	"infra/chromeperf/pinpoint"
	"io"
	"io/ioutil"
	"os"
	"path/filepath"

	"cloud.google.com/go/storage"
	"go.chromium.org/luci/common/errors"
	//"go.chromium.org/luci/client/downloader"
	//"go.chromium.org/luci/common/isolatedclient"
)

// downloadResultsToDir copies the results associated with the provided job to the dstDir.
// The file that is written is returned.
func downloadAssetsToDir(ctx context.Context, gcs *storage.Client, dstDir string, result *pinpoint.ResultFile) (string, error) {
	//isolatedclient.NewClient(url, isolatedclient.WithNamespace(namespace))
	bucket, path := result.GcsBucket, result.Path
	dstFile := filepath.Join(dstDir, filepath.Base(path))
	if _, err := os.Stat(dstFile); !os.IsNotExist(err) {
		return "", errors.Reason("cannot download result to %v: that file already exists", dstFile).Err()
	}

	src, err := gcs.Bucket(bucket).Object(path).NewReader(ctx)
	if err != nil {
		return "", errors.Annotate(err, "error requesting gs://%v/%v", bucket, path).Err()
	}
	defer src.Close()

	tmp, err := ioutil.TempFile("", filepath.Base(path))
	if err != nil {
		return "", err
	}
	// On early error, make sure to clean up after ourselves; these will error
	// out if things are successful, but that shouldn't cause a problem.
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	if _, err := io.Copy(tmp, src); err != nil {
		return "", errors.Annotate(err, "error downloading gs://%v/%v to file %q", bucket, path, tmp.Name()).Err()
	}
	if err := tmp.Close(); err != nil {
		return "", errors.Annotate(err, "error flushing %v", tmp.Name()).Err()
	}
	if err := os.Rename(tmp.Name(), dstFile); err != nil {
		return "", err
	}
	return dstFile, nil
}
