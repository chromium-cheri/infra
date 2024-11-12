// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execution

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/bazelbuild/remote-apis-sdks/go/pkg/digest"
	repb "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
	"github.com/gammazero/deque"
	"github.com/google/uuid"
	iradix "github.com/hashicorp/go-immutable-radix/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"infra/build/kajiya/blobstore"
)

type KajiyaDirectory struct {
	// The digest of the directory.
	Digest digest.Digest

	// The directory message.
	Dir *repb.Directory
}

type DirectoryTrie = iradix.Tree[KajiyaDirectory]

// KajiyaAction contains all the information needed to execute an action.
type KajiyaAction struct {
	// A unique identifier for this execute operation.
	opName uuid.UUID

	// Digests for the action, command, and input root.
	actionDigest    digest.Digest
	commandDigest   digest.Digest
	inputRootDigest digest.Digest

	// Parameters influencing the use of caching.
	skipCacheLookup bool
	doNotCache      bool

	// Parameters influencing the execution.
	args       []string
	envVars    map[string]string
	workingDir string
	inputDirs  map[digest.Digest]*repb.Directory
	inputTrie  *DirectoryTrie
	timeout    time.Duration
	platform   map[string][]string

	// Parameters influencing the handling of outputs.
	inlineStdOut      bool
	inlineStdErr      bool
	inlineOutputFiles []string
	outputPaths       []string

	// Results of the execution.
	exitCode     int32
	stdOutDigest digest.Digest
	stdErrDigest digest.Digest
}

// ActionFromRequest creates a new KajiyaAction from an ExecuteRequest.
func ActionFromRequest(req *repb.ExecuteRequest, cas *blobstore.ContentAddressableStorage) (*KajiyaAction, error) {
	// If the client explicitly specifies a DigestFunction, ensure that it's SHA256.
	if req.DigestFunction != repb.DigestFunction_UNKNOWN && req.DigestFunction != repb.DigestFunction_SHA256 {
		return nil, status.Errorf(codes.InvalidArgument, "hash function %q is not supported", req.DigestFunction.String())
	}

	// Generate a unique identifier for this operation.
	opName, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	// Fetch the Action from the CAS.
	actionDigest, err := digest.NewFromProto(req.ActionDigest)
	if err != nil {
		return nil, err
	}
	action, err := cas.GetAction(actionDigest)
	if err != nil {
		return nil, err
	}

	// Verify that the timeout is well-formed.
	if action.Timeout != nil {
		if action.Timeout.Seconds < 0 || action.Timeout.Nanos < 0 {
			return nil, fmt.Errorf("timeout is negative")
		}
		if action.Timeout.Nanos > 999_999_999 {
			return nil, fmt.Errorf("timeout nanos is too large")
		}
	}

	// Convert the timeout to a time.Duration.
	timeout := time.Duration(action.Timeout.Seconds)*time.Second + time.Duration(action.Timeout.Nanos)*time.Nanosecond

	// Fetch the Command from the CAS.
	cmdDigest, err := digest.NewFromProto(action.CommandDigest)
	cmd, err := cas.GetCommand(cmdDigest)
	if err != nil {
		return nil, err
	}

	// Build a map of environment variables.
	envVars := make(map[string]string)
	prevName := ""
	for _, v := range cmd.EnvironmentVariables {
		if v.Name <= prevName {
			return nil, fmt.Errorf("environment variable names must be sorted and unique, but %q <= %q", v.Name, prevName)
		}
		envVars[v.Name] = v.Value
	}

	// Build a map of platform properties. REAPI v2.2+ says that the action's platform
	// properties take precedence over the command's, if both are present.
	p := action.Platform
	if p == nil {
		p = cmd.GetPlatform() //nolint:staticcheck
	}
	platform := make(map[string][]string)
	if p != nil {
		prevName = ""
		for _, prop := range p.Properties {
			// Note: Duplicate property names are explicitly allowed in the spec.
			if prop.Name < prevName {
				return nil, fmt.Errorf("platform properties must be sorted by name, but %q < %q", prop.Name, prevName)
			}
			platform[prop.Name] = append(platform[prop.Name], prop.Value)
			prevName = prop.Name
		}
	}

	// Convert the input root to a radix trie.
	inputTrie, inputDirs, err := treeToTrie(cas, action.InputRootDigest)
	if err != nil {
		return nil, err
	}

	// Validate the output paths.
	outputPaths := cmd.OutputPaths // REAPI v2.1+
	if outputPaths == nil {
		// REAPI v2.0 (deprecated, but required for backwards compatibility)
		outputFiles, outputDirs := cmd.OutputFiles, cmd.OutputDirectories //nolint:staticcheck
		outputPaths = make([]string, len(outputFiles)+len(outputDirs))

		// We need to merge cmd.OutputFiles and cmd.OutputDirectories into a single []string.
		// The two slices should already be sorted, so we can merge them in O(n) time.
		// If the slices are not sorted, we will catch it below when we validate the output paths.
		i, j, k := 0, 0, 0
		for i < len(outputFiles) && j < len(outputDirs) {
			if outputFiles[i] < outputDirs[j] {
				outputPaths[k] = outputFiles[i]
				i++
			} else {
				outputPaths[k] = outputDirs[j]
				j++
			}
			k++
		}

		// Copy any remaining elements in one go. At most one of the two slices will have
		// remaining elements, so only one of the two copy operations will actually copy anything.
		copy(outputPaths[k:], outputFiles[i:])
		copy(outputPaths[k:], outputDirs[j:])
	}
	prevName = ""
	for _, path := range outputPaths {
		if path <= prevName {
			return nil, fmt.Errorf("output paths must be sorted and unique, but %q <= %q", path, prevName)
		}
		if strings.HasPrefix(path, "/") || strings.HasSuffix(path, "/") {
			return nil, fmt.Errorf("output path %q has a leading or trailing slash", path)
		}
		prevName = path
	}

	// Validate the working directory.
	workDir := cmd.WorkingDirectory
	if _, ok := inputTrie.Get([]byte(workDir)); !ok {
		return nil, fmt.Errorf("working directory %q not found in input root", workDir)
	}

	return &KajiyaAction{
		opName:            opName,
		actionDigest:      actionDigest,
		commandDigest:     cmdDigest,
		skipCacheLookup:   req.SkipCacheLookup,
		doNotCache:        action.DoNotCache,
		args:              cmd.Arguments,
		envVars:           envVars,
		workingDir:        workDir,
		inputDirs:         inputDirs,
		inputTrie:         inputTrie,
		timeout:           timeout,
		platform:          platform,
		inlineStdOut:      req.InlineStdout,
		inlineStdErr:      req.InlineStderr,
		inlineOutputFiles: req.InlineOutputFiles,
		outputPaths:       outputPaths,
	}, nil
}

