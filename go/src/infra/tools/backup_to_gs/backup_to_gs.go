package main

import (
	"context"
	"flag"
	"io"
	"log"
	"os/exec"

	"cloud.google.com/go/storage"
)

const tarCommand = "/bin/tar"

var (
	dir      = flag.String("dir", "", "Directory to backup")
	bucket   = flag.String("bucket", "", "Bucket where backup should be stored")
	destName = flag.String("dest", "", "Name of object in GCS ('.tar.bzip2' will be appended automatically)")
)

func newGSWriter(ctx context.Context, bucket, name string) (*storage.Writer, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, err
	}

	bkt := client.Bucket(bucket)
	obj := bkt.Object(name)

	return obj.NewWriter(ctx), nil
}

func runTar(ctx context.Context, extraFiles io.ReadCloser, out io.WriteCloser, errorChan chan error) {
	defer func() {
		out.Close()
		extraFiles.Close()
		close(errorChan)
	}()

	tarArgs := []string{
		"-cjv", // create a new archive, bzip2 compression, verbose output
		"--exclude-tag-all=.git", // ignore directories containing .git
		"--files-from=-",         // read list of file targets from stdin
		*dir,
	}
	tarCmd := exec.CommandContext(ctx, tarCommand, tarArgs...)
	tarCmd.Stdin = extraFiles
	tarCmd.Stdout = out

	errorChan <- tarCmd.Run()

}

func main() {
	flag.Parse()
	log.Printf("Backing up dir '%s' to bucket '%s'.\n", *dir, *bucket)

	ctx, cancelCtx := context.WithCancel(context.Background())
	gsWriter, err := newGSWriter(ctx, *bucket, *destName+".tar.bzip2")
	if err != nil {
		log.Fatalf("error while creating new gspipe: '%s'\n", err)
	}

	defer func() {
		if err := gsWriter.Close(); err != nil {
			log.Fatalf("error while closing gspipe - '%s'\n", err)
		}
		cancelCtx()
	}()

	// Find git dirs
	gitDirsOutputChan := make(chan string, 10)
	gitDirsErrorChan := make(chan error)
	go findGitDirs(ctx, *dir, gitDirsOutputChan, gitDirsErrorChan)

	// Find changed files in git dirs
	extraPathsReader, extraPathsWriter := io.Pipe()
	extraPathsErrorChan := make(chan error)
	go streamGitChangedFiles(ctx, gitDirsOutputChan, extraPathsWriter, extraPathsErrorChan)

	// tar up everything in *dir and send to 'gsWriter'
	// Exclude .git directories, but include any filepaths read from 'extraPathsReader'
	tarErrorChan := make(chan error)
	go runTar(ctx, extraPathsReader, gsWriter, tarErrorChan)

	// Wait for completion of all goroutines.
	// Any errors from any goroutine cause the context to be cancelled.
	// A value of nil from any channel indicates that it has been closed, which indicates the corresponding goroutine has finished.
	// The channel is then set to nil so that it won't be considered for selection in future iterations.
	// Iteration continues while at least one channel is non-nil.
	for gitDirsErrorChan != nil || extraPathsErrorChan != nil || tarErrorChan != nil {
		var err error
		select {
		case err := <-gitDirsErrorChan:
			if err != nil {
				log.Printf("error returned by gitDirs goroutine - '%v'\n", err)
				cancelCtx()
			} else {
				gitDirsErrorChan = nil
			}
		case err := <-extraPathsErrorChan:
			if err != nil {
				log.Printf("error returned by extraPaths goroutine - '%v'\n", err)
				cancelCtx()
			} else {
				extraPathsErrorChan = nil
			}
		case err := <-tarErrorChan:
			if err != nil {
				log.Printf("error returned by tarCmd goroutine - '%v'\n", err)
				cancelCtx()
			} else {
				tarErrorChan = nil
			}
		}
	}
}
