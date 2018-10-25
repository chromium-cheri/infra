// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package functions includes helper functions for Tricium functions
// in subdirectories.
package functions

import (
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path"
	"path/filepath"

	"github.com/golang/protobuf/jsonpb"
	proto "github.com/golang/protobuf/proto"
	"infra/tricium/api/v1"
)

// WriteDataType writes a Tricium data type to the file path assigned to the type.
func WriteDataType(prefix string, t proto.Message) error {
	// The jsonpb marshaler produces a different output than the standard
	// "encoding/json" package would; the JSON marshaler used must be
	// consistent with the one used to create the initial isolated data.
	json, err := (&jsonpb.Marshaler{}).MarshalToString(t)
	if err != nil {
		return fmt.Errorf("failed to marshal: %v", err)
	}
	p, err := tricium.GetPathForDataType(t)
	if err != nil {
		return fmt.Errorf("failed to get path for type: %v", err)
	}
	path := path.Join(prefix, p)
	if err := os.MkdirAll(filepath.Dir(path), os.ModePerm); err != nil {
		return fmt.Errorf("failed to make directories for path: %v", err)
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file: %v", err)
	}
	defer f.Close()
	if _, err := f.WriteString(json); err != nil {
		return fmt.Errorf("failed to write to file: %v", err)
	}

	// Re-marshal with indent for printing.
	json, err = (&jsonpb.Marshaler{Indent: "  "}).MarshalToString(t)
	if err != nil {
		return fmt.Errorf("failed to marshal: %v", err)
	}
	log.Printf("Wrote data from path: %q:\n%s", path, json)
	return nil
}

// ReadDataType reads a Tricium data type to the provided type.
func ReadDataType(prefix string, t proto.Message) error {
	p, err := tricium.GetPathForDataType(t)
	if err != nil {
		return fmt.Errorf("failed to get path for type: %v", err)
	}
	path := path.Join(prefix, p)
	json, err := ioutil.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read file: %v", err)
	}
	if err := jsonpb.UnmarshalString(string(json), t); err != nil {
		return fmt.Errorf("failed to unmarshal: %v", err)
	}
	log.Printf("Read data from path %q:\n%s", path, json)
	return nil
}

// FilterFiles returns files whose basename matches any of the given patterns.
func FilterFiles(files []*tricium.Data_File, filters ...string) ([]*tricium.Data_File, error) {
	var filtered []*tricium.Data_File
	for _, f := range files {
		for _, filter := range filters {
			matched, err := filepath.Match(filter, filepath.Base(f.Path))
			if err != nil {
				return nil, fmt.Errorf("bad path_filters pattern %q: %v", filter, err)
			}
			if matched {
				filtered = append(filtered, f)
				break
			}
		}
	}
	return filtered, nil
}

// ExcludeBinary returns the files that are not binary files.
func ExcludeBinary(files []*tricium.Data_File) []*tricium.Data_File {
	var filtered []*tricium.Data_File
	for _, f := range files {
		if f.IsBinary {
			log.Printf("Filtering out binary file: %s", f.Path)
		} else {
			filtered = append(filtered, f)
		}
	}
	return filtered
}

// ReadGitFileDetails reads and prints the input.
func ReadGitFileDetails(inputDir string) *tricium.Data_GitFileDetails {
	input := &tricium.Data_GitFileDetails{}
	if err := ReadDataType(inputDir, input); err != nil {
		log.Fatalf("Failed to read GIT_FILE_DETAILS data: %v", err)
	}
	return input
}

// ReadFiles reads and prints the input file list.
func ReadFiles(inputDir string) *tricium.Data_Files {
	input := &tricium.Data_Files{}
	if err := ReadDataType(inputDir, input); err != nil {
		log.Fatalf("Failed to read FILES data: %v", err)
	}
	return input
}

// WriteResults writes a results output file.
func WriteResults(outputDir string, results *tricium.Data_Results) {
	if err := WriteDataType(outputDir, results); err != nil {
		log.Fatalf("Failed to write RESULTS data: %v", err)
	}
}
