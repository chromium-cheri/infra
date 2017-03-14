package main

import (
	"bufio"
	"context"
	"flag"
	"io"
	"log"
	"os/exec"

	"cloud.google.com/go/storage"
)

const tarCommand = "/bin/tar"

var (
	dir    = flag.String("dir", "", "Directory to backup")
	bucket = flag.String("bucket", "", "Bucket where backup should be stored")
)

// statusPrinter prints the last line from <r> every <interval>
// func statusPrinter(r io.Reader, interval time.Duration) {
// 	s := bufio.NewScanner(r)
// 	tickerChan := time.Tick(d)
// 	for s.Scan() {
// 		select {
// 		case <-tickerChan:
// 			fmt.Println("Tick")
// 		default:
// 		}
// 	}
// }

func newGSWriter(ctx context.Context, bucket, name string) (*storage.Writer, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, err
	}

	bkt := client.Bucket(bucket)
	obj := bkt.Object(name)

	return obj.NewWriter(ctx), nil
}

func main() {
	flag.Parse()
	log.Printf("Backing up dir '%s' to bucket '%s'.\n", *dir, *bucket)

	//////////////////////
	// Things to create
	//
	// 1.  chan string from findGitDirs to the goroutine that runs findChangedFiles
	// 2.  Error channel for findGitDirs goroutine
	// 3.  findGitDirs go routine
	// 4.  pipe that connects "goroutine that runs findChangedFiles" to stdin of tar command
	// 5.  Error channel for findChangedFiles goroutine
	// 6.  goroutine that runs findChangedFiles
	// 7.  pipe that connects stderr of tar command to the status printer
	// 8.  gsWriter for writing to Google Cloud Storage
	// 9.  Error channel for tar command goroutine
	// 10. tar command
	// 11. Error channel for status printer goroutine
	// 12. status printer

	// 8.
	ctx, cancelContext := context.WithCancel(context.Background())
	gsWriter, err := newGSWriter(ctx, *bucket, *dir+".tar.bzip2")
	if err != nil {
		log.Fatalf("error while creating new gspipe: '%s'\n", err)
	}
	defer func() {
		if err := gsWriter.Close(); err != nil {
			log.Fatalf("error while closing gspipe - '%s'\n", err)
		}
	}()

	// 1. 2. 3.
	gitDirsOutputChan := make(chan string, 10)
	gitDirsErrorChan := make(chan error)
	go findGitDirs(ctx, *dir, gitDirsOutputChan, gitDirsErrorChan)

	// 4. 5. 6.
	extraPathsReader, extraPathsWriter := io.Pipe()
	extraPathsErrorChan := make(chan error)
	go func(ctx context.Context, gitDirsChan chan string, output *io.PipeWriter, errorChan chan error) {
		buf := bufio.NewWriter(extraPathsWriter)

		// FIXME work out how to integrate output.CloseWithError()

		defer func() {
			if err := buf.Flush(); err != nil {
				errorChan <- err
			}

			if err := output.Close(); err != nil {
				errorChan <- err
			}

			close(errorChan)
		}()

		for gitDir := range gitDirsChan {
			select {
			case _ = <-ctx.Done():
				log.Printf("findGitChangedFiles goroutine cancelled by context\n")
				errorChan <- ctx.Err()
				return
			default:
				changed, err := findGitChangedFiles(gitDir)
				if err != nil {
					log.Printf("error while finding changed files in git dir '%s': %v\n", gitDir, err)
					errorChan <- err
					return
				}

				for _, c := range changed {
					if _, err := buf.WriteString(gitDir + c + "\n"); err != nil {
						log.Printf("error while writing name of changed file (filename is '%s', from git dir '%s') to output pipe: %v\n", c, gitDir, err)
						errorChan <- err
						return
					}
				}
			}
		}
	}(ctx, gitDirsOutputChan, extraPathsWriter, extraPathsErrorChan)

	// 9. 10.
	tarErrorChan := make(chan error)
	go func(ctx context.Context, stdin io.ReadCloser, stdout io.WriteCloser, errorChan chan error) {
		defer func() {
			stdout.Close()
			stdin.Close()
			close(errorChan)
		}()

		tarArgs := []string{
			"-cjv", // create a new archive, bzip2 compression, verbose output
			"--exclude-tag-all=.git", // ignore directories containing .git
			"--files-from=-",         // read list of file targets from stdin
			*dir,
		}
		tarCmd := exec.CommandContext(ctx, tarCommand, tarArgs...)
		tarCmd.Stdin = stdin
		tarCmd.Stdout = stdout

		errorChan <- tarCmd.Run()

	}(ctx, extraPathsReader, gsWriter, tarErrorChan)

	// Wait for completion of all goroutines.
	// Any errors from any goroutine cause the context to be cancelled.
	// A value of nil from any channel indicates that it has been closed, which indicates the corresponding goroutine has finished.
	// The channel is then set to nil so that it won't be considered for selection in future iterations.
	// Iteration continues while at least one channel is non-nil.
	for gitDirsErrorChan != nil || extraPathsErrorChan != nil || tarErrorChan != nil {
		select {
		case err := <-gitDirsErrorChan:
			if err != nil {
				cancelContext()
			} else {
				gitDirsErrorChan = nil
			}
		case err := <-extraPathsErrorChan:
			if err != nil {
				cancelContext()
			} else {
				extraPathsErrorChan = nil
			}
		case err := <-tarErrorChan:
			if err != nil {
				cancelContext()
			} else {
				tarErrorChan = nil
			}
		}
	}

	cancelContext()
}
