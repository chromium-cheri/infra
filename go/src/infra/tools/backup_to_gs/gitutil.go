package main

import (
	"bufio"
	"bytes"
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
func findGitDirs(path string) ([]string, error) {
	var gitDirs []string

	filepath.Walk(path, func(path string, info os.FileInfo, err error) error {
		if filepath.Base(path) == ".git" && info.IsDir() {
			gitDirs = append(gitDirs, strings.TrimSuffix(path, ".git"))
		}
		return err
	})

	return gitDirs, nil
}

// findGitChangedFiles generates a list of changed files in a git directory
// "Changed files" is determined by anything returned by the command
// "git status --porcelain", excluding deleted files (prefix = "D  ")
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
