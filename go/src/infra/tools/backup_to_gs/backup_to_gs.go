package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/common/logging/gologger"
	"github.com/luci/luci-go/common/tsmon"
	"github.com/luci/luci-go/common/tsmon/field"
	"github.com/luci/luci-go/common/tsmon/metric"
	"github.com/luci/luci-go/common/tsmon/target"
	"github.com/luci/luci-go/common/tsmon/types"
)

const tarCommand = "/bin/tar"

var (
	dir    string
	bucket string
	dest   string
)

var (
	runDuration = metric.NewFloat("backups/duration",
		"Time taken to run the backups",
		&types.MetricMetadata{Units: types.Seconds},
		field.String("dir"))
	archiveSize = metric.NewInt("backups/archive_size",
		"Size in bytes of the archive",
		&types.MetricMetadata{Units: types.Bytes},
		field.String("dir"))
	success = metric.NewBool("backups/success",
		"Whether or not the backup completed successfully",
		&types.MetricMetadata{},
		field.String("dir"))
)

func newGSWriter(ctx context.Context, bucket, name string) (*storage.Writer, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		logging.Errorf(ctx, "Failed to create new GCS client: %v", err)
		return nil, err
	}

	bkt := client.Bucket(bucket)
	obj := bkt.Object(name)

	return obj.NewWriter(ctx), nil
}

func runTar(ctx context.Context, dir string, extraFiles *io.PipeReader, out io.WriteCloser, errorChan chan<- error) {
	var err error

	defer func() {
		if err != nil {
			errorChan <- err
		}

		if outErr := out.Close(); outErr != nil {
			logging.Errorf(ctx, "Failed to close output stream: %v", outErr)
			errorChan <- outErr
			err = outErr
		}

		if err != nil {
			extraFiles.CloseWithError(err)
		} else if err := extraFiles.Close(); err != nil {
			logging.Errorf(ctx, "Failed to close output stream: %v", err)
			errorChan <- err
		}

		errorChan <- nil
	}()

	tarArgs := []string{
		"-cjv", // create a new archive, bzip2 compression, verbose output
		"--exclude-tag-all=.git", // ignore directories containing .git
		"--files-from=-",         // read list of file targets from stdin
		dir,
	}
	tarCmd := exec.CommandContext(ctx, tarCommand, tarArgs...)
	tarCmd.Stdin = extraFiles
	tarCmd.Stdout = out

	err = tarCmd.Run()
}

func registerFlags(fs *flag.FlagSet) {
	fs.StringVar(&dir, "dir", "", "Directory to backup")
	fs.StringVar(&bucket, "bucket", "", "Bucket where backup should be stored")
	fs.StringVar(&dest, "dest", "",
		"Name of object to create in GCS ('.tar.bz2' will be appended "+
			"automatically if absent). Defaults to value of <dir> flag.")
}

func main() {

	// Initialise flags, logging and ts-mon
	fs := flag.NewFlagSet("", flag.ExitOnError)

	registerFlags(fs)

	tsmonFlags := tsmon.NewFlags()
	tsmonFlags.Flush = tsmon.FlushManual
	tsmonFlags.Target.TargetType = target.TaskType
	tsmonFlags.Target.TaskServiceName = "backups"
	tsmonFlags.Target.TaskJobName = "the_hostname"
	tsmonFlags.Register(fs)

	loggingConfig := logging.Config{Level: logging.Info}
	loggingConfig.AddFlags(fs)

	fs.Parse(os.Args[1:])
	if dest == "" {
		dest = dir
	}
	if !strings.HasSuffix(dest, ".tar.bz2") {
		dest += ".tar.bz2"
	}

	ctx := context.Background()
	ctx = gologger.StdConfig.Use(ctx)
	ctx = loggingConfig.Set(ctx)

	if err := tsmon.InitializeFromFlags(ctx, &tsmonFlags); err != nil {
		panic(fmt.Sprintf("Failed to initialize tsmon: %v", err))
	}
	defer tsmon.Shutdown(ctx)

	// Time the duration of this backup run and send to monitoring
	start := time.Now()
	defer func() {
		runDuration.Set(ctx, time.Since(start).Seconds(), dir)
		if err := tsmon.Flush(ctx); err != nil {
			logging.Errorf(ctx, "Failed to flush tsmon: %v", err)
		}
	}()

	// Make sub-context that will be passed to members of the main backup pipeline
	// cancelCtx() is used to shutdown all members of the pipeline.
	ctx, cancelCtx := context.WithCancel(context.Background())
	defer cancelCtx()

	logging.Infof(ctx, "Backing up dir '%s' to bucket '%s' using name '%s'",
		dir, bucket, dest)

	gsWriter, err := newGSWriter(ctx, bucket, dest)
	if err != nil {
		panic(fmt.Sprintf("Failed to create new GCS client: %v", err))
	}
	defer func() {
		if err := gsWriter.Close(); err != nil {
			logging.Errorf(ctx, "Failed to close GCS client: %v", err)
		} else { // err is nil
			archiveSize.Set(ctx, gsWriter.Attrs().Size)
			if err := tsmon.Flush(ctx); err != nil {
				logging.Errorf(ctx, "Failed to flush tsmon: %v", err)
			}
		}
	}()

	// errorChan is written to by all three goroutines below
	// In addition to any actual errors written to errorChan,
	// each goroutine will send a single nil when they exit.
	// The goroutines must never send more than one nil.
	errorChan := make(chan error)

	// Find git dirs
	gitDirsOutputChan := make(chan string, 10)
	go findGitDirs(ctx, dir, gitDirsOutputChan, errorChan)

	// Find changed files in git dirs
	extraPathsReader, extraPathsWriter := io.Pipe()
	go streamGitChangedFiles(ctx, gitDirsOutputChan, extraPathsWriter,
		errorChan)

	// tar up everything in dir and send to 'gsWriter'
	// Exclude .git directories, but include any filepaths read from
	// 'extraPathsReader'
	go runTar(ctx, dir, extraPathsReader, gsWriter, errorChan)

	// Wait for completion of all goroutines.
	// Any errors from any goroutine cause the context to be cancelled.
	// A value of nil on the error channel indicates that one of the goroutines
	// has finished.
	// Iteration continues until all 'nil' values have been received
	ok := true
	for nilCount := 0; nilCount < 3; {
		if err := <-errorChan; err != nil {
			logging.Errorf(ctx, "Error returned by a goroutine: %v", err)
			cancelCtx()
			ok = false
		} else {
			nilCount++
		}
	}

	success.Set(ctx, ok, dir)
	if err := tsmon.Flush(ctx); err != nil {
		logging.Errorf(ctx, "Failed to flush tsmon: %v", err)
	}

	logging.Infof(ctx, "Finished backup run for dir '%s': Success = %t", dir, ok)
}
