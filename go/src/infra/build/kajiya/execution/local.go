// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execution

import (
	"archive/tar"
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/bazelbuild/remote-apis-sdks/go/pkg/digest"
	remote "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"infra/build/kajiya/blobstore"
)

// TODO: Make this configurable via a flag.
const fastCopy = true

type Executor struct {
	cas                *blobstore.ContentAddressableStorage
	baseDir            string
	imagesDir          string
	sandboxesDir       string
	treesDir           string
	imageMutexes       sync.Map
	materializeMutexes sync.Map
}

func New(baseDir string, cas *blobstore.ContentAddressableStorage) (*Executor, error) {
	if baseDir == "" {
		return nil, fmt.Errorf("baseDir must be set")
	}

	if cas == nil {
		return nil, fmt.Errorf("cas must be set")
	}

	// Create the data directory if it doesn't exist.
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory %q: %v", baseDir, err)
	}

	imagesDir := filepath.Join(baseDir, "images")
	if err := os.MkdirAll(imagesDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory %q: %v", baseDir, err)
	}

	sandboxesDir := filepath.Join(baseDir, "tmp")
	if err := os.MkdirAll(sandboxesDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory %q: %v", baseDir, err)
	}

	treesDir := filepath.Join(baseDir, "trees")
	if err := os.MkdirAll(treesDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory %q: %v", baseDir, err)
	}

	return &Executor{
		cas:          cas,
		baseDir:      baseDir,
		imagesDir:    imagesDir,
		sandboxesDir: sandboxesDir,
		treesDir:     treesDir,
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

	// Prepare the container image for the action.
	containerImage := e.getContainerImage(action, cmd)
	if containerImage == "" {
		return nil, fmt.Errorf("container image must be set in platform properties")
	}
	imagePath, err := e.fetchImage(containerImage)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch container image: %v", err)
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
	sandboxDir, err := os.MkdirTemp(e.sandboxesDir, "*")
	if err != nil {
		return nil, fmt.Errorf("failed to create sandbox directory: %v", err)
	}
	defer e.deleteSandbox(sandboxDir)

	// Create the writable directory for the overlay filesystem.
	overlayUpperDir := filepath.Join(sandboxDir, "overlay-upper")
	if err := os.Mkdir(overlayUpperDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory %q: %v", overlayUpperDir, err)
	}
	overlayWorkDir := filepath.Join(sandboxDir, "overlay-work")
	if err := os.Mkdir(overlayWorkDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory %q: %v", overlayWorkDir, err)
	}

	// If a working directory was specified, ensure that it exists.
	workDir := filepath.Join(e.treesDir, action.InputRootDigest.Hash)

	if cmd.WorkingDirectory != "" {
		if !filepath.IsLocal(cmd.WorkingDirectory) {
			return nil, fmt.Errorf("working directory %q points outside of input root", cmd.WorkingDirectory)
		}
		workDir = filepath.Join(workDir, cmd.WorkingDirectory)

		resolvedWorkDir, err := evalSymlinks(workDir, e.treesDir)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve working directory: %v", err)
		}
		if err := os.MkdirAll(filepath.Join(overlayUpperDir, resolvedWorkDir), 0755); err != nil {
			return nil, fmt.Errorf("failed to create working directory %q: %v", workDirInOverlay, err)
		}
	}

	// Create the directories required by all output files and directories.
	outputPaths, err := e.collectOutputPaths(cmd)
	if err != nil {
		return nil, err
	}

	// Execute the command.
	actionResult, err := e.executeCommand(sandboxDir, action.InputRootDigest.Hash, imagePath, cmdStr)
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

