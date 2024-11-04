// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execution

import (
	"fmt"
	"path/filepath"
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

type ExecuteOperation struct {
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
	inputTree  *iradix.Tree[digest.Digest]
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

// ActionFromRequest creates a new ExecuteOperation from an ExecuteRequest.
func ActionFromRequest(req *repb.ExecuteRequest, cas *blobstore.ContentAddressableStorage) (*ExecuteOperation, error) {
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

	// Fetch the Command from the CAS.
	cmdDigest := digest.NewFromProtoUnvalidated(action.CommandDigest)
	cmd, err := cas.GetCommand(cmdDigest)
	if err != nil {
		return nil, err
	}

	// Convert the input root to a radix tree.
	inputTree, err := radixTreeFromDirectory(cas, action.InputRootDigest)
	if err != nil {
		return nil, err
	}

	// Build a map of environment variables.
	envVars := make(map[string]string)
	for _, v := range cmd.EnvironmentVariables {
		envVars[v.Name] = v.Value
	}

	// Convert the timeout to a time.Duration.
	timeout := time.Duration(action.Timeout.Seconds)*time.Second + time.Duration(action.Timeout.Nanos)*time.Nanosecond

	// Build a map of platform properties. REAPI v2.2+ says that the action's platform
	// properties take precedence over the command's, if both are present.
	p := action.Platform
	if p == nil {
		p = cmd.GetPlatform() //nolint:staticcheck
	}
	platform := make(map[string][]string)
	if p != nil {
		for _, prop := range p.Properties {
			platform[prop.Name] = append(platform[prop.Name], prop.Value)
		}
	}

	return &ExecuteOperation{
		opName:        opName,
		actionDigest:  actionDigest,
		commandDigest: cmdDigest,
		// inputRootDigest:   inputRootDigest,
		skipCacheLookup:   req.SkipCacheLookup,
		doNotCache:        action.DoNotCache,
		args:              cmd.Arguments,
		envVars:           envVars,
		workingDir:        cmd.WorkingDirectory,
		inputTree:         inputTree,
		timeout:           timeout,
		platform:          platform,
		inlineStdOut:      req.InlineStdout,
		inlineStdErr:      req.InlineStderr,
		inlineOutputFiles: req.InlineOutputFiles,
		outputPaths:       cmd.OutputPaths,
	}, nil
}

func radixTreeFromDirectory(cas *blobstore.ContentAddressableStorage, rootDigest *repb.Digest) (*iradix.Tree[digest.Digest], error) {
	dirQueue := deque.New[*repb.DirectoryNode]()
	treeBuilder := iradix.New[digest.Digest]().Txn()

	// Iteratively add directories to the tree.
	dirQueue.PushBack(&repb.DirectoryNode{Digest: rootDigest, Name: ""})
	for dirQueue.Len() > 0 {
		dirNode := dirQueue.PopFront()

		// Get the directory from the CAS.
		dirDigest := digest.NewFromProtoUnvalidated(dirNode.Digest)
		dir, err := cas.GetDirectory(digest.NewFromProtoUnvalidated(dirNode.Digest))
		if err != nil {
			return nil, err
		}

		// Verify that the names of all directory entries do not contain path separators or duplicates.
		for _, subDir := range dir.Directories {
			// Prepend the parent directory's name so that we can insert the node with its full path into the tree.
			subDir.Name = filepath.Join(dirNode.Name, subDir.Name)
			dirQueue.PushBack(subDir)
		}

		// Add the directory to the tree.
		if _, didUpdate := treeBuilder.Insert([]byte(dirNode.Name), dirDigest); didUpdate {
			return nil, fmt.Errorf("duplicate directory name in tree %q", dirNode.Name)
		}
	}

	return treeBuilder.Commit(), nil
}
