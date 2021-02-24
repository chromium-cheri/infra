package cli

import (
	"context"
	"flag"
	"infra/chromeperf/pinpoint"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"

	"cloud.google.com/go/storage"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
)

var resultsURLRegexp = regexp.MustCompile(`https://storage.cloud.google.com/([^/]+)/(.*)$`)

// downloadResultsToDir copies the results associated with the provided job to the dstDir.
// The file that is written is returned.
func downloadResultsToDir(ctx context.Context, dstDir string, job *pinpoint.Job) (string, error) {
	m := resultsURLRegexp.FindStringSubmatch(job.GetResultsUrl())
	if m == nil {
		return "", errors.Reason("unsupported results_url %q: must match %q", job.GetResultsUrl(), resultsURLRegexp).Err()
	}
	bucket, path := m[1], m[2]
	dstFile := filepath.Join(dstDir, filepath.Base(path))

	gcs, err := storage.NewClient(ctx)
	if err != nil {
		return "", errors.Annotate(err, "couldn't connect to Google Cloud Storage (GCS)").Err()
	}
	defer gcs.Close()

	src, err := gcs.Bucket(bucket).Object(path).NewReader(ctx)
	if err != nil {
		return "", errors.Annotate(err, "error requesting %q from bucket %q", bucket, path).Err()
	}
	defer src.Close()

	dst, err := os.Create(dstFile)
	if err != nil {
		return "", errors.Annotate(err, "couldn't create file for downloadResultsToDir").Err()
	}
	_, copyErr := io.Copy(dst, src)
	if closeErr := dst.Close(); copyErr == nil {
		copyErr = closeErr
	}
	if copyErr != nil {
		return "", errors.Annotate(err, "error downloading %q from bucket %q to file %q", bucket, path, dstFile).Err()
	}
	return dstFile, nil
}

type downloadResultsMixin struct {
	resultsDir      string
	downloadResults bool
	openResults     bool
}

// TODO(chowski): if we are actually going to use mixins a lot, probably should
// add some support in the pinpointCommand wrapper type somehow.
func (drm *downloadResultsMixin) RegisterFlags(flags *flag.FlagSet) {
	flags.BoolVar(&drm.downloadResults, "download_results", false, text.Doc(`
		Optional; if set, results are downloaded to the -results_dir.
	`))
	flags.StringVar(&drm.resultsDir, "results_dir", "/tmp", text.Doc(`
		Optional, ignored unless -download_results is set;
		the directory to store results in
	`))
	flags.BoolVar(&drm.openResults, "open_results", false, text.Doc(`
		Optional, ignored unless -download_results is set;
	   if set, the results will automatically be opened in a browser.
		Requires xdg-open to be installed.
	`))
}

func (drm *downloadResultsMixin) Run(ctx context.Context, job *pinpoint.Job) error {
	if !drm.downloadResults || job.GetName() == "" {
		return nil
	}
	if job.GetState() != pinpoint.Job_SUCCEEDED {
		logging.Infof(ctx, "Can't download results: must be in state SUCCEEDED, got %s", job.GetState())
		return nil
	}

	dstFile, err := downloadResultsToDir(ctx, drm.resultsDir, job)
	if err != nil {
		return err
	}
	logging.Infof(ctx, "Downloaded results to %q", dstFile)

	if drm.openResults {
		if err := exec.Command("xdg-open", dstFile).Run(); err != nil {
			logging.Errorf(ctx, "Couldn't open file with xdg-open: %v", err)
		}
	}

	return nil
}