// evalSymlinks returns the path after the evaluation of any symbolic links.
// If the path does not exist, it is resolved as far as possible.
// The returned path is relative to the `parent` directory.
// If the path would escape the `parent` directory, an error is returned.
func evalSymlinks(path string, parent string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("path %q must be absolute", path)
	}

	// The path might not exist, in which case we strip off the last component
	// repeatedly until we find a path that exists. The stripped off components
	// are added to the end of the path after the symlink resolution.
	var stripped []string
	for {
		if !strings.HasPrefix(path, parent) {
			return "", fmt.Errorf("path %q escapes parent %q", path, parent)
		}

		if _, err := os.Lstat(path); err == nil {
			// The path exists, so we can stop.
			break
		}

		if !os.IsNotExist(err) {
			return "", err
		}

		// The path does not exist, so we strip off the last component.
		var name string
		path, name = filepath.Split(path)
		stripped = append(stripped, name)
	}

	// Resolve any symlinks in the path.
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}

	// Add the stripped off components back to the path.
	for i := len(stripped) - 1; i >= 0; i-- {
		path = filepath.Join(path, stripped[i])
	}

	// Strip off the parent directory.
	if !strings.HasPrefix(path, parent) {
		return "", fmt.Errorf("path %q escapes parent %q", path, parent)
	}
	path = path[len(parent):]

	return path, nil
}

// getContainerImage returns the container image to use for the given action.
func (e *Executor) getContainerImage(action *remote.Action, cmd *remote.Command) string {
	// REAPI v2.2+ clients set the container image in the action itself.
	platform := action.Platform
	if platform == nil {
		// REAPI v2.1 and earlier clients set the container image in the command.
		platform = cmd.Platform
	}
	if platform != nil {
		for _, prop := range platform.Properties {
			if prop.Name == "container-image" {
				return prop.Value
			}
		}
	}
	return ""
}

// fetchImage fetches the container image for the given action and extracts it into the image directory.
// It returns the path to the extracted image.
func (e *Executor) fetchImage(containerImage string) (string, error) {
	// Verify that the image URL starts with "docker://" and strip it.
	if !strings.HasPrefix(containerImage, "docker://") {
		return "", fmt.Errorf("container image URL must start with docker://")
	}
	containerImage = containerImage[len("docker://"):]

	// Ensure that the image URL has a valid @sha256 suffix and extract it.
	if !strings.Contains(containerImage, "@sha256:") {
		return "", fmt.Errorf("container image URL must have a @sha256 suffix")
	}
	containerHash := containerImage[strings.LastIndex(containerImage, "@sha256:")+len("@sha256:"):]
	if h, err := hex.DecodeString(containerHash); err != nil || len(h) != 32 {
		return "", fmt.Errorf("container image hash must be a valid SHA256 hash")
	}

	// Check if we already have the image.
	imagePath := filepath.Join(e.imagesDir, containerHash)
	if _, err := os.Stat(imagePath); err == nil {
		return imagePath, nil
	}

	// If we don't have the image, lock the image hash and check again.
	imageMutex, _ := e.imageMutexes.LoadOrStore(containerHash, &sync.Mutex{})
	imageMutex.(*sync.Mutex).Lock()
	defer imageMutex.(*sync.Mutex).Unlock()
	if _, err := os.Stat(imagePath); err == nil {
		return imagePath, nil
	}

	// Create a container for the image required by the action.
	containerName := fmt.Sprintf("kajiya-%s", containerHash)
	c := exec.Command("docker", "create", "--name", containerName, containerImage)
	if outErr, err := c.CombinedOutput(); err != nil {
		if outErr != nil && len(outErr) > 0 {
			return "", fmt.Errorf("failed to create container: %v: %s", err, outErr)
		}
		return "", fmt.Errorf("failed to create container: %v", err)
	}

	// Delete the container when we're done.
	defer func() {
		c := exec.Command("docker", "rm", containerName)
		if outErr, err := c.CombinedOutput(); err != nil {
			if outErr != nil && len(outErr) > 0 {
				log.Printf("🚨 failed to remove container: %v: %s", err, outErr)
			} else {
				log.Printf("🚨 failed to remove container: %v", err)
			}
		}
	}()

	// Export the container and extracts the generated tar archive into to a subdirectory
	// of our image directory using Go's archive/tar package.
	tmpImagePath, err := os.MkdirTemp(e.imagesDir, containerHash+".tmp-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temporary image directory: %v", err)
	}
	defer os.RemoveAll(tmpImagePath)

	c = exec.Command("docker", "export", containerName)
	stdout, err := c.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("failed to get stdout pipe: %v", err)
	}
	if err := c.Start(); err != nil {
		return "", fmt.Errorf("failed to start command: %v", err)
	}
	if err := extractTar(stdout, tmpImagePath); err != nil {
		return "", fmt.Errorf("failed to extract tar archive: %v", err)
	}
	if err := c.Wait(); err != nil {
		return "", fmt.Errorf("failed to wait for command: %v", err)
	}

	// We need the directories /work and /trees to be present in the image directory.
	for _, dir := range []string{"work", "trees"} {
		p := filepath.Join(tmpImagePath, dir)
		if err := os.Mkdir(p, 0755); err != nil {
			return "", fmt.Errorf("failed to create directory %s: %v", p, err)
		}
	}

	// If we got here, we successfully extracted the image, so we can move it to its final location.
	if err := os.Rename(tmpImagePath, imagePath); err != nil {
		return "", fmt.Errorf("failed to rename image directory: %v", err)
	}

	return imagePath, nil
}

