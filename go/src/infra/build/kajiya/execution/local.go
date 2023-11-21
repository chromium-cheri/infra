// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execution

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"

	"github.com/bazelbuild/remote-apis-sdks/go/pkg/digest"
	remote "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
	"github.com/pkg/xattr"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"infra/build/kajiya/blobstore"
)

// TODO: Make this configurable via a flag.
const fastCopy = true

type Executor struct {
	cas     *blobstore.ContentAddressableStorage
	execDir string
	tmpDir  string
	treeDir string
}

type Sandbox struct {
	dir string
}

func New(execDir string, cas *blobstore.ContentAddressableStorage) (*Executor, error) {
	if execDir == "" {
		return nil, fmt.Errorf("execDir must be set")
	}

	if cas == nil {
		return nil, fmt.Errorf("cas must be set")
	}

	// Create the data directory if it doesn't exist.
	if err := os.MkdirAll(execDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory %q: %v", execDir, err)
	}

	tmpDir := filepath.Join(execDir, "tmp")
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory %q: %v", execDir, err)
	}

	treeDir := filepath.Join(execDir, "trees")
	if err := os.MkdirAll(treeDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory %q: %v", execDir, err)
	}

	return &Executor{
		cas:     cas,
		execDir: execDir,
		tmpDir:  tmpDir,
		treeDir: treeDir,
		sandboxPool: sync.Pool{
			New: func() interface{} {
				log.Printf("📦 creating new sandbox")
				dir, err := os.MkdirTemp(tmpDir, "*")
				if err != nil {
					panic(fmt.Errorf("failed to create temporary directory: %v", err))
				}
				return &Sandbox{
					dir: dir,
				}
			},
		},
	}, nil
}