func treeToTrie(cas *blobstore.ContentAddressableStorage, rootDigest *repb.Digest) (*DirectoryTrie, map[digest.Digest]*repb.Directory, error) {
	dirQueue := deque.New[*repb.DirectoryNode]()
	trieBuilder := iradix.New[KajiyaDirectory]().Txn()
	dirMap := make(map[digest.Digest]*repb.Directory)

	// Iteratively add directories to the trie.
	dirQueue.PushBack(&repb.DirectoryNode{Digest: rootDigest, Name: ""})
	for dirQueue.Len() > 0 {
		dirNode := dirQueue.PopFront()

		// Get the directory from the CAS.
		dirDigest, err := digest.NewFromProto(dirNode.Digest)
		if err != nil {
			return nil, nil, err
		}
		dir, err := cas.GetDirectory(dirDigest)
		if err != nil {
			return nil, nil, err
		}
		dirMap[dirDigest] = dir

		prevName := ""
		for _, file := range dir.Files {
			if strings.IndexByte(file.Name, '/') >= 0 {
				return nil, nil, fmt.Errorf("file name %q contains path separators", file.Name)
			}
			if file.Name <= prevName {
				return nil, nil, fmt.Errorf("file names must be sorted and unique, but %q <= %q", file.Name, prevName)
			}
			prevName = file.Name
		}

		prevName = ""
		for _, symlink := range dir.Symlinks {
			if strings.IndexByte(symlink.Name, '/') >= 0 {
				return nil, nil, fmt.Errorf("symlink name %q contains path separators", symlink.Name)
			}
			if filepath.IsAbs(symlink.Target) {
				return nil, nil, fmt.Errorf("symlink %q points to absolute path %q", symlink.Name, symlink.Target)
			}
			if symlink.Name <= prevName {
				return nil, nil, fmt.Errorf("symlink names must be sorted and unique, but %q <= %q", symlink.Name, prevName)
			}
			prevName = symlink.Name
		}

		prevName = ""
		for _, subDir := range dir.Directories {
			// Validate the subdirectory name.
			if subDir.Name == "" {
				return nil, nil, fmt.Errorf("directory name must not be empty")
			}
			if subDir.Name <= prevName {
				return nil, nil, fmt.Errorf("directory names must be sorted and unique, but %q <= %q", subDir.Name, prevName)
			}
			if strings.IndexByte(subDir.Name, '/') >= 0 {
				return nil, nil, fmt.Errorf("directory name %q contains path separators", subDir.Name)
			}

			// Prepend the parent directory's name so that we can insert the node with its full path into the trie.
			subDir.Name = filepath.Join(dirNode.Name, subDir.Name)
			dirQueue.PushBack(subDir)
			prevName = subDir.Name
		}

		// Add the directory to the trie.
		if _, didUpdate := trieBuilder.Insert([]byte(dirNode.Name), KajiyaDirectory{Digest: dirDigest, Dir: dir}); didUpdate {
			return nil, nil, fmt.Errorf("duplicate directory name in tree %q", dirNode.Name)
		}
	}

	return trieBuilder.Commit(), dirMap, nil
}