// extractTar extracts the given tar archive into the given directory.
func extractTar(archive io.ReadCloser, destDir string) error {
	defer archive.Close()

	// Create a new tar reader.
	tr := tar.NewReader(archive)

	// Extract each file in the archive.
	for {
		hdr, err := tr.Next()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return fmt.Errorf("failed to read tar header: %v", err)
		}

		// Ensure that the file is not outside the destination directory.
		if !filepath.IsLocal(hdr.Name) {
			return fmt.Errorf("tar file %q points outside of destination directory", hdr.Name)
		}

		// Create the right type of file.
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(filepath.Join(destDir, hdr.Name), 0755); err != nil {
				return fmt.Errorf("failed to create directory: %v", err)
			}
		case tar.TypeReg:
			f, err := os.Create(filepath.Join(destDir, hdr.Name))
			if err != nil {
				return fmt.Errorf("failed to create file: %v", err)
			}
			if _, err := io.Copy(f, tr); err != nil {
				return fmt.Errorf("failed to copy file contents: %v", err)
			}
			if err := f.Close(); err != nil {
				return fmt.Errorf("failed to close file: %v", err)
			}
		case tar.TypeSymlink:
			if err := os.Symlink(hdr.Linkname, filepath.Join(destDir, hdr.Name)); err != nil {
				return fmt.Errorf("failed to create symlink: %v", err)
			}
		default:
			return fmt.Errorf("unknown tar header type: %v", hdr.Typeflag)
		}

		// If the file has a mode, set it.
		if hdr.Mode != 0 {
			if err := os.Chmod(filepath.Join(destDir, hdr.Name), os.FileMode(hdr.Mode)); err != nil {
				return fmt.Errorf("failed to set mode: %v", err)
			}
		}

		// If the file has a mtime, set it.
		if !hdr.ModTime.IsZero() {
			if err := os.Chtimes(filepath.Join(destDir, hdr.Name), hdr.ModTime, hdr.ModTime); err != nil {
				return fmt.Errorf("failed to set mtime: %v", err)
			}
		}
	}

	return nil
}

