// Package main implements the Hello analyzer.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"infra/tricium/api/v1"
)

func main() {
	msg := &tricium.Data_Results{
		Platforms: 0,
		Comments: []*tricium.Data_Comment{
			{
				Category: "Hello",
				Message:  "Hello",
			},
		},
	}
	json, err := json.Marshal(msg)
	if err != nil {
		panic(fmt.Sprintf("failed to marshal message: %v", err))
	}
	path := tricium.ResultsPath
	os.MkdirAll(filepath.Dir(path), os.ModePerm)
	f, err := os.Create(path)
	if err != nil {
		panic(fmt.Sprintf("failed to create file: %v", err))
	}
	defer f.Close()
	if _, err := f.Write(json); err != nil {
		panic(fmt.Sprintf("failed to write to file: %v", err))
	}
}
