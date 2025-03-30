// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execution

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"time"

	"github.com/bazelbuild/remote-apis-sdks/go/pkg/digest"
	repb "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
	"github.com/gammazero/deque"
	"github.com/google/uuid"
	iradix "github.com/hashicorp/go-immutable-radix/v2"

	"go.chromium.org/infra/build/kajiya/blobstore"
)

type KajiyaFile struct {
	Name     string
	Digest   digest.Digest
	Mtime    time.Time
	UnixMode fs.FileMode
}

type KajiyaSymlink struct {
	Name   string
	Target string
}

type fileType int

const (
	unknown fileType = iota
	file
	directory
)

type KajiyaOutput struct {
	Name string
	Type fileType
}

type KajiyaDirectory struct {
	Digest   digest.Digest
	Files    []KajiyaFile
	Symlinks []KajiyaSymlink
	Dirs     []string
	Outputs  []KajiyaOutput

	Mtime    time.Time
	UnixMode fs.FileMode
}

type DirectoryTrie = iradix.Tree[*KajiyaDirectory]

// KajiyaAction contains all the information needed to execute an action.
type KajiyaAction struct {
	// A unique identifier for this execute operation.
	opName uuid.UUID

	// Digests for the action, command, and input root.
	actionDigest    digest.Digest
	commandDigest   digest.Digest
	inputRootDigest digest.Digest

	// Parameters influencing the use of caching.
	doNotCache bool

	// Parameters influencing the execution.
	args           []string
	envVars        map[string]string
	workingDir     string
	inputDirs      map[digest.Digest]*repb.Directory
	inputTrie      *DirectoryTrie
	timeout        time.Duration
	platform       map[string][]string
	containerImage string

	// Parameters influencing the handling of outputs.
	captureWholeTree bool

	// Results of the execution.
	exitCode     int32
	stdOutDigest digest.Digest
	stdErrDigest digest.Digest
}

// ActionFromRequest creates a new KajiyaAction from an ExecuteRequest.
func ActionFromRequest(action *repb.Action, cas *blobstore.ContentAddressableStorage) (ka *KajiyaAction, err error) {
	ka = &KajiyaAction{
		doNotCache: action.DoNotCache,
	}

	// Verify that the timeout is well-formed.
	if action.Timeout != nil {
		err := action.Timeout.CheckValid()
		if err != nil {
			return nil, fmt.Errorf("timeout is not a valid duration: %w", err)
		}
		ka.timeout = action.Timeout.AsDuration()
	}

	// Fetch the Command from the CAS.
	ka.commandDigest, err = digest.NewFromProto(action.CommandDigest)
	cmd, err := cas.GetCommand(ka.commandDigest)
	if err != nil {
		return nil, err
	}
	ka.args = cmd.Arguments

	// Build a map of environment variables.
	ka.envVars = make(map[string]string)
	prevName := ""
	for _, v := range cmd.EnvironmentVariables {
		if v.Name <= prevName {
			return nil, fmt.Errorf("environment variable names must be sorted and unique, but %q <= %q", v.Name, prevName)
		}
		prevName = v.Name

		ka.envVars[v.Name] = v.Value
	}

	// Build a map of platform properties. REAPI v2.2+ says that the action's platform
	// properties take precedence over the command's, if both are present.
	p := action.Platform
	if p == nil {
		p = cmd.GetPlatform() //nolint:staticcheck
	}
	ka.platform = make(map[string][]string)
	if p != nil {
		prevName = ""
		for _, prop := range p.Properties {
			// Note: Duplicate property names are explicitly allowed in the spec.
			if prop.Name < prevName {
				return nil, fmt.Errorf("platform properties must be sorted by name, but %q < %q", prop.Name, prevName)
			}
			prevName = prop.Name

			ka.platform[prop.Name] = append(ka.platform[prop.Name], prop.Value)
		}
	}

	if containerImages, ok := ka.platform["container-image"]; ok {
		if len(containerImages) != 1 {
			return nil, fmt.Errorf("platform property container-image must have exactly one value, but got %d", len(containerImages))
		}
		ka.containerImage = containerImages[0]
	}

	// Convert the input root to a radix trie.
	ka.inputTrie, ka.inputDirs, err = treeToTrie(cas, action.InputRootDigest)
	if err != nil {
		return nil, err
	}

	// Validate the working directory.
	ka.workingDir = cmd.WorkingDirectory
	if ka.workingDir == "" {
		ka.workingDir = "."
	}
	if ka.workingDir != filepath.Clean(ka.workingDir) {
		return nil, fmt.Errorf("working directory is not a clean path, wanted %q, got %q", ka.workingDir, cmd.WorkingDirectory)
	}
	if _, ok := ka.inputTrie.Get([]byte(ka.workingDir + "/")); !ok {
		return nil, fmt.Errorf("working directory %q not found in input root", ka.workingDir)
	}

	// Add the output paths to our trie.
	if len(cmd.OutputPaths) > 0 { // REAPI v2.1+
		if len(cmd.OutputPaths) == 1 && cmd.OutputPaths[0] == "" {
			ka.captureWholeTree = true
		} else {
			ka.addOutputsToTrie(cmd.OutputPaths, unknown)
		}
	} else { // REAPI v2.0 (deprecated)
		if len(cmd.OutputDirectories) == 1 && cmd.OutputDirectories[0] == "" { //nolint:staticcheck
			ka.captureWholeTree = true
		} else {
			ka.addOutputsToTrie(cmd.OutputDirectories, directory) //nolint:staticcheck
			ka.addOutputsToTrie(cmd.OutputFiles, file)            //nolint:staticcheck
		}
	}

	return ka, nil
}

