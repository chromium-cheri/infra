// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bufio"
	"encoding/json"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"

	"github.com/golang/protobuf/ptypes"
	"go.chromium.org/luci/common/data/stringset"
	"go.chromium.org/luci/common/logging"

	kpb "infra/cmd/package_index/kythe/proto"
)

// clangUnit contains all the JSON information for a given clang target.
type clangUnit struct {
	Directory string `json:"directory"`
	Command   string `json:"command"`
	File      string `json:"file"`
}

// clangProcessInfo contains a clangUnit struct and filepath filename
// for a clang target.
type clangProcessInfo struct {
	unit        clangUnit
	filepathsFn string
}

// clangUnits is a list of all clang units to be processed.
var clangUnits []*clangProcessInfo

func (ip *indexPack) parseCompDb(dataFileChannel chan<- string) error {
	// Clear clangUnits for tests.
	clangUnits = nil

	// Parse JSON
	var entries []clangUnit
	dat, err := ioutil.ReadFile(ip.compDbPath)
	if err != nil {
		return err
	}
	json.Unmarshal(dat, &entries)

	// Keeps track of the '*.filepaths' files already processed.
	filepathsSet := stringset.New(55000) // 55000 is a little bigger than number compdb entries.
	for _, entry := range entries {
		filepathsFn := filepath.Join(entry.Directory, entry.File+".filepaths")

		// We don't want to fail if one of the filepaths doesn't exist. However we
		// keep track of it.
		if _, err := os.Stat(filepathsFn); os.IsNotExist(err) {
			continue
		}

		// For some reason, the compilation database contains the same targets more
		// than once. However we have just one file containing the file paths of
		// the involved files. So we can skip this entry if we already processed
		// it.
		if filepathsSet.Has(filepathsFn) {
			continue
		}
		filepathsSet.Add(filepathsFn)

		clangUnits = append(clangUnits, &clangProcessInfo{entry, filepathsFn})

		// All file paths given in the *.filepaths file are either absolute paths
		// or relative to the directory entry in the compilation database.
		file, err := os.Open(filepathsFn)
		if err != nil {
			return err
		}
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			// Each line in the '*.filepaths' file references the path to a source
			// file involved in the compilation.
			fname := strings.ReplaceAll(strings.TrimSpace(scanner.Text()), "//", "/")
			if !filepath.IsAbs(fname) {
				fname = filepath.Join(entry.Directory, fname)
			}

			// We should not package builtin clang header files, see
			// crbug.com/513826
			if strings.Contains(fname, "third_party/llvm-build") {
				continue
			}
			dataFileChannel <- fname

			// .pb.h.meta file is required for CC/PB cross references
			if _, err := os.Stat(filepath.Join(fname + ".meta")); err == nil && strings.HasSuffix(fname, ".pb.h") {
				dataFileChannel <- fname + ".meta"
			}
		}

		if err = file.Close(); err != nil {
			return err
		}
	}
	return nil
}

// sendClangUnits sends clangProcessInfo structs to clangUnitOut.bUsed to send
// data to processClangTargets.
func (ip *indexPack) sendClangUnits(clangUnitOut chan<- *clangProcessInfo) {
	for _, unit := range clangUnits {
		clangUnitOut <- unit
	}
	close(clangUnitOut)
}