// Execute executes the given action and returns the result.
func (e *Executor) Execute(action *remote.Action) (*remote.ActionResult, error) {
	var missingBlobs []digest.Digest

	// Get the command from the CAS.
	cmd, err := e.getCommand(action.CommandDigest)
	if err != nil {
		if os.IsNotExist(err) {
			missingBlobs = append(missingBlobs, digest.NewFromProtoUnvalidated(action.CommandDigest))
		} else {
			return nil, err
		}
	}

	// Materialize the input root and all of its subdirectories.
	mb, err := e.materializeTree(action.InputRootDigest)
	if err != nil {
		return nil, fmt.Errorf("failed to materialize input root: %v", err)
	}
	missingBlobs = append(missingBlobs, mb...)

	// If there were any missing blobs, we fail early and return the list to the client.
	if len(missingBlobs) > 0 {
		return nil, e.formatMissingBlobsError(missingBlobs)
	}

	// Build a temporary execution directory for the action.
	sandbox := e.sandboxPool.Get().(*Sandbox)
	defer e.sandboxPool.Put(sandbox)
	execDir := sandbox.dir
	// TODO: use overlayfs on Linux to make this faster.
	if err = syncDirectory(filepath.Join(e.treeDir, action.InputRootDigest.Hash), execDir); err != nil {
		return nil, fmt.Errorf("failed to sync input root to exec root: %v", err)
	}

	// If a working directory was specified, verify that it exists.
	workDir := execDir
	if cmd.WorkingDirectory != "" {
		if !filepath.IsLocal(cmd.WorkingDirectory) {
			return nil, fmt.Errorf("working directory %q points outside of input root", cmd.WorkingDirectory)
		}
		workDir = filepath.Join(execDir, cmd.WorkingDirectory)
		if err = os.MkdirAll(workDir, 0755); err != nil {
			return nil, fmt.Errorf("could not create working directory: %v", err)
		}
	}

	// Create the directories required by all output files and directories.
	outputPaths, err := e.createOutputPaths(cmd, workDir)
	if err != nil {
		return nil, err
	}

	// Execute the command.
	actionResult, err := e.executeCommand(execDir, cmd)
	if err != nil {
		return nil, fmt.Errorf("failed to execute command: %v", err)
	}

	// Save stdout and stderr to the CAS and update their digests in the action result.
	if err := e.saveStdOutErr(actionResult); err != nil {
		return nil, err
	}

	// Go through all output files and directories and upload them to the CAS.
	for _, outputPath := range outputPaths {
		joinedPath := filepath.Join(workDir, outputPath)
		fi, err := os.Stat(joinedPath)
		if err != nil {
			if os.IsNotExist(err) {
				// Ignore non-existing output files.
				continue
			}
			return nil, fmt.Errorf("failed to stat output path %q: %v", outputPath, err)
		}
		if fi.IsDir() {
			// Upload the directory to the CAS.
			dirs, err := e.buildMerkleTree(joinedPath)
			if err != nil {
				return nil, fmt.Errorf("failed to build merkle tree for %q: %v", outputPath, err)
			}

			tree := remote.Tree{
				Root: dirs[0],
			}
			if len(dirs) > 1 {
				tree.Children = dirs[1:]
			}
			treeBytes, err := proto.Marshal(&tree)
			if err != nil {
				return nil, fmt.Errorf("failed to marshal tree: %v", err)
			}
			d, err := e.cas.Put(treeBytes)
			if err != nil {
				return nil, fmt.Errorf("failed to upload tree to CAS: %v", err)
			}

			actionResult.OutputDirectories = append(actionResult.OutputDirectories, &remote.OutputDirectory{
				Path:                  outputPath,
				TreeDigest:            d.ToProto(),
				IsTopologicallySorted: false,
			})
		} else {
			// Upload the file to the CAS.
			d, err := digest.NewFromFile(joinedPath)
			if err != nil {
				return nil, fmt.Errorf("failed to compute digest of file %q: %v", outputPath, err)
			}
			if err := e.cas.Adopt(d, joinedPath); err != nil {
				return nil, fmt.Errorf("failed to upload file %q to CAS: %v", outputPath, err)
			}

			actionResult.OutputFiles = append(actionResult.OutputFiles, &remote.OutputFile{
				Path:         outputPath,
				Digest:       d.ToProto(),
				IsExecutable: fi.Mode()&0111 != 0,
			})
		}
	}

	return actionResult, nil
}