func (ka *KajiyaAction) addOutputsToTrie(outputs []string, ft fileType) error {
	if len(outputs) == 0 {
		return nil
	}

	prevName := ""
	for _, path := range outputs {
		if path <= prevName {
			return fmt.Errorf("output paths must be sorted and unique, but %q <= %q", path, prevName)
		}
		prevName = path

		if strings.HasPrefix(path, "/") || strings.HasSuffix(path, "/") || path != filepath.Clean(path) || path == "." {
			return fmt.Errorf("invalid output path %q (has a leading or trailing slash, or is not clean)", path)
		}

		path = filepath.Join(ka.workingDir, path)
		if !filepath.IsLocal(path) {
			return fmt.Errorf("output path %q escapes the input root", path)
		}
		parentPath, parent, _ := ka.inputTrie.Root().LongestPrefix([]byte(path))
		if parentPath[len(parentPath)-1] != '/' {
			panic("parent path does not end with a slash")
		}
		pathInParent := strings.TrimPrefix(path, string(parentPath))
		parent.Outputs = append(parent.Outputs, KajiyaOutput{Name: pathInParent, Type: ft})
	}
	return nil
}

func convertUnixMode(explicitMode uint32, isExecutable bool) (fs.FileMode, error) {
	if explicitMode != 0 {
		if explicitMode&^0777 != 0 {
			return 0, fmt.Errorf("invalid mode %o", explicitMode)
		}
		return fs.FileMode(explicitMode), nil
	}

	if isExecutable {
		return 0755, nil
	}
	return 0644, nil
}

