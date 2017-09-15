// Package main implements the Git File Isolator analyzer.
package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"infra/tricium/api/v1"
)

func main() {
	outputDir := flag.String("output", "", "Path to root of Tricium output")
	inputDir := flag.String("input", "", "Path to root of Tricium input")
	flag.Parse()

	// Read Tricium input GIT_FILE_DETAILS data.
	input := &tricium.Data_GitFileDetails{}
	if err := tricium.ReadDataType(inputDir, input); err != nil {
	}

	// Set up tmp dir.
	dir, err := ioutil.TempDir("", "git-file-isolator")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir) // clean up

	// Cherry pick files from ref.
	cmds := []*exec.Command{
		exec.Command("git", "init"),
		exec.Command("git", "fetch", input.Repository, input.Ref),
		exec.Command("git", "cherry-pick"),
	}
	for _, c := range cmds {
		c.Dir = dir
		if err := c.Run(); err != nil {
			log.Fatal(err)
		}
	}

	// Copy files to output dir for isolation.
	for _, p := range input.Paths {
		dest := filepath.Join(outputDir, p)
		if err := os.MkdirAll(filepath.Dir(dest), os.ModePerm); err != nil {
			log.Fatal(err)
		}
		cmd := exec.Command("cp", p, dest)
		cmd.Dir = dir
		if err := cmd.Run(); err != nil {
			log.Fatal(err)
		}

	}

	// Write Tricium output FILES data
	output := &tricium.Data_Files{
		Platforms: 0,
		Paths:     input.Paths,
	}
	if err := tricium.WriteDataType(outputDir, output); err != nil {
		panic(fmt.Sprintf("failed to run analyzer: %v", err))
	}
}
