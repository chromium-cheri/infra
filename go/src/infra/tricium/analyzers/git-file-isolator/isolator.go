// Package main implements the Git File Isolator analyzer.
package main

import (
	"flag"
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
	if err := tricium.ReadDataType(*inputDir, input); err != nil {
		log.Fatalf("failed to rad GitFileDetails: %v", err)
	}
	log.Printf("Read GitFileDetails: %v", input)

	// Set up tmp dir.
	dir, err := ioutil.TempDir("", "git-file-isolator")
	if err != nil {
		log.Fatalf("failed to setup tmp dir: %v", err)
	}
	defer os.RemoveAll(dir) // clean up
	log.Printf("Created tmp dir: %s", dir)

	// Cherry pick files from ref.
	cmds := []*exec.Cmd{
		exec.Command("git", "init"),
		exec.Command("git", "fetch", input.Repository, input.Ref),
		// TODO(emso): This last command fails but the files are fetched.
		exec.Command("git", "cherry-pick", "FETCH_HEAD"),
	}
	for _, c := range cmds {
		c.Dir = dir
		log.Printf("Running cmd: %s", c.Args)
		if err := c.Run(); err != nil {
			log.Printf("failed to run command: %v, cmd: %s", err, c.Args)
		}
	}

	// Copy files to output dir for isolation.
	for _, p := range input.Paths {
		dest := filepath.Join(*outputDir, p)
		if err := os.MkdirAll(filepath.Dir(dest), os.ModePerm); err != nil {
			log.Printf("failed to create dirs for file: %v", err)
		}
		src := filepath.Join(dir, p)
		cmd := exec.Command("cp", src, dest)
		stderr, err := cmd.StderrPipe()
		if err != nil {
			log.Fatalf("failed to read stderr: %v", err)
		}
		log.Printf("Running cmd: %s", cmd.Args)
		if err := cmd.Start(); err != nil {
			log.Fatalf("failed to invoke command: %v", err)
		}
		slurp, _ := ioutil.ReadAll(stderr)
		if err := cmd.Wait(); err != nil {
			log.Fatalf("command failed: %v, stderr: %v", err, slurp)
		}
	}

	// Write Tricium output FILES data
	output := &tricium.Data_Files{
		Platforms: 0,
		Paths:     input.Paths,
	}
	path, err := tricium.WriteDataType(*outputDir, output)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Wrote FILES data, path: %q, output dir: %q\n", path, *outputDir)

}