// Copies the contents of src to dir recursively.
// Deletes any files in dir that are not present in src.
func syncDirectory(src string, dst string) error {
	// Get sorted lists of all files in the source and the destination directory.
	srcEntries, err := os.ReadDir(src)
	if err != nil {
		return fmt.Errorf("failed to read directory %q: %v", src, err)
	}
	dstEntries, err := os.ReadDir(dst)
	if err != nil {
		return fmt.Errorf("failed to read directory %q: %v", dst, err)
	}

	// Iterate over both lists in parallel.
	srcIndex := 0
	dstIndex := 0
	for srcIndex < len(srcEntries) && dstIndex < len(dstEntries) {
		srcEntry := srcEntries[srcIndex]
		dstEntry := dstEntries[dstIndex]
		if srcEntry.Name() < dstEntry.Name() {
			// The source entry does not exist in the destination directory. Copy it over.
			fileName := srcEntry.Name()
			srcPath := filepath.Join(src, fileName)
			dstPath := filepath.Join(dst, fileName)
			srcIsDir := srcEntry.IsDir()
			if srcEntry.Type()&fs.ModeSymlink != 0 {
				si, err := os.Stat(srcPath)
				if err != nil {
					return fmt.Errorf("failed to stat %q: %v", srcPath, err)
				}
				srcIsDir = si.IsDir()
			}
			if err = copySourceToDest(srcPath, dstPath, srcIsDir); err != nil {
				return fmt.Errorf("failed to copy %q -> %q: %v", srcPath, dstPath, err)
			}
			srcIndex++
		} else if srcEntry.Name() > dstEntry.Name() {
			// The destination entry does not exist in the source directory. Delete it.
			fileName := dstEntry.Name()
			dstPath := filepath.Join(dst, fileName)
			if err = os.RemoveAll(dstPath); err != nil {
				return fmt.Errorf("failed to delete %q: %v", dstPath, err)
			}
			dstIndex++
		} else {
			// The entry exists in both directories. If it's a directory, sync it recursively.
			// Otherwise, keep or replace it depending on whether its mtime changed.
			fileName := srcEntry.Name()
			srcPath := filepath.Join(src, fileName)
			dstPath := filepath.Join(dst, fileName)

			srcIsDir := srcEntry.IsDir()
			if srcEntry.Type()&fs.ModeSymlink != 0 {
				si, err := os.Stat(srcPath)
				if err != nil {
					return fmt.Errorf("failed to stat %q: %v", srcPath, err)
				}
				srcIsDir = si.IsDir()
			}

			if srcIsDir {
				if !dstEntry.IsDir() {
					log.Printf("🚨 type of entry %q changed from %v to directory", dstPath, dstEntry.Type())
					if err = os.RemoveAll(dstPath); err != nil {
						return fmt.Errorf("failed to delete %q: %v", dstPath, err)
					}
					if err = os.Mkdir(dstPath, 0755); err != nil {
						return fmt.Errorf("failed to create directory %q: %v", dstPath, err)
					}
				}
				if err = syncDirectory(srcPath, dstPath); err != nil {
					return fmt.Errorf("failed to sync directory %q -> %q: %v", srcPath, dstPath, err)
				}
			} else {
				srcInfo, err := srcEntry.Info()
				if err != nil {
					return fmt.Errorf("failed to stat %q: %v", srcPath, err)
				}
				dstInfo, err := dstEntry.Info()
				if err != nil {
					return fmt.Errorf("failed to stat %q: %v", dstPath, err)
				}

				fileIsSame := true
				if srcEntry.Type() != dstEntry.Type() {
					log.Printf("🚨 type of entry %q changed from %v to %v", dstPath, dstEntry.Type(), srcEntry.Type())
					fileIsSame = false
				}
				if srcInfo.Mode() != dstInfo.Mode() {
					log.Printf("🚨 mode of entry %q changed from %o to %o", dstPath, dstInfo.Mode(), srcInfo.Mode())
					//if err = os.Chmod(dstPath, srcInfo.Mode()); err != nil {
					//	return fmt.Errorf("failed to chmod %q to %o: %v", dstPath, srcInfo.Mode(), err)
					//}
					fileIsSame = false
				}
				if srcInfo.ModTime() != dstInfo.ModTime() {
					log.Printf("🚨 mtime of entry %q changed from %v to %v", dstPath, dstInfo.ModTime(), srcInfo.ModTime())
					fileIsSame = false
				}
				if srcInfo.Size() != dstInfo.Size() {
					log.Printf("🚨 size of entry %q changed from %d to %d", dstPath, dstInfo.Size(), srcInfo.Size())
					fileIsSame = false
				}
				srcDigest, err := xattr.Get(srcPath, "user.kajiya.digest")
				if err != nil {
					return fmt.Errorf("failed to get digest from xattr for %q: %v", srcPath, err)
				}
				dstDigest, _ := xattr.Get(dstPath, "user.kajiya.digest")
				if !bytes.Equal(srcDigest, dstDigest) {
					log.Printf("🚨 digest of entry %q changed from %q to %q", dstPath, string(srcDigest), string(dstDigest))
					fileIsSame = false
				}

				if !fileIsSame {
					if err = os.RemoveAll(dstPath); err != nil {
						return fmt.Errorf("failed to delete %q: %v", dstPath, err)
					}
					if err = blobstore.FastCopy(srcPath, dstPath); err != nil {
						return fmt.Errorf("failed to copy %q -> %q: %v", srcPath, dstPath, err)
					}
				}
			}

			srcIndex++
			dstIndex++
		}
	}

	// If there are any remaining entries in the source directory, copy them over.
	for srcIndex < len(srcEntries) {
		srcEntry := srcEntries[srcIndex]
		srcPath := filepath.Join(src, srcEntry.Name())
		dstPath := filepath.Join(dst, srcEntry.Name())
		srcIsDir := srcEntry.IsDir()
		if srcEntry.Type()&fs.ModeSymlink != 0 {
			si, err := os.Stat(srcPath)
			if err != nil {
				return fmt.Errorf("failed to stat %q: %v", srcPath, err)
			}
			srcIsDir = si.IsDir()
		}
		if err = copySourceToDest(srcPath, dstPath, srcIsDir); err != nil {
			return fmt.Errorf("failed to copy %q -> %q: %v", srcPath, dstPath, err)
		}
		srcIndex++
	}

	// If there are any remaining entries in the destination directory, delete them.
	for dstIndex < len(dstEntries) {
		dstEntry := dstEntries[dstIndex]
		dstPath := filepath.Join(dst, dstEntry.Name())
		if err = os.RemoveAll(dstPath); err != nil {
			return fmt.Errorf("failed to delete %q: %v", dstPath, err)
		}
		dstIndex++
	}

	return nil
}

