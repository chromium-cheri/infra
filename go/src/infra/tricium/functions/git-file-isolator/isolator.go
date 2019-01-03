// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package main implements the Git File Isolator analyzer.
package main

import (
	"flag"
	"io/ioutil"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"go.chromium.org/luci/common/data/stringset"

	"infra/tricium/api/v1"
)

func main() {
	inputDir := flag.String("input", "", "Path to root of Tricium input")
	outputDir := flag.String("output", "", "Path to root of Tricium output")
	flag.Parse()

	// Read Tricium input GIT_FILE_DETAILS data.
	input := &tricium.Data_GitFileDetails{}
	if err := tricium.ReadDataType(*inputDir, input); err != nil {
		log.Fatalf("Failed to read GIT_FILE_DETAILS data: %v", err)
	}
	log.Printf("Read GIT_FILE_DETAILS data.")

	// Set up temporary directory.
	tempDir, err := ioutil.TempDir("", "git-file-isolator")
	if err != nil {
		log.Fatalf("Failed to setup temporary directory: %v", err)
	}

	// Clean up.
	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			log.Fatalf("Failed to clean up temporary directory %q: %v", tempDir, err)
		}
	}()
	log.Printf("Created temporary directory %q.", tempDir)

	// Check out files from the given git ref.
	cmds := []*exec.Cmd{
		exec.Command("git", "init"),
		exec.Command("git", "fetch", "--depth=1", "--no-tags",
			"--no-recurse-submodules", input.Repository, input.Ref),
		exec.Command("git", "checkout", "FETCH_HEAD", "--"),
	}

	// TODO(qyearsley): In order to filter out files based on .gitattributes,
	// we will need to check out any .gitattributes files in ancestor directories.
	// Some files will be filtered out based on path and don't need to be
	// checked out at all.
	files := filterSkippedFiles(input.Files)

	// Explicitly add the list of files to the command line to checkout to
	// speed things up.
	// NB! Theoretically the max length for a command line supported by the
	// OS could be exceeded, but this is unlikely; the max length for command
	// line on POSIX can be inspected with `getconf ARG_MAX`.
	for _, file := range files {
		cmds[2].Args = append(cmds[2].Args, file.Path)
	}
	for _, c := range cmds {
		c.Dir = tempDir
		log.Printf("Running cmd: %s", c.Args)
		if err := c.Run(); err != nil {
			log.Fatalf("Failed to run command: %v, cmd: %s", err, c.Args)
		}
	}

	// Copy files to output directory for isolation.
	// Skip over any files which couldn't be copied and don't
	// include them in the output.
	output := &tricium.Data_Files{
		Files: copyFiles(tempDir, *outputDir, files),
	}

	// Write Tricium output FILES data.
	path, err := tricium.WriteDataType(*outputDir, output)
	if err != nil {
		log.Fatalf("Failed to write FILES data: %v", err)
	}
	log.Printf("Wrote RESULTS data to path %q.", path)
}

func filterSkippedFiles(files []*tricium.Data_File) []*tricium.Data_File {
	var paths []string
	for _, file := range files {
		paths = append(paths, file.Path)
	}
	checkoutGitattributes(paths)
	skipped := skippedByGitattributes(paths)
	var filtered []*tricium.Data_File
	for _, file := range files {
		if skipped.Has(file.Path) {
			log.Printf("Skipping file %q based on git attributes.", file.Path)

		} else if isSkipped(file.Path) {
			log.Printf("Skipping file %q based on patterns.", file.Path)
		} else {
			filtered = append(filtered, file)
		}
	}
	return filtered
}

// checkoutGitAttributes checks out all .gitattributes files from FETCH_HEAD
// that might apply to the given file paths.
func checkoutGitattributes(paths []string) {
	// We cannot directly try to check out files that may not actually be
	// there; so, we first use ls-tree to find out which files exist.
	c := exec.Command("git", "ls-tree", "-z", "FETCH_HEAD", "--")
	c.Args = append(c.Args, possibleGitattributesPaths(paths)...)
	log.Printf("Running cmd: %s", c.Args)
	out, err := c.Output()
	if err != nil {
		log.Fatalf("Failed to run command: %v, cmd: %s", err, c.Args)
	}
	existent := splitNull(string(out))

	// After verifying which .gitattributes files exist, we can check them out.
	// This will then allow git check-attr to work.
	c = exec.Command("git", "ls-tree", "-z", "FETCH_HEAD", "--")
	c.Args = append(c.Args, existent...)
	out, err = c.Output()
	if err != nil {
		log.Fatalf("Failed to run command: %v, cmd: %s", err, c.Args)
	}
}

// possibleGitattributesPaths returns a sorted list of possible .gitattributes
// file paths that could apply to the given list of file paths.
func possibleGitattributesPaths(paths []string) []string {
	var out []string
	for d := range ancestorDirectories(paths) {
		out = append(out, filepath.Join(d, ".gitattributes"))
	}
	sort.Strings(out)
	return out
}

