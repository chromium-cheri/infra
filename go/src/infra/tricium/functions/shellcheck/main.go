package main

import (
	"flag"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	tricium "infra/tricium/api/v1"
)

const (
	analyzerName   = "ShellCheck"
	bundledBinPath = "bin/shellcheck/shellcheck"
)

func findShellCheckBin() (string, error) {
	// Look for bundled shellcheck next to this executable.
	ex, err := os.Executable()
	if err != nil {
		panic(err)
	}
	bundledPath := filepath.Join(filepath.Dir(ex), bundledBinPath)
	if path, err := exec.LookPath(bundledPath); err == nil {
		return path, nil
	}

	// Look in PATH.
	return exec.LookPath("shellcheck")
}

func main() {
	inputDir := flag.String("input", "", "Path to root of Tricium input")
	outputDir := flag.String("output", "", "Path to root of Tricium output")
	binPath := flag.String("shellcheck_bin", "", "Path to shellcheck binary")
	flag.Parse()
	if flag.NArg() != 0 {
		log.Fatalf("Unexpected argument")
	}

	if *binPath == "" {
		var err error
		*binPath, err = findShellCheckBin()
		if err != nil {
			log.Fatalf("Couldn't find shellcheck bin: %v", err)
		}
	}

	run(*inputDir, *outputDir, *binPath)
}

func run(inputDir, outputDir, binPath string) {
	// Read Tricium input FILES data.
	input := &tricium.Data_Files{}
	if err := tricium.ReadDataType(inputDir, input); err != nil {
		log.Fatalf("Failed to read FILES data: %v", err)
	}
	log.Printf("Read FILES data: %#v", input)

	// Invoke shellcheck on the given paths.
	args := []string{"--format=json"}
	for _, f := range input.Files {
		args = append(args, f.Path)
	}

	log.Printf("executing %s %v", binPath, args)
	scErrs, err := runShellCheck(binPath, inputDir, args)
	if err != nil {
		log.Fatalf("shellcheck failed: %v", err)
	}

	// Write Tricium RESULTS data.
	results := scErrs.toTriciumResults()
	path, err := tricium.WriteDataType(outputDir, results)
	if err != nil {
		log.Fatalf("Failed to write RESULTS data: %v", err)
	}
	log.Printf("Wrote RESULTS data, path: %q, value: %+v\n", path, results)
}