func copySourceToDest(srcPath string, dstPath string, isDir bool) error {
	if isDir {
		if err := os.Mkdir(dstPath, 0755); err != nil {
			return fmt.Errorf("failed to create directory %q: %v", dstPath, err)
		}
		if err := syncDirectory(srcPath, dstPath); err != nil {
			return fmt.Errorf("failed to sync directory %q -> %q: %v", srcPath, dstPath, err)
		}
	} else {
		if err := blobstore.FastCopy(srcPath, dstPath); err != nil {
			return fmt.Errorf("failed to copy %q -> %q: %v", srcPath, dstPath, err)
		}
	}
	return nil
}

// createOutputPaths creates the directories required by all output files and directories.
// It transforms and returns the list of output paths so that they're relative to our current working directory.
func (e *Executor) createOutputPaths(cmd *remote.Command, workDir string) (outputPaths []string, err error) {
	if cmd.OutputPaths != nil {
		// REAPI v2.1+
		outputPaths = cmd.OutputPaths
	} else {
		// REAPI v2.0
		outputPaths = make([]string, 0, len(cmd.OutputFiles)+len(cmd.OutputDirectories))
		outputPaths = append(outputPaths, cmd.OutputFiles...)
		outputPaths = append(outputPaths, cmd.OutputDirectories...)
	}
	for _, outputPath := range outputPaths {
		// We need to create the parent directories of the output path, because the command
		// may not create them itself.
		if err := os.MkdirAll(filepath.Join(workDir, filepath.Dir(outputPath)), 0755); err != nil {
			return nil, fmt.Errorf("failed to create parent directories for %q: %v", outputPath, err)
		}
	}
	return outputPaths, nil
}

// saveStdOutErr saves stdout and stderr to the CAS and returns the updated action result.
func (e *Executor) saveStdOutErr(actionResult *remote.ActionResult) error {
	d, err := e.cas.Put(actionResult.StdoutRaw)
	if err != nil {
		return status.Errorf(codes.Internal, "failed to put stdout into CAS: %v", err)
	}
	actionResult.StdoutDigest = d.ToProto()

	d, err = e.cas.Put(actionResult.StderrRaw)
	if err != nil {
		return status.Errorf(codes.Internal, "failed to put stderr into CAS: %v", err)
	}
	actionResult.StderrDigest = d.ToProto()

	// Servers are not required to inline stdout and stderr, so we just set them to nil.
	// The client can just fetch them from the CAS if it needs them.
	actionResult.StdoutRaw = nil
	actionResult.StderrRaw = nil

	return nil
}

