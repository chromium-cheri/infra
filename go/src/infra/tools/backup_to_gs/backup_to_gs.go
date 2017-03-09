package main

import (
	"bufio"
	"flag"
	"io"
	"log"
	"os/exec"

	"infra/tools/backup_to_gs/gspipe"
)

const tarCommand = "/bin/tar"

var dir = flag.String("dir", "", "Directory to backup")
var bucket = flag.String("bucket", "", "Bucket where backup should be stored")

func main() {
	flag.Parse()

	log.Printf("Backing up dir '%s' to bucket '%s'.\n", *dir, *bucket)
	gitDirs, err := findGitDirs(*dir)
	if err != nil {
		log.Fatalf("error while walking dir '%s': %v\n", *dir, err)
	}

	// start looking at all the git directories and finding changed files.
	// These get fed into a Pipe for later consumption by the tar command's stdin
	extraPathsReader, extraPathsWriter := io.Pipe()
	go func() {
		buf := bufio.NewWriter(extraPathsWriter)
		for _, gitDir := range gitDirs {
			changed, err := findGitChangedFiles(gitDir)
			if err != nil {
				log.Printf("error while finding changed files in gitDir '%s': %v\n", gitDir, err)
				extraPathsWriter.CloseWithError(err)
				return
			}
			for _, c := range changed {
				_, err := buf.WriteString(gitDir + c + "\n")
				if err != nil {
					log.Printf("error while writing filename '%s' from gitDir '%s' to pipe. err is %v\n", c, gitDir, err)
					extraPathsWriter.CloseWithError(err)
					return
				}
			}
			buf.Flush()
		}
		buf.Flush()
		extraPathsWriter.Close()
	}()

	gspipe, err := gspipe.NewWriter(*bucket, *dir+".tar.bzip2")
	if err != nil {
		log.Fatalf("error while getting new gspipe - '%s'\n", err)
	}

	tarArgs := []string{
		"-cjv", // create a new archive, bzip2 compression, verbose output
		"--exclude-tag-all=.git", // ignore directories containing .git
		"--files-from=-",         // read list of file targets from stdin
		*dir,
	}
	tarCmd := exec.Command(tarCommand, tarArgs...)
	tarCmd.Stdin = extraPathsReader
	tarCmd.Stdout = gspipe
	tarCmd.Run()

	err = gspipe.Close()
	if err != nil {
		log.Fatalf("error while closing gspipe - '%s'\n", err)
	}
}
