package main

import (
	"bufio"
	"bytes"
	"context"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	gitCommand = "/usr/bin/git"
)

// findGitDirs walks the directory tree rooted at <path> and finds
// directories that contain a directory called ".git"
// The caller must pass the output channel <out> and the error channel <errorChan>
// The procedure terminates immediately upon any error, or if the ctx is closed.
func findGitDirs(ctx context.Context, path string, out chan string, errorChan chan error) {
	defer func() {
		close(out)
		close(errorChan)
	}()

	err := filepath.Walk(path, func(path string, info os.FileInfo, err error) error {
		select {
		case _ = <-ctx.Done():
			log.Printf("findGitDirs cancelled by context\n")
			return ctx.Err()
		default:
			if filepath.Base(path) == ".git" && info.IsDir() {
				out <- strings.TrimSuffix(path, ".git")
			}
			return err
		}
	})

	if err != nil {
		errorChan <- err
	}
}

// findGitChangedFiles generates a list of changed files in a git directory
// "Changed files" is determined by anything returned by the command
// "git status --porcelain", excluding deleted files (prefix = "D  ")
// typical lines look like:
//   !! path/to/file/within/git/dir
//   ?? path2/to/file2/within/git/dir
func findGitChangedFiles(gitDir string) ([]string, error) {
	var changedFiles []string

	gitCmd := exec.Command(gitCommand, "-C", gitDir, "status", "--porcelain")
	output, err := gitCmd.Output()

	if err != nil {
		log.Printf("error while running '%s' with args '%s'\n", gitCmd.Path, gitCmd.Args)
		exitError, ok := err.(*exec.ExitError)
		if ok {
			log.Printf("stderr from command was '%s'", exitError.Stderr)
		}
		return nil, err
	}

	// discard the status code at the start of each line
	lines := bufio.NewScanner(bytes.NewReader(output))
	for lines.Scan() {
		line := lines.Text()

		// skip Deleted files
		if strings.HasPrefix(line, "D  ") {
			continue
		}

		// status code and padding is 3 chars long
		fileName := lines.Text()[3:]
		changedFiles = append(changedFiles, fileName)
	}

	return changedFiles, err
}