func (e *Executor) getDirectory(d *remote.Digest) (*remote.Directory, error) {
	dirDigest, err := digest.NewFromProto(d)
	if err != nil {
		return nil, fmt.Errorf("failed to parse directory digest: %v", err)
	}
	dirBytes, err := e.cas.Get(dirDigest)
	if err != nil {
		return nil, fmt.Errorf("failed to get directory from CAS: %v", err)
	}
	dir := &remote.Directory{}
	if err := proto.Unmarshal(dirBytes, dir); err != nil {
		return nil, fmt.Errorf("failed to unmarshal directory: %v", err)
	}
	return dir, nil
}

func (e *Executor) getCommand(d *remote.Digest) (*remote.Command, error) {
	cmdDigest, err := digest.NewFromProto(d)
	if err != nil {
		return nil, fmt.Errorf("failed to parse command digest: %v", err)
	}
	cmdBytes, err := e.cas.Get(cmdDigest)
	if err != nil {
		return nil, fmt.Errorf("failed to get command from CAS: %v", err)
	}
	cmd := &remote.Command{}
	if err := proto.Unmarshal(cmdBytes, cmd); err != nil {
		return nil, fmt.Errorf("failed to unmarshal command: %v", err)
	}
	return cmd, nil
}

// materializeTree recursively materializes the given directory in the
// local filesystem. The directory itself is created at the given path, and
// all files and subdirectories are created under that path.
func (e *Executor) materializeTree(dirDigest *remote.Digest) (missingBlobs []digest.Digest, err error) {
	// Return early, if the directory is already materialized.
	path := filepath.Join(e.treeDir, dirDigest.Hash)
	if _, err := os.Stat(path); err == nil {
		return nil, nil
	}

	// Get the directory message from the CAS.
	d, err := e.getDirectory(dirDigest)
	if err != nil {
		if os.IsNotExist(err) {
			missingBlobs = append(missingBlobs, digest.NewFromProtoUnvalidated(dirDigest))
			return missingBlobs, nil
		}
		return nil, fmt.Errorf("failed to get subdirectory: %v", err)
	}

	// Create a temporary directory in which we'll materialize the files.
	tmpPath, err := os.MkdirTemp(e.treeDir, "*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temporary directory: %v", err)
	}
	defer func() {
		if tmpPath != "" {
			if err := os.RemoveAll(tmpPath); err != nil {
				log.Printf("🚨 failed to remove temporary directory: %v", err)
			}
		}
	}()

	// First, materialize all the input files in the directory.
	for _, fileNode := range d.Files {
		filePath := filepath.Join(tmpPath, fileNode.Name)
		if err = e.materializeFile(filePath, fileNode); err != nil {
			if os.IsNotExist(err) {
				missingBlobs = append(missingBlobs, digest.NewFromProtoUnvalidated(fileNode.Digest))
				continue
			}
			return nil, fmt.Errorf("failed to materialize file: %v", err)
		}
	}

	// Next, materialize all the subdirectories.
	for _, sdNode := range d.Directories {
		sdMissingBlobs, err := e.materializeTree(sdNode.Digest)
		missingBlobs = append(missingBlobs, sdMissingBlobs...)
		if err != nil {
			return nil, fmt.Errorf("failed to materialize subdirectory: %v", err)
		}

		if err = os.Symlink(filepath.Join(e.treeDir, sdNode.Digest.Hash), filepath.Join(tmpPath, sdNode.Name)); err != nil {
			return nil, fmt.Errorf("failed to create symlink: %v", err)
		}
	}

	// Finally, set the directory properties. We have to do this after the files
	// have been materialized, because otherwise the mtime of the directory would
	// be updated to the current time.
	if d.NodeProperties != nil {
		if d.NodeProperties.Mtime != nil {
			log.Printf("🚨 directory %q had mtime %v, ignored", dirDigest.Hash, d.NodeProperties.Mtime)
			//time := d.NodeProperties.Mtime.AsTime()
			//if err = os.Chtimes(tmpPath, time, time); err != nil {
			//	return nil, fmt.Errorf("failed to set mtime: %v", err)
			//}
		}

		if d.NodeProperties.UnixMode != nil {
			log.Printf("🚨 directory %q had unixmode %o, ignored", dirDigest.Hash, d.NodeProperties.UnixMode.Value)
			//if err = os.Chmod(tmpPath, os.FileMode(d.NodeProperties.UnixMode.Value)); err != nil {
			//	return nil, fmt.Errorf("failed to set mode: %v", err)
			//}
		}
	}

	// If we got here, we successfully materialized the directory, so we can
	// move it to its final location.
	if len(missingBlobs) == 0 {
		if err = os.Rename(tmpPath, path); err != nil {
			// It's fine if the directory already exists, because it means that
			// another request already materialized it.
			if !os.IsExist(err) {
				return nil, fmt.Errorf("failed to rename directory: %v", err)
			}
		} else {
			// If we moved the directory successfully, we don't need to delete it anymore.
			tmpPath = ""
		}
	}

	return missingBlobs, nil
}