// collectOutputPaths creates the directories required by all output files and directories.
// It transforms and returns the list of output paths so that they're relative to our current working directory.
func (e *Executor) collectOutputPaths(cmd *remote.Command) (outputPaths []string, err error) {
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
		// Ensure that the output path is not outside the working directory.
		if !filepath.IsLocal(outputPath) {
			return nil, fmt.Errorf("output path %q points outside of working directory", outputPath)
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
	path := filepath.Join(e.treesDir, dirDigest.Hash)
	if _, err := os.Stat(path); err == nil {
		return nil, nil
	}

	// If we're already materializing this directory, wait for the other goroutine to finish.
	materializeMutex, _ := e.materializeMutexes.LoadOrStore(dirDigest.Hash, &sync.Mutex{})
	materializeMutex.(*sync.Mutex).Lock()
	defer materializeMutex.(*sync.Mutex).Unlock()

	// Check again if the directory is already materialized, because another goroutine
	// may have already finished materializing it while we were waiting for the mutex.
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
	tmpPath, err := os.MkdirTemp(e.treesDir, "*")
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
		if err := e.materializeFile(filePath, fileNode); err != nil {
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

		if err := os.Symlink(filepath.Join("..", sdNode.Digest.Hash), filepath.Join(tmpPath, sdNode.Name)); err != nil {
			return nil, fmt.Errorf("failed to create symlink: %v", err)
		}
	}

	// Finally, set the directory properties. We have to do this after the files
	// have been materialized, because otherwise the mtime of the directory would
	// be updated to the current time.
	if d.NodeProperties != nil {
		if d.NodeProperties.Mtime != nil {
			time := d.NodeProperties.Mtime.AsTime()
			if err := os.Chtimes(tmpPath, time, time); err != nil {
				return nil, fmt.Errorf("failed to set mtime: %v", err)
			}
		}

		if d.NodeProperties.UnixMode != nil {
			if err := os.Chmod(tmpPath, os.FileMode(d.NodeProperties.UnixMode.Value)); err != nil {
				return nil, fmt.Errorf("failed to set mode: %v", err)
			}
		}
	}

	// If we got here, we successfully materialized the directory, so we can
	// move it to its final location.
	if len(missingBlobs) == 0 {
		if err := os.Rename(tmpPath, path); err != nil {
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

		err = os.Chmod(filePath, perm)
		if err != nil {
			return fmt.Errorf("failed to set mode: %v", err)
		}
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
		time := fileNode.NodeProperties.Mtime.AsTime()
		if err := os.Chtimes(filePath, time, time); err != nil {
			return fmt.Errorf("failed to set mtime: %v", err)
		}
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

// executeCommand runs cmd in the input root baseDir, which must already have been prepared by the caller.
// If we were able to execute the command, a valid ActionResult will be returned and error is nil.
// This includes the case where we ran the command, and it exited with an exit code != 0.
// However, if something went wrong during preparation or while spawning the process, an error is returned.
func (e *Executor) executeCommand(execDir string, inputRoot string, imageDir string, cmd *remote.Command) (*remote.ActionResult, error) {
	workDir := "/work"
	if cmd.WorkingDirectory != "" {
		workDir = filepath.Join(workDir, cmd.WorkingDirectory)
	}
	overlayUpperDir := filepath.Join(execDir, "overlay-upper")
	overlayWorkDir := filepath.Join(execDir, "overlay-work")
	args := []string{
		"--quiet",
		"--nice_level", "0",
		"--chroot", imageDir,
		"--cwd", workDir,
		"--bindmount_ro", fmt.Sprintf("%s:/trees", e.treesDir),
		"--mount", fmt.Sprintf("overlay:/work:overlay:lowerdir=%s,upperdir=%s,workdir=%s", inputRoot, overlayUpperDir, overlayWorkDir),
		"--env", "HOME=/work",
		"--env", "PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
	}
	for _, env := range cmd.EnvironmentVariables {
		args = append(args, "--env", fmt.Sprintf("%s=%s", env.Name, env.Value))
	}
	args = append(args, "--")
	args = append(args, cmd.Arguments...)

	c := exec.Command("/home/philwo/bin/nsjail", args...)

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

func (e *Executor) deleteSandbox(dir string) {
	if err := os.RemoveAll(dir); err != nil {
		log.Printf("🚨 failed to remove sandbox: %v", err)
	}
}