// ancestorDirectories lists "ancestor directories" of a list of paths.
//
// This means directories of the given files, and their parent directories, and
// the parent directories of those, etc. The input paths are expected to be
// relative file paths, and the output will always contain empty string, which
// signifies "base directory".
func ancestorDirectories(paths []string) stringset.Set {
	out := make(stringset.Set)
	out.Add("")
	var dir string
	for _, path := range paths {
		dir = filepath.Dir(path)
		for dir != "." && dir != "/" && dir != "" {
			out.Add(dir)
			dir = filepath.Dir(dir)
		}
	}
	return out
}

// skippedByGitattributes returns a list of files that should be skipped by
// Tricium according to .gitattributes.
//
// This method requires the .gitattributes files to be checked out. Files will
// be skipped if the attribute skip-tricium is set.
func skippedByGitattributes(paths []string) stringset.Set {
	c := exec.Command("git", "check-attr", "-z", "skip-tricium", "--")
	c.Args = append(c.Args, paths...)
	log.Printf("Running cmd: %s", c.Args)
	out, err := c.Output()
	if err != nil {
		log.Fatalf("Failed to run command: %v, cmd: %s", err, c.Args)
	}

	// The output of `git check-attr -z <attr> -- ...` is a flat null-separated
	// sequence of fields for all specified files, like:
	//   path, attribute, value, path, attribute, value, ...
	skipped := make(stringset.Set)
	fields := splitNull(string(out))
	if len(fields)%3 != 0 {
		log.Fatalf("Unexpected output from git check-attr: %s", out)
	}
	for i := 0; i+2 < len(fields); i += 3 {
		path, value := fields[i], fields[i+2]
		// Unsetting the attribute explicitly means "don't skip".
		if value != "unspecified" && value != "unset" {
			skipped.Add(path)
		}
	}
	return skipped
}

// splitNull splits a null-terminated null-separated string into parts.
func splitNull(s string) []string {
	parts := strings.Split(s, "\x00")
	return parts[:len(parts)-1]
}

// A set of patterns to match paths that we initially know we want to skip.
//
// TODO(crbug.com/904007): Remove this after switching to .gitattributes files.
var (
	thirdParty         = regexp.MustCompile(`^third_party/`)
	thirdPartyBlink    = regexp.MustCompile(`^third_party/blink/`)
	webTestExpectation = regexp.MustCompile(`web_tests/.+-expected\.(txt|png|wav)$`)
	recipeExpectation  = regexp.MustCompile(`\.expected/.*\.json$`)
	pdfiumExpectation  = regexp.MustCompile(`_expected\.txt$`)
	protoGenerated     = regexp.MustCompile(`(\.pb.go|_pb2.py)$`)
)

// isSkipped checks whether a path matches a short list of possible known
// generated file types that exist in Chromium and related projects.
//
// TODO(crbug.com/904007): Remove this after switching to .gitattributes files.
func isSkipped(p string) bool {
	return ((thirdParty.MatchString(p) && !thirdPartyBlink.MatchString(p)) ||
		webTestExpectation.MatchString(p) ||
		pdfiumExpectation.MatchString(p) ||
		recipeExpectation.MatchString(p) ||
		protoGenerated.MatchString(p))
}

// copyFiles copies over all files that we want to analyze.
//
// Files that we don't want to analyze, or that couldn't be copied,
// are filtered out; if an error occurs, we exit with a fatal error.
//
// The list of copied files is returned.
func copyFiles(inputDir, outputDir string, files []*tricium.Data_File) []*tricium.Data_File {
	var out []*tricium.Data_File
	for _, file := range files {
		src := filepath.Join(inputDir, file.Path)
		if !isRegularFile(src) {
			log.Printf("Skipping file %q", src)
			continue
		}
		log.Printf("Preparing to copy file %q.", file.Path)

		dest := filepath.Join(outputDir, file.Path)
		if err := os.MkdirAll(filepath.Dir(dest), os.ModePerm); err != nil {
			log.Fatalf("Failed to create dirs for file: %v", err)
		}
		cmd := exec.Command("cp", src, dest)

		stderr, err := cmd.StderrPipe()
		if err != nil {
			log.Fatalf("Failed to read stderr: %v", err)
		}
		log.Printf("Running cmd: %s", cmd.Args)
		if err := cmd.Start(); err != nil {
			log.Fatalf("Failed to invoke command: %v", err)
		}
		slurp, _ := ioutil.ReadAll(stderr)
		if err := cmd.Wait(); err != nil {
			log.Fatalf("Command failed: %v, stderr: %s", err, slurp)
		}
		out = append(out, file)
	}
	return out
}

func isRegularFile(path string) bool {
	fileInfo, err := os.Lstat(path)
	if err != nil {
		log.Printf("Failed to stat file: %v", err)
		return false
	}
	if !fileInfo.Mode().IsRegular() {
		log.Printf("File %q has mode %s.", path, fileInfo.Mode())
		return false
	}
	return true
}