// materializeFile downloads the given file from the CAS and writes it to the given path.
func (e *Executor) materializeFile(filePath string, fileNode *remote.FileNode) error {
	fileDigest, err := digest.NewFromProto(fileNode.Digest)
	if err != nil {
		return fmt.Errorf("failed to parse file digest: %v", err)
	}

	// Calculate the file permissions from all relevant fields.
	perm := os.FileMode(0644)
	if fileNode.NodeProperties != nil && fileNode.NodeProperties.UnixMode != nil {
		perm = os.FileMode(fileNode.NodeProperties.UnixMode.Value)
	}
	if fileNode.IsExecutable {
		perm |= 0111
	}

	if fastCopy {
		// Fast copy is enabled, so we just create a hard link to the file in the CAS.
		err = e.cas.LinkTo(fileDigest, filePath)
		if err != nil {
			return fmt.Errorf("failed to link to file in CAS: %v", err)
		}

		//err = os.Chmod(filePath, perm)
		//if err != nil {
		//	return fmt.Errorf("failed to set mode: %v", err)
		//}
	} else {
		fileBytes, err := e.cas.Get(fileDigest)
		if err != nil {
			return fmt.Errorf("failed to get file from CAS: %v", err)
		}

		err = os.WriteFile(filePath, fileBytes, perm)
		if err != nil {
			return fmt.Errorf("failed to write file: %v", err)
		}
	}

	if fileNode.NodeProperties != nil && fileNode.NodeProperties.Mtime != nil {
		log.Printf("🚨 file %q had mtime %v, ignored", fileDigest.Hash, fileNode.NodeProperties.Mtime)
		//time := fileNode.NodeProperties.Mtime.AsTime()
		//if err := os.Chtimes(filePath, time, time); err != nil {
		//	return fmt.Errorf("failed to set mtime: %v", err)
		//}
	}

	return nil
}

// formatMissingBlobsError formats a list of missing blobs as a gRPC "FailedPrecondition" error
// as described in the Remote Execution API.
func (e *Executor) formatMissingBlobsError(blobs []digest.Digest) error {
	violations := make([]*errdetails.PreconditionFailure_Violation, 0, len(blobs))
	for _, b := range blobs {
		violations = append(violations, &errdetails.PreconditionFailure_Violation{
			Type:    "MISSING",
			Subject: fmt.Sprintf("blobs/%s/%d", b.Hash, b.Size),
		})
	}

	s, err := status.New(codes.FailedPrecondition, "missing blobs").WithDetails(&errdetails.PreconditionFailure{
		Violations: violations,
	})
	if err != nil {
		return fmt.Errorf("failed to create status: %v", err)
	}

	return s.Err()
}

