// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package file

import (
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/golang/glog"
	"infra/logdog/core/butler/output"
	"infra/logdog/core/butler/stream"
	"infra/logdog/types"
)

const (
	// If a filename begins with this sequence, expand it.
	UserHomeExpansion = "~"
)

// Key used to identify an output in the outputs map.
type outputKey uint64

// Coverts a stream name to a path. This replaces characters, specifically path separators, with underscores.
func streamNameToPath(streamName types.StreamName) string {
	return strings.Map(func(r rune) rune {
		if os.IsPathSeparator(uint8(r)) {
			return '_'
		}

		switch r {
		case '/', '\\':
			return '_'

		default:
			return r
		}
	}, string(streamName))
}

// Expands a path, specifically substituting an opening UserHomeExpansion sequence with the appropriate
// home directory.
func expandPath(path string) (string, error) {
	path = strings.TrimSpace(path)
	if !strings.HasPrefix(path, UserHomeExpansion) {
		return path, nil
	}

	// Strip off the specific tilde component.
	var suffix string
	idx := strings.IndexRune(path, os.PathSeparator)
	if idx != -1 {
		path, suffix = path[:idx], path[idx:]
	}

	// Replace 'path' with the expanded form.
	var err error
	var expandUser *user.User
	if path == UserHomeExpansion {
		expandUser, err = user.Current()
	} else {
		expandUser, err = user.Lookup(path[len(UserHomeExpansion):])
	}
	if err != nil {
		return "", err
	}

	return filepath.Join(expandUser.HomeDir, suffix), nil
}

type Compression int

const (
	NoCompression   Compression = iota
	GzipCompression             = iota
)

// An OutputProvider that writes streams to files named after those streams.
type OutputProvider struct {
	OutputDir   string // Base output directory. If zero, the CWD will be used.
	Prefix      string // Base filename use. If zero, a timestamp-based name will be used.
	Compression Compression

	initPrefix    sync.Once                 // Initialize defaultPrefix exactly once.
	defaultPrefix string                    // The default base name. If no Prefix is supplied, this will be populated.
	outputs       map[outputKey]*fileOutput // Map of currently-running file outputs.
	outputsMutex  sync.Mutex                // Mutex to lock around outputs.
	nextOutputKey outputKey                 // The next output key to assign.
}

func (op *OutputProvider) createOutputFile(params *stream.Params) (*os.File, error) {
	// Identify our base directory; use CWD if one isn't defined.
	outputDir := op.OutputDir
	if outputDir == "" {
		if cwd, err := os.Getwd(); err != nil {
			return nil, err
		} else {
			outputDir = cwd
		}
	}

	// Expand the output directory.
	if path, err := expandPath(outputDir); err != nil {
		return nil, err
	} else {
		outputDir = path
	}

	// Test if the directory exists.
	if fileInfo, err := os.Stat(outputDir); err != nil {
		return nil, err
	} else if !fileInfo.IsDir() {
		return nil, fmt.Errorf("Output directory [%s] is not a directory", outputDir)
	}

	fileName := op.Prefix
	if fileName == "" {
		op.initPrefix.Do(func() {
			op.defaultPrefix = fmt.Sprintf("%d-", time.Now().Unix())
		})
		fileName = op.defaultPrefix
	}
	fileName += streamNameToPath(params.Name)

	// Add content type file suffix.
	switch params.ContentType {
	case types.ContentTypeText:
		fileName += ".txt"

	case types.ContentTypeBinary:
		fileName += ".bin"
	}

	// Generate the output file path.
	baseFilePath := filepath.Join(outputDir, fileName)

	// Find a file name that's not currently used. We'll append ".%d" to the end until we find one.
	var count uint
	filePath := baseFilePath
	var file *os.File
	for {
		glog.V(0).Infof("Trying file path [%s]", filePath)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			// File does not exist. Try creating it!
			file, err = os.Create(filePath)
			if err != nil {
				return nil, err
			}
			// File created successfully.
			break
		} else if err != nil {
			// Unexpected error.
			return nil, err
		}

		// Append extensions to our file path to try and create a unique name.
		glog.V(0).Infof("Output file path [%s] exists", filePath)
		filePath = fmt.Sprintf("%s.%d", baseFilePath, count)
		count += 1
	}

	return file, nil
}

