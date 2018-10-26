// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tricium

import (
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path"
	"path/filepath"

	"github.com/golang/protobuf/jsonpb"
	proto "github.com/golang/protobuf/proto"
)

const (
	// GitFileDetailsPath stores the path to the GIT_FILE_DETAILS data type file.
	GitFileDetailsPath = "tricium/data/git_file_details.json"

	// FilesPath stores the path to the FILES data type file.
	FilesPath = "tricium/data/files.json"

	// ClangDetailsPath stores the path to the CLANG_DETAILS data type file.
	// TODO(qyearsley): Remove this as it will likely not be used.
	ClangDetailsPath = "tricium/data/clang_details.json"

	// ResultsPath stores the path to the RESULTS data type file.
	ResultsPath = "tricium/data/results.json"
)

// GetPathForDataType returns the file path to use for the provided Tricium data type.
func GetPathForDataType(t interface{}) (string, error) {
	switch t := t.(type) {
	case *Data_GitFileDetails:
		return GitFileDetailsPath, nil
	case *Data_Files:
		return FilesPath, nil
	case *Data_ClangDetails:
		return ClangDetailsPath, nil
	case *Data_Results:
		return ResultsPath, nil
	default:
		return "", fmt.Errorf("unknown path for data type, type: %T", t)
	}
}

// WriteDataType writes a Tricium data type as JSON.
//
// This function also logs the written data.
func WriteDataType(prefix string, t proto.Message) error {
	// The jsonpb marshaler produces a different output than the standard
	// "encoding/json" package would; the JSON marshaler used must be
	// consistent with the one used to create the initial isolated data.
	json, err := (&jsonpb.Marshaler{}).MarshalToString(t)
	if err != nil {
		return fmt.Errorf("failed to marshal: %v", err)
	}
	p, err := GetPathForDataType(t)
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
	log.Printf("Wrote data from path %q:\n%s", path, prettyPrint(t))
	return nil
}

// ReadDataType reads in a Tricium data type.
//
// This function also logs the written data.
func ReadDataType(prefix string, t proto.Message) error {
	p, err := GetPathForDataType(t)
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
	log.Printf("Read data from path %q:\n%s", path, prettyPrint(t))
	return nil
}

// prettyPrint returns a readable string for the given data type.
func prettyPrint(t proto.Message) string {
	json, err := (&jsonpb.Marshaler{Indent: "  "}).MarshalToString(t)
	if err != nil {
		return fmt.Sprintf("Failed to marshal: %s", err)
	}
	return json
}