// executeCommand runs cmd in the input root execDir, which must already have been prepared by the caller.
// If we were able to execute the command, a valid ActionResult will be returned and error is nil.
// This includes the case where we ran the command, and it exited with an exit code != 0.
// However, if something went wrong during preparation or while spawning the process, an error is returned.
func (e *Executor) executeCommand(execDir string, cmd *remote.Command) (*remote.ActionResult, error) {
	if cmd.Platform != nil {
		for _, prop := range cmd.Platform.Properties {
			if prop.Name == "container-image" {
				// TODO: Implement containerized execution for actions that ask to run inside a given container image.
			}
		}
	}

	c := exec.Command(cmd.Arguments[0], cmd.Arguments[1:]...)
	c.Dir = filepath.Join(execDir, cmd.WorkingDirectory)

	for _, env := range cmd.EnvironmentVariables {
		c.Env = append(c.Env, fmt.Sprintf("%s=%s", env.Name, env.Value))
	}

	var stdout, stderr bytes.Buffer
	c.Stdout = &stdout
	c.Stderr = &stderr

	if err := c.Run(); err != nil {
		// ExitError just means that the command returned a non-zero exit code.
		// In that case we just set the ExitCode in the ActionResult to it.
		// However, other errors mean that something went wrong, and we need to
		// return them to the caller.
		if exitErr := (&exec.ExitError{}); !errors.As(err, &exitErr) {
			return nil, err
		}
	}

	return &remote.ActionResult{
		ExitCode:  int32(c.ProcessState.ExitCode()),
		StdoutRaw: stdout.Bytes(),
		StderrRaw: stderr.Bytes(),
	}, nil
}

// addDirectoryToTree recursively walks through the given directory and adds itself, all files and
// subdirectories to the given Tree.
func (e *Executor) buildMerkleTree(path string) (dirs []*remote.Directory, err error) {
	dir := &remote.Directory{}

	dirEntries, err := os.ReadDir(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory: %v", err)
	}

	for _, dirEntry := range dirEntries {
		if dirEntry.IsDir() {
			subDirs, err := e.buildMerkleTree(filepath.Join(path, dirEntry.Name()))
			if err != nil {
				return nil, fmt.Errorf("failed to build merkle tree: %v", err)
			}
			d, err := digest.NewFromMessage(subDirs[0])
			if err != nil {
				return nil, fmt.Errorf("failed to get digest: %v", err)
			}
			dir.Directories = append(dir.Directories, &remote.DirectoryNode{
				Name:   dirEntry.Name(),
				Digest: d.ToProto(),
			})
			dirs = append(dirs, subDirs...)
		} else {
			d, err := digest.NewFromFile(filepath.Join(path, dirEntry.Name()))
			if err != nil {
				return nil, fmt.Errorf("failed to get digest: %v", err)
			}
			fi, err := dirEntry.Info()
			if err != nil {
				return nil, fmt.Errorf("failed to get file info: %v", err)
			}
			fileNode := &remote.FileNode{
				Name:         dirEntry.Name(),
				Digest:       d.ToProto(),
				IsExecutable: fi.Mode()&0111 != 0,
			}
			err = e.cas.Adopt(d, filepath.Join(path, dirEntry.Name()))
			if err != nil {
				return nil, fmt.Errorf("failed to move file into CAS: %v", err)
			}
			dir.Files = append(dir.Files, fileNode)
		}
	}

	dirBytes, err := proto.Marshal(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal directory: %v", err)
	}
	if _, err = e.cas.Put(dirBytes); err != nil {
		return nil, err
	}

	return append([]*remote.Directory{dir}, dirs...), nil
}

func (e *Executor) deleteExecutionDirectory(dir string) {
	if err := os.RemoveAll(dir); err != nil {
		log.Printf("🚨 failed to remove execution directory: %v", err)
	}
}