// Registers an uninitialized output with a unique key.
func (op *OutputProvider) registerOutput(o *fileOutput) {
	op.outputsMutex.Lock()
	defer op.outputsMutex.Unlock()

	// Initialize the outputs map if necessary.
	if op.outputs == nil {
		op.outputs = make(map[outputKey]*fileOutput)
	}

	o.key = op.nextOutputKey
	op.nextOutputKey += 1
	op.outputs[o.key] = o
}

// Registers an uninitialized output with a unique key.
func (op *OutputProvider) unregisterOutput(o *fileOutput) {
	op.outputsMutex.Lock()
	defer op.outputsMutex.Unlock()
	delete(op.outputs, o.key)
}

func (op *OutputProvider) NewOutput(params *stream.Params) (output.MessageOutput, error) {
	file, err := op.createOutputFile(params)
	if err != nil {
		return nil, err
	}

	var writer io.WriteCloser
	switch op.Compression {
	case NoCompression:
		writer = file

	case GzipCompression:
		writer = gzip.NewWriter(file)

	default:
		panic("Unknown compression type.")
	}

	glog.V(0).Infof("Using output file path: [%s]", file.Name())
	o := &fileOutput{
		op:     op,
		w:      writer,
		file:   file,
		params: *params,
	}
	op.registerOutput(o)
	return o, nil
}

// Closes all registered outputs.
func (op *OutputProvider) dequeueAllOutputs() []*fileOutput {
	op.outputsMutex.Lock()
	defer op.outputsMutex.Unlock()

	outputList := make([]*fileOutput, len(op.outputs))
	if op.outputs != nil {
		for _, output := range op.outputs {
			outputList = append(outputList, output)
		}
	}
	op.outputs = nil
	return outputList
}

// Implements output.MessageOutputProvider.CloseAll
func (op *OutputProvider) CloseAll() {
	glog.V(1).Infoln("Received CloseAll(); closing outputs...")
	for _, output := range op.dequeueAllOutputs() {
		// Close the output. Don't bother unregistering, as we've already cleared the
		// output map.
		output.closeOutput(false)
	}
	glog.V(1).Infoln("All outputs closed.")
}

// Implementation of output.MessageOutput that writes to files.
type fileOutput struct {
	op     *OutputProvider           // The managing OutputProvider.
	key    outputKey                 // This output's key int he op outputs map.
	params stream.Params             // Stream parameters.
	stats  output.MessageOutputStats // Collected output statistics.

	w        io.WriteCloser // The output Writer. If nil, use file. Will be closed before file is.
	file     *os.File       // The underlying output file.
	finished bool           // Has a terminal message been received?
}

func (o *fileOutput) String() string {
	return fmt.Sprintf("FileOutput[%s => %s]", o.params.Name, o.file.Name())
}

// Implements output.MessageOutput
func (o *fileOutput) SendMessages(messages []*stream.Message) error {
	for _, msg := range messages {
		if o.finished {
			glog.Warningf("%s: Discarding message received after a terminal message: %s", o, msg)
			o.stats.DiscardedMessages += 1
			continue
		}

		switch o.params.ContentType {
		case types.ContentTypeText:
			for _, line := range msg.Lines {
				if count, err := fmt.Fprintln(o.writer(), line); err != nil {
					o.stats.Errors += 1
					return err
				} else {
					o.stats.SentBytes += uint64(count)
				}
			}

		case types.ContentTypeBinary:
			if count, err := o.writer().Write(msg.Data); err != nil {
				o.stats.Errors += 1
				return err
			} else {
				o.stats.SentBytes += uint64(count)
			}
		}

		o.stats.SentMessages += 1
	}
	return nil
}

// Implements output.MessageOutput
func (o *fileOutput) GetStats() output.MessageOutputStats {
	return o.stats
}

// Implements output.MessageOutput
func (o *fileOutput) Close() {
	o.closeOutput(true)
}

// Returns the writer object to use for output.
func (o *fileOutput) writer() io.Writer {
	if o.w != nil {
		return o.w
	}
	return o.file
}

// Internal function to close the output. If unregister is true, unregister from
// op. This is an optimization to avoid locking/unmapping everything on CloseAll.
func (o *fileOutput) closeOutput(unregister bool) {
	if o.w != nil {
		if err := o.w.Close(); err != nil {
			glog.Warningf("%s: Failed to close writer: %s", o, err)
		}
	}
	if err := o.file.Close(); err != nil {
		glog.Warningf("%s: Failed to close underlying file: %s", o, err)
	}
	if unregister {
		o.op.unregisterOutput(o)
	}
}