func treeToTrie(cas *blobstore.ContentAddressableStorage, rootDigest *repb.Digest) (*DirectoryTrie, map[digest.Digest]*repb.Directory, error) {
	dirQueue := deque.New[*repb.DirectoryNode]()
	trieBuilder := iradix.New[*KajiyaDirectory]().Txn()
	dirMap := make(map[digest.Digest]*repb.Directory)
	missingBlobs := make([]digest.Digest, 0)

	// Iteratively add directories to the trie.
	dirQueue.PushBack(&repb.DirectoryNode{Digest: rootDigest, Name: "./"})
	for dirQueue.Len() > 0 {
		dirNode := dirQueue.PopFront()

		// Get the directory from the CAS.
		dirDigest, err := digest.NewFromProto(dirNode.Digest)
		if err != nil {
			return nil, nil, err
		}
		dir, err := cas.GetDirectory(dirDigest)
		if err != nil {
			var mberr *blobstore.MissingBlobsError
			if errors.As(err, &mberr) {
				missingBlobs = append(missingBlobs, mberr.Blobs...)
				continue
			}
			return nil, nil, err
		}
		unixMode, err := convertUnixMode(dir.GetNodeProperties().GetUnixMode().GetValue(), true)
		if err != nil {
			return nil, nil, fmt.Errorf("directory %q: %w", dirNode.Name, err)
		}
		kd := KajiyaDirectory{
			Digest:   dirDigest,
			Files:    make([]KajiyaFile, 0, len(dir.Files)),
			Symlinks: make([]KajiyaSymlink, 0, len(dir.Symlinks)),
			Dirs:     make([]string, 0, len(dir.Directories)),
			UnixMode: unixMode,
		}
		if dir.GetNodeProperties().GetMtime() != nil {
			kd.Mtime = dir.NodeProperties.Mtime.AsTime()
		}

		dirMap[dirDigest] = dir

		prevName := ""
		for _, file := range dir.Files {
			if file.Name <= prevName {
				return nil, nil, fmt.Errorf("file names must be sorted and unique, but %q <= %q", file.Name, prevName)
			}
			prevName = file.Name

			// Validate the file name.
			if file.Name == "" {
				return nil, nil, fmt.Errorf("file name must not be empty")
			}
			if strings.IndexByte(file.Name, '/') >= 0 {
				return nil, nil, fmt.Errorf("file name %q contains path separators", file.Name)
			}

			// Check if the file is present in the CAS.
			fileDigest, err := digest.NewFromProto(file.Digest)
			if err != nil {
				return nil, nil, err
			}
			if !cas.Has(fileDigest) {
				missingBlobs = append(missingBlobs, fileDigest)
			}

			// Construct a KajiyaFile for this file and add it to the directory.
			unixMode, err := convertUnixMode(file.GetNodeProperties().GetUnixMode().GetValue(), file.IsExecutable)
			if err != nil {
				return nil, nil, fmt.Errorf("file %q: %w", file.Name, err)
			}
			kf := KajiyaFile{
				Name:     file.Name,
				Digest:   fileDigest,
				UnixMode: unixMode,
			}
			if file.GetNodeProperties().GetMtime() != nil {
				kf.Mtime = file.NodeProperties.Mtime.AsTime()
			}
			kd.Files = append(kd.Files, kf)
		}

		prevName = ""
		for _, symlink := range dir.Symlinks {
			if symlink.Name <= prevName {
				return nil, nil, fmt.Errorf("symlink names must be sorted and unique, but %q <= %q", symlink.Name, prevName)
			}
			prevName = symlink.Name

			// Validate the symlink name and target.
			if symlink.Name == "" {
				return nil, nil, fmt.Errorf("symlink name must not be empty")
			}
			if strings.IndexByte(symlink.Name, '/') >= 0 {
				return nil, nil, fmt.Errorf("symlink name %q contains path separators", symlink.Name)
			}
			if filepath.IsAbs(symlink.Target) {
				return nil, nil, fmt.Errorf("symlink %q points to absolute path %q", symlink.Name, symlink.Target)
			}
			if symlink.GetNodeProperties().GetMtime() != nil {
				return nil, nil, fmt.Errorf("symlink %q specifies an mtime, which is unsupported", symlink.Name)
			}
			if symlink.GetNodeProperties().GetUnixMode() != nil {
				return nil, nil, fmt.Errorf("symlink %q specifies a unix mode, which is unsupported", symlink.Name)
			}
			kd.Symlinks = append(kd.Symlinks, KajiyaSymlink{
				Name:   symlink.Name,
				Target: symlink.Target,
			})
		}

		prevName = ""
		for _, subDir := range dir.Directories {
			if subDir.Name <= prevName {
				return nil, nil, fmt.Errorf("directory names must be sorted and unique, but %q <= %q", subDir.Name, prevName)
			}
			prevName = subDir.Name

			// Validate the subdirectory name and target.
			if subDir.Name == "" {
				return nil, nil, fmt.Errorf("directory name must not be empty")
			}
			if strings.IndexByte(subDir.Name, '/') >= 0 {
				return nil, nil, fmt.Errorf("directory name %q contains path separators", subDir.Name)
			}

			kd.Dirs = append(kd.Dirs, subDir.Name)

			// Prepend the parent directory's name so that we can insert the node with its full path into the trie.
			subDir.Name = filepath.Join(dirNode.Name, subDir.Name)
			dirQueue.PushBack(subDir)
		}

		// Add the directory to the trie. Ensure that the directory name ends with a slash,
		// so that we can prefix-match paths safely in the trie later.
		if _, didUpdate := trieBuilder.Insert([]byte(dirNode.Name+"/"), &kd); didUpdate {
			return nil, nil, fmt.Errorf("duplicate directory name in tree %q", dirNode.Name)
		}
	}

	if len(missingBlobs) > 0 {
		return nil, nil, &blobstore.MissingBlobsError{Blobs: missingBlobs}
	}

	return trieBuilder.Commit(), dirMap, nil
}
