// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package fs

import (
	"fmt"
	"sync"

	"go.chromium.org/infra/build/gong/gn/parse"
	"go.chromium.org/infra/build/gong/gn/syntax"
)

// InputFileManager manages loading and parsing files from disk. This doesn't
// actually have any context for executing the results, so potentially multiple
// configs could use the same input file (saving parsing).
//
// Operations on the InputFileManager are threadsafe.
type InputFileManager struct {
	mu         sync.Mutex
	inputFiles map[SourceFile]*inputFileData
}

// MakeInputFileManager returns a ready-to-use InputFileManager.
func MakeInputFileManager() InputFileManager {
	return InputFileManager{
		inputFiles: map[SourceFile]*inputFileData{},
	}
}

// InputFileResolver is the interface implemented by an object that can resolve
// an input SourceFile into an absolute OS path.
type InputFileResolver interface {
	// FullPath returns the full absolute OS path corresponding to the given
	// file in the root source tree.
	FullPath(file SourceFile) string
	// FullPathSecondary returns the absolute OS path inside the secondary
	// source path. Will return an empty string if the secondary source path
	// is empty. When loading a buildfile, the FullPath should always be
	// consulted first.
	FullPathSecondary(file SourceFile) string
	// HasSecondarySourcePath returns whether an alternate directory tree to
	// find input files is available. This behavior is intended to be used when
	// BUILD.gn files can't be checked in to certain source directories for
	// whatever reason.
	HasSecondarySourcePath() bool
}

// inputFileData is InputFileManager's internal representation of load states.
type inputFileData struct {
	// file is the input file. Unsafe to read until loaded is true.
	file     InputFile
	loaded   bool
	loadChan chan FileLoadResult
	// syncInvocation indicates whether this file was loaded synchronously.
	syncInvocation bool
	tokens         []syntax.Token
	// parsedRoot is nil before the file is loaded or if loading failed.
	parsedRoot parse.ParseNode
	parseError error
}

// FileLoadResult wraps the result of a file load.
type FileLoadResult struct {
	Root  parse.ParseNode
	Error error
}

// AsyncLoadFile loads the given file, returning a channel which receives the load result.
func (m *InputFileManager) AsyncLoadFile(origin syntax.LocationRange, inputFileResolver InputFileResolver, fileName SourceFile) <-chan FileLoadResult {
	m.mu.Lock()
	defer m.mu.Unlock()

	var data *inputFileData
	var ok bool
	if data, ok = m.inputFiles[fileName]; !ok {
		// New file, schedule load.
		inputFileData := &inputFileData{
			file: InputFile{
				name: fileName,
			},
			loadChan: make(chan FileLoadResult, 1),
		}
		go func() {
			err := m.loadFile(origin, inputFileResolver, fileName, &inputFileData.file)
			inputFileData.loadChan <- FileLoadResult{Root: inputFileData.parsedRoot, Error: err}
			close(inputFileData.loadChan)
		}()
		m.inputFiles[fileName] = inputFileData
		return inputFileData.loadChan
	} else {
		// Prevent mixing async and sync loads. See SyncLoadFile for discussion.
		// NOTE TO CODE REVIEWERS:
		// This below error is a direct port from C++ GN. In the interests of
		// retaining a similar design to C++ GN, importantly, *keeping error
		// messages identical where possible*, the error message has been
		// ported over *as-is*.
		if data.syncInvocation {
			data.loadChan <- FileLoadResult{
				Root: nil,
				Error: syntax.MakeErrorAt(origin.Begin(), []syntax.LocationRange{origin},
					"Load type mismatch.", fmt.Sprintf("The file \"%s\""+
						"was previously loaded\n"+
						"synchronously (via an import) and now you're trying to load "+
						"it "+
						"asynchronously\n(via a deps rule). This is a class 2 "+
						"misdemeanor: "+
						"a single input file must\nbe loaded the same way each time to "+
						"avoid blowing my tiny, tiny mind.", fileName.value.Value())),
			}
			close(data.loadChan)
			return data.loadChan
		}

		if data.loaded {
			// Can just directly return the result.
			resultChan := make(chan FileLoadResult, 1)
			resultChan <- FileLoadResult{Root: data.parsedRoot, Error: nil}
			close(resultChan)
			return resultChan
		}
		// Load is pending on this file still.
		return data.loadChan
	}
}

