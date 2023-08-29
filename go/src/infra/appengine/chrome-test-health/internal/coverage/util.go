// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package coverage

import (
	"bytes"
	"compress/zlib"
	"encoding/json"
	"errors"
	"fmt"
	"infra/appengine/chrome-test-health/api"
	"io"
	"strings"

	structpb "github.com/golang/protobuf/ptypes/struct"
)

func isValidDataType(dataType string) bool {
	if dataType == "dirs" || dataType == "components" || dataType == "files" {
		return true
	}

	return false
}

// getPathRootAndSeparatorFromDataType takes a datatype string
// that can take values 'dirs', 'components' or 'files' and returns
// the root path and path separator for each of the dagtatypes.
// Returns an error if datatype is not among the expected values.
// For example: For "dirs", root path will be "//" and path separator
// will be "/"
func getPathRootAndSeparatorFromDataType(dataType string) (string, string, error) {
	if !isValidDataType(dataType) {
		return "", "", errors.New("DataType is invalid. Valid options are dirs, components or files.")
	}

	if dataType == "components" {
		return ">>", ">", nil
	} else {
		return "//", "/", nil
	}
}

// getMetricsBasedOnCoverageTool returns the allowed code coverage metrics
// corresponding to the coverageTool argument. The relevant details of the
// metrics are fetched from METRIC_DETAILS declared in constants.go
func getMetricsBasedOnCoverageTool(coverageTool string) ([]*api.Metric, error) {
	var metrics []string
	if coverageTool == "clang" {
		metrics = []string{"line", "branch"}
	} else if coverageTool == "v8" {
		metrics = []string{"line"}
	} else if coverageTool == "jacoco" {
		metrics = []string{"line", "branch"}
	} else {
		return nil, errors.New("Invalid Coverage tool. Allowed values are clang, v8 or jacoco")
	}

	var metricData []*api.Metric
	for _, metric := range metrics {
		metricItem := api.Metric{
			Name:   metric,
			Detail: METRIC_DETAILS[metric],
		}
		metricData = append(metricData, &metricItem)
	}

	return metricData, nil
}

/*
getNameToPathSeparator Returns a list of [name, sub_path] for the given path.

	Example:
	1. //root/src/file.cc  -> [
	     ['root/', '//root/'],
	     ['src/', '//root/src/'],
	     ['file.cc', '//root/src/file.cc']
	   ]
	2. //root/src/path1/ -> [
	     ['root/', '//root/'],
	     ['src/', '//root/src/'],
	     ['path1/', '//root/src/path1/']
	   ]
	3. component1>component2  -> [
	     ['component1', 'component1'],
	     ['component2', 'component1>component2'],
	   ]
*/
func getNameToPathSeparator(path string, dataType string) ([]*api.PathPart, error) {
	if !isValidDataType(dataType) {
		return nil, errors.New("DataType is invalid. Valid options are dirs, components or files.")
	}

	mapping := []*api.PathPart{}
	pathRoot, separator, _ := getPathRootAndSeparatorFromDataType(dataType)

	if dataType == "components" {
		mapping = append(mapping, &api.PathPart{
			Name: "All>>",
			Path: pathRoot,
		})
		// Only add the remaining path to the array
		// if the path is not root path
		if path != ">>" {
			mapping = append(mapping, &api.PathPart{
				Name: path,
				Path: path,
			})
		}

		return mapping, nil
	}

	mapping = append(mapping, &api.PathPart{
		Name: pathRoot,
		Path: pathRoot,
	})
	parts := strings.Split(path, separator)
	startIndex := 2
	pathSoFar := pathRoot
	for i, value := range parts {
		if i < startIndex || value == "" {
			continue
		}

		part := fmt.Sprintf("%s%s", value, separator)
		if dataType == "files" && i == len(parts)-1 {
			part = value
		}
		pathSoFar = fmt.Sprintf("%s%s", pathSoFar, part)

		mapping = append(mapping, &api.PathPart{
			Name: part,
			Path: pathSoFar,
		})
	}

	return mapping, nil
}

// getStructFromCompressedData decompresses zlib-compressed
// data and returns a struct for the decompressed data.
func getStructFromCompressedData(data []byte, s *structpb.Struct) error {
	r, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return errors.New("Unable to decompress data")
	}
	buf := new(strings.Builder)
	_, err = io.Copy(buf, r)
	if err != nil {
		return errors.New("Unable to decompress data")
	}
	uncompressedStr := buf.String()
	err = json.Unmarshal([]byte(uncompressedStr), &s)
	if err != nil {
		return errors.New("Unable to decompress data: json unmarshal error")
	}

	return nil
}

// compressString compresses the given str argument using
// zlib package.
func compressString(str string) (string, []byte, error) {
	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	_, err := w.Write([]byte(str))
	if err != nil {
		return "", []byte{}, errors.New("Unable to compress data")
	}
	w.Close()

	compressedWellFormedBytes := b.Bytes()

	return str, compressedWellFormedBytes, nil
}
