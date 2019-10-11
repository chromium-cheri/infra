// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bufio"
	"bytes"
	"encoding/xml"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/waigani/diffparser"
	"go.chromium.org/luci/common/data/stringset"

	tricium "infra/tricium/api/v1"
)

// Enum contains all the data about a particular enum
type Enum struct {
	Name     string `xml:"name,attr"`
	Elements []struct {
		Value string `xml:"value,attr"`
		Label string `xml:"label,attr"`
	} `xml:"int"`
}

// EnumFile contains all the data in an enums file
type EnumFile struct {
	Enums struct {
		EnumList []Enum `xml:"enum"`
	} `xml:"enums"`
}

type diffsPerFile struct {
	addedLines   map[string][]int
	removedLines map[string][]int
}

func main() {
	inputDir := flag.String("input", "", "Path to root of Tricium input")
	outputDir := flag.String("output", "", "Path to root of Tricium output")
	flag.Parse()
	if flag.NArg() != 0 {
		log.Fatalf("Unexpected argument.")
	}
	// Read Tricium input FILES data.
	input := &tricium.Data_Files{}
	if err := tricium.ReadDataType(*inputDir, input); err != nil {
		log.Fatalf("Failed to read FILES data: %v", err)
	}
	log.Printf("Read FILES data.")

	results := &tricium.Data_Results{}

	filesChanged, err := getDiffsPerFile(filepath.Join(*inputDir, input.Patch))
	if err != nil {
		log.Fatalf("Failed to get diffs per file: %v", err)
	}

	// Set up the temporary directory where we'll put original files
	// The temporary directory should be cleaned up before exiting.
	tempDir, err := ioutil.TempDir(*inputDir, "get-original-file")
	if err != nil {
		log.Fatalf("Failed to setup temporary directory: %v", err)
	}
	defer func() {
		if err = os.RemoveAll(tempDir); err != nil {
			log.Fatalf("Failed to clean up temporary directory %q: %v", tempDir, err)
		}
	}()
	log.Printf("Created temporary directory %q.", tempDir)

	// Only add .xml files to filePaths
	var filePaths []string
	var singleEnums stringset.Set
	for _, file := range input.Files {
		if !file.IsBinary {
			fullPath := filepath.Join(*inputDir, file.Path)
			if filepath.Base(file.Path) == "enums.xml" {
				singleEnums = getSingleElementEnums(fullPath)
			} else if filepath.Ext(file.Path) == ".xml" || filepath.Ext(file.Path) == ".json" {
				filePaths = append(filePaths, fullPath)
			}
		}
	}

	// Original files will be put into tempDir
	getOriginalFiles(filePaths, tempDir, filepath.Join(*inputDir, input.Patch))

	for _, filePath := range filePaths {
		log.Printf("ANALYZING File: %s", filePath)
		f := openFileOrDie(filePath)
		defer closeFileOrDie(f)
		if filepath.Ext(filePath) == ".xml" {
			results.Comments = append(results.Comments, analyzeXMLFile(bufio.NewScanner(f), filePath, tempDir, filesChanged, singleEnums)...)
		} else if filepath.Ext(filePath) == ".json" {
			results.Comments = append(results.Comments, analyzeFieldTrialTestingConfig(f, filePath)...)
		}
	}

	// Write Tricium RESULTS data.
	path, err := tricium.WriteDataType(*outputDir, results)
	if err != nil {
		log.Fatalf("Failed to write RESULTS data: %v", err)
	}
	log.Printf("Wrote RESULTS data to path %q.", path)
}

// Get the added and removed line numbers for a particular file
func getDiffsPerFile(patchPath string) (*diffsPerFile, error) {
	patch, err := ioutil.ReadFile(patchPath)
	if err != nil {
		return &diffsPerFile{}, err
	}
	diff, err := diffparser.Parse(string(patch))
	if err != nil {
		return &diffsPerFile{}, err
	}
	diffInfo := &diffsPerFile{
		addedLines:   map[string][]int{},
		removedLines: map[string][]int{},
	}
	for _, diffFile := range diff.Files {
		if diffFile.Mode == diffparser.DELETED {
			continue
		}
		for _, hunk := range diffFile.Hunks {
			for _, line := range hunk.WholeRange.Lines {
				if line.Mode == diffparser.ADDED {
					diffInfo.addedLines[diffFile.NewName] = append(diffInfo.addedLines[diffFile.NewName], line.Number)
				} else if line.Mode == diffparser.REMOVED {
					diffInfo.removedLines[diffFile.NewName] = append(diffInfo.removedLines[diffFile.NewName], line.Number)
				}
			}
		}
	}
	return diffInfo, nil
}

// getOriginalFiles gets files in parent commit, before the patch, and puts them in tempDir
func getOriginalFiles(filePaths []string, tempDir string, patchPath string) {
	var cmds []*exec.Cmd
	filesToCopy := append(filePaths, patchPath)
	for _, filePath := range filesToCopy {
		fileDir, _ := filepath.Split(filePath)
		cmds = append(cmds, exec.Command("mkdir", "-p", "--", fileDir))
		cmds = append(cmds, exec.Command("cp", "../../"+filePath, fileDir))
	}
	cmds = append(cmds, exec.Command("patch", "-p1", "-R", "--input="+patchPath))
	for _, c := range cmds {
		var stderr bytes.Buffer
		c.Dir = tempDir
		c.Stderr = &stderr
		log.Printf("Running cmd: %s", c.Args)
		if err := c.Run(); err != nil {
			log.Fatalf("Failed to run command %s\n%v\nStderr: %s", c.Args, err, stderr.String())
		}
	}
}

// getSingleElementEnums gets all enums in "enums.xml" that only have one element
func getSingleElementEnums(inputPath string) stringset.Set {
	fmt.Println(inputPath)
	singleEnums := make(stringset.Set)
	f := openFileOrDie(inputPath)
	defer closeFileOrDie(f)
	enumBytes, err := ioutil.ReadAll(f)
	if err != nil {
		log.Fatalf("Failed to read enums into buffer")
	}
	var enumFile EnumFile
	if err := xml.Unmarshal(enumBytes, &enumFile); err != nil {
		log.Fatalf("Failed to unmarshal enums")
	}
	for _, enum := range enumFile.Enums.EnumList {
		if len(enum.Elements) == 1 {
			singleEnums.Add(enum.Name)
		}
	}
	fmt.Println(singleEnums)
	return singleEnums
}

func openFileOrDie(path string) *os.File {
	f, err := os.Open(path)
	if err != nil {
		log.Fatalf("Failed to open file: %v, path: %s", err, path)
	}
	return f
}

func closeFileOrDie(f *os.File) {
	if err := f.Close(); err != nil {
		log.Fatalf("Failed to close file: %v", err)
	}
}