// SyncLoadFile loads and parses the given file synchronously, returning the root block
// corresponding to the parsed result.
func (m *InputFileManager) SyncLoadFile(origin syntax.LocationRange, inputFileResolver InputFileResolver, fileName SourceFile) (parse.ParseNode, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var data *inputFileData
	var ok bool
	if data, ok = m.inputFiles[fileName]; !ok {
		// Haven't seen this file yet, start loading right now.
		inputFileData := &inputFileData{
			file: InputFile{
				name: fileName,
			},
			// The loadChan is still needed for sync loads in case another
			// goroutine wants to load the same file as well.
			loadChan: make(chan FileLoadResult, 1),
		}
		inputFileData.syncInvocation = true
		m.inputFiles[fileName] = inputFileData
		data = m.inputFiles[fileName]

		m.mu.Unlock()
		err := m.loadFile(origin, inputFileResolver, fileName, &data.file)
		m.mu.Lock()

		// Populate the loadChan for any sync loads waiting for the result.
		// Doing this after taking back the mutex means we prioritize the first waiter.
		// Other sync waiters will need to take back the mutex before completing.
		data.loadChan <- FileLoadResult{Root: data.parsedRoot, Error: err}
		close(data.loadChan)

		// We need to return now if there was an error.
		if err != nil {
			return nil, err
		}
	} else {
		// This file has either been loaded or is pending loading.
		// NOTE TO CODE REVIEWERS:
		// This below code block is a direct port of C++ GN, including both the comment
		// and cute error message. In the interests of retaining a similar design to
		// C++ GN, and importantly, *keeping error messages identical where possible*,
		// the comment and error message have been ported over *as-is*.
		if !data.syncInvocation {
			// Don't allow mixing of sync and async loads. If an async load is
			// scheduled and then a bunch of threads need to load it synchronously
			// and block on it loading, it could deadlock or at least cause a lot
			// of wasted CPU while those threads wait for the load to complete (which
			// may be far back in the input queue).
			//
			// We could work around this by promoting the load to a sync load. This
			// requires a bunch of extra code to either check flags and likely do
			// extra locking (bad) or to just do both types of load on the file and
			// deal with the race condition.
			//
			// I have no practical way to test this, and generally we should have
			// all include files processed synchronously and all build files
			// processed asynchronously, so it doesn't happen in practice.
			return nil, syntax.MakeErrorAt(origin.Begin(), []syntax.LocationRange{origin},
				"Load type mismatch.", fmt.Sprintf("The file \"%s\""+
					"was previously loaded\n"+
					"asynchronously (via a deps rule) and now you're trying "+
					"to load it "+
					"synchronously.\nThis is a class 2 misdemeanor: a single "+
					"input file "+
					"must be loaded the same way\neach time to avoid blowing "+
					"my tiny, "+
					"tiny mind.", fileName.value.Value()))
		}

		if !data.loaded {
			// Wait for the already-pending sync load to complete.
			m.mu.Unlock()
			result := <-data.loadChan
			m.mu.Lock()
			return result.Root, result.Error
		}
	}

	// The other load could have failed. It is possible that this thread's error
	// will be reported to the scheduler before the other thread's (and the first
	// error reported "wins"). Forward the parse error from the other load for
	// this thread so that the error message is useful.
	if data.parsedRoot == nil {
		return nil, data.parseError
	}
	return data.parsedRoot, nil
}

// loadFile performs the load using doLoadFile, and populates the input file's inputFileData struct with the results.
func (m *InputFileManager) loadFile(origin syntax.LocationRange, inputFileResolver InputFileResolver, name SourceFile, file *InputFile) error {
	root, tokens, err := doLoadFile(origin, inputFileResolver, name, file)

	// Done loading, need to take lock now to populate results.
	m.mu.Lock()
	defer m.mu.Unlock()
	data := m.inputFiles[name]
	if err != nil {
		data.loaded = true
		data.parseError = err
		return err
	}
	data.loaded = true
	data.tokens = tokens
	data.parsedRoot = root
	return nil
}

// doLoadFile performs the actual load. It doesn't care about the inputFileData struct, it just returns the root
// parse node and the AST tree.
func doLoadFile(origin syntax.LocationRange, inputFileResolver InputFileResolver, name SourceFile, file *InputFile) (parse.ParseNode, []syntax.Token, error) {
	// Read.
	primaryPath := inputFileResolver.FullPath(name)
	if err := file.load(primaryPath); err != nil {
		if inputFileResolver.HasSecondarySourcePath() {
			secondaryPath := inputFileResolver.FullPathSecondary(name)
			if err = file.load(secondaryPath); err != nil {
				return nil, nil, syntax.MakeErrorAt(origin.Begin(), []syntax.LocationRange{origin},
					"Can't load input file.",
					// NOTE TO CODE REVIEWERS:
					// Yes, the quoting behavior is inconsistent between this error message
					// and below, this is intentional to be consistent with C++ GN.
					// See https://source.chromium.org/gn/gn/+/main:src/gn/input_file_manager.cc;l=58-75;drc=8bd36a27c0764c869d40ac4102a24720b781b389
					fmt.Sprintf("Unable to load:\n  %s\nI also checked in the secondary tree for:\n  %s",
						primaryPath, secondaryPath))
			}
		} else {
			return nil, nil, syntax.MakeErrorAt(origin.Begin(), []syntax.LocationRange{origin},
				fmt.Sprintf("Unable to load %q.", primaryPath), "")
		}
	}

	// Tokenize.
	tokens, err := syntax.Tokenize(file)
	if err != nil {
		return nil, nil, err
	}

	// Parse.
	root, err := parse.Parse(tokens)
	if err != nil {
		return nil, nil, err
	}

	return root, tokens, nil
}
