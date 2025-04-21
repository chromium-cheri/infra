// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testingtools

import (
	"io/ioutil"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

func GetResourceInTestDir(t testing.TB, resoureRelPath string) string {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("error:%v", err)
	}
	testDir := cwd
	filePath := path.Join(testDir, resoureRelPath)

	if _, err := os.Stat(filePath); err != nil {
		t.Error("Test ressource is not present:", resoureRelPath)
		t.Error("                Absolute path:", filePath)
		PrintFilesTestDirectory(t)
		t.Fatal()
	}
	return filePath
}

func GetResourceInWorkspaceDir(t testing.TB, resoureRelPath string) string {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("error:%v", err)
	}
	token := ".runfiles"
	tokenIndex := strings.LastIndex(cwd, token)
	workspaceDir := cwd[:tokenIndex+len(token)]
	filePath := path.Join(workspaceDir, resoureRelPath)

	if _, err := os.Stat(filePath); err != nil {
		t.Error("Workspace ressource is not present:", resoureRelPath)
		t.Error("                     Absolute path:", filePath)
		PrintFilesWorkspaceDirectory(t)
		t.Fatal()
	}
	return filePath
}

func GetResourceGlobInWorkspaceDir(t testing.TB, resourePattern string) []string {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("error:%v", err)
	}
	token := ".runfiles"
	tokenIndex := strings.LastIndex(cwd, token)
	workspaceDir := cwd[:tokenIndex+len(token)]
	rootedGlob := path.Join(workspaceDir, resourePattern)

	files, err := filepath.Glob(rootedGlob)
	if err != nil {
		t.Error("Error in evaluating resource glob in workspace dir:", resourePattern)
		t.Error("The glob as trasformed into:", rootedGlob)
		t.Fatal()
	}
	return files
}

func PrintFilesTestDirectory(t testing.TB) {
	cwd, err := os.Getwd()
	if err != nil {
		log.Fatalf("error:%v", err)
	}
	t.Log("")
	t.Log("Current working dir:", cwd)
	testDir := path.Dir(path.Dir(cwd))
	t.Log("Test dir           :", testDir)
	printFilesInTree(t, testDir)
}

func PrintFilesWorkspaceDirectory(t testing.TB) {
	cwd, err := os.Getwd()
	if err != nil {
		log.Fatalf("error:%v", err)
	}
	t.Log("")
	t.Log("Current working dir:", cwd)
	token := ".runfiles"
	tokenIndex := strings.LastIndex(cwd, token)
	workspaceDir := cwd[:tokenIndex+len(token)]
	t.Log("Workspace dir      :", workspaceDir)
	printFilesInTree(t, workspaceDir)
}

func printFilesInTree(t testing.TB, dir string) {
	printFilesInTreeInt(t, "*   ", dir, dir)
}

func printFilesInTreeInt(t testing.TB, prefix string, rootdir string, dir string) {
	t.Log(prefix, "Dir:", dir[len(rootdir):])
	files, err := ioutil.ReadDir(dir)
	if err != nil {
		log.Fatal(err)
	}

	for _, file := range files {
		if !file.IsDir() {
			t.Log(prefix, file.Name())
		}
	}
	for _, file := range files {
		if file.IsDir() {
			printFilesInTreeInt(t, prefix+"   ", rootdir, path.Join(dir, file.Name()))
		}
	}
}