// processClangTarget adds a unit file based on the output of the clang translation_unit tool.
func (ip *indexPack) processClangTargets(clangUnitIn <-chan *clangProcessInfo,
	unitProtoChannel chan<- *kpb.CompilationUnit) error {
	for clangInfo := range clangUnitIn {
		// For each compilation unit, generate a CompilationUnit proto.
		unitProto := &kpb.CompilationUnit{}
		commandList, err := shellSplit(clangInfo.unit.Command)
		if err != nil {
			return err
		}
		logging.Debugf(ip.ctx, "Generating Translation Unit data for %s\nCompile command: %s",
			clangInfo.unit.File, clangInfo.unit.Command)

		// On some platforms, the |command_list| starts with the goma executable,
		// followed by the path to the clang executable (either clang++ or
		// clang-cl.exe). We want the clang executable to be the first parameter.
		for i, cmd := range commandList {
			if strings.Contains(cmd, "clang") {
				// Shorten the list of commands such that it starts with the path to
				// the clang executable.
				commandList = commandList[i:]
				break
			}
		}

		// Extract the output file argument.
		var outputFile string
		for i, cmd := range commandList {
			if cmd == "-o" && i+1 < len(commandList) {
				outputFile = commandList[i+1]
				break
			} else if strings.HasPrefix(cmd, "/Fo") {
				// Handle the Windows case.
				outputFile = cmd[len("/Fo"):]
				break
			}
		}

		if outputFile == "" {
			logging.Warningf(ip.ctx, "No output file path found for %s\n", clangInfo.unit.File)
		}

		if strings.Contains(commandList[0], "clang-cl") {
			// Convert any args starting with -imsvc to use forward slashes, since
			// this is what Kythe expects.
			for i, cmd := range commandList {
				if strings.HasPrefix(cmd, "-imsvc") {
					commandList[i] = strings.ReplaceAll(cmd, "\\", "/")
				}
			}

			// HACK ALERT: Here we define header guards to prevent Kythe from using
			// the CUDA wrapper headers, which cause indexing errors.
			// The standard Kythe extractor dumps header search state to help the
			// indexer find the right headers, but we don't do that in this script.
			// The below lines work around it by excluding the CUDA headers entirely.
			commandList = append(commandList,
				"-D__CLANG_CUDA_WRAPPERS_NEW",
				"-D__CLANG_CUDA_WRAPPERS_COMPLEX",
				"-D__CLANG_CUDA_WRAPPERS_ALGORITHM",
			)

			// Remove any args that may cause errors with the Kythe indexer.
			ln := 0
			for _, arg := range commandList {
				if isUnwantedWinArg(arg) {
					continue
				}
				commandList[ln] = arg
				ln++
			}
			commandList = commandList[:ln]
		}

		// This macro is used to guard Kythe-specific pragmas, so we must define it
		// for Kythe to see them. In particular the kythe_inline_metadata pragma we
		// insert into mojom generated files.
		commandList = append(commandList, "-DKYTHE_IS_RUNNING=1")

		file, err := os.Open(clangInfo.filepathsFn)
		if err != nil {
			return err
		}
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			fname := strings.TrimSpace(scanner.Text())
			// We should not package builtin clang header files, see
			// crbug.com/513826
			if strings.Contains(fname, "third_party/llvm-build") {
				continue
			}

			// The clang tool uses '//' to separate the system path where system
			// headers can be found from the relative path used in the #include
			// statement.
			if strings.Contains(fname, "//") {
				fname = strings.ReplaceAll(fname, "//", "/")
			}
			fnameFullpath, err := ip.addClangFile(fname, clangInfo.unit.Directory, unitProto)
			if err != nil {
				return err
			}

			// .pb.h.meta file is required for CC/PB cross references
			if _, err := os.Stat(fnameFullpath + ".meta"); err == nil && strings.HasSuffix(fname, ".pb.h") {
				ip.addClangFile(fname+".meta", clangInfo.unit.Directory, unitProto)
			}
		}

		if err = file.Close(); err != nil {
			return err
		}

		unitProto.SourceFile = append(unitProto.SourceFile, clangInfo.unit.File)
		unitProto.WorkingDirectory = convertPathToForwardSlashes(clangInfo.unit.Directory)
		unitProto.OutputKey = outputFile
		unitProto.VName = &kpb.VName{
			Corpus:   corpusForFile(ip.ctx, clangInfo.unit.File, ip.corpus),
			Language: "c++",
		}

		// Add the build config if specified.
		if ip.buildConfig != "" {
			details := &kpb.BuildDetails{
				BuildConfig: ip.buildConfig,
			}
			any, err := ptypes.MarshalAny(details)
			if err != nil {
				return err
			}
			any.TypeUrl = "kythe.io/proto/kythe.proto.BuildDetails"
			unitProto.Details = append(unitProto.Details, any)
		}

		// Disable all warnings with -w so that the indexer can run successfully.
		// The job of the indexer is to index the code, not to verify it. Warnings
		// we actually care about should show up in the compile step.
		unitProto.Argument = append(unitProto.Argument, commandList...)
		unitProto.Argument = append(unitProto.Argument, "-w")
		unitProtoChannel <- unitProto
	}
	return nil
}

// addClangFile adds required input to unitProto and returns full path to file
// that was added. Used as a helper function in processClangTarget.
func (ip *indexPack) addClangFile(fname, dir string, unitProto *kpb.CompilationUnit) (string, error) {
	fnameFullpath, err := filepath.Abs(filepath.Join(dir, fname))
	if err != nil {
		return "", err
	}

	hash, ok := ip.hashMaps.Filehash(fnameFullpath)
	if !ok {
		logging.Warningf(ip.ctx, "No information about required input file %s\n", fnameFullpath)
		return "", nil
	}

	// Handle absolute paths - when normalizing we assume paths are
	// relative to the output directory (e.g. src/out/Debug).
	if filepath.IsAbs(fname) {
		fnameRel, err := filepath.Rel(dir, fname)
		if err != nil {
			return "", err
		}
		fname = fnameRel
	}

	vname := &kpb.VName{}
	setVnameForFile(ip.ctx, vname, convertPathToForwardSlashes(normalizePath(ip.outDir, fname)), ip.corpus)
	requiredInput := &kpb.CompilationUnit_FileInput{
		VName: vname,
		Info: &kpb.FileInfo{
			Path:   convertPathToForwardSlashes(fname),
			Digest: hash,
		},
	}

	unitProto.RequiredInput = append(unitProto.GetRequiredInput(), requiredInput)
	return fnameFullpath, nil
}
