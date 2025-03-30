// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execution

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/bazelbuild/remote-apis-sdks/go/pkg/digest"
	repb "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
	errpb "google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/protobuf/proto"

	"go.chromium.org/infra/build/kajiya/blobstore"
)

// Sandbox manages the sandbox environment for an action.
type Sandbox struct {
	// The CAS to use.
	cas      *blobstore.ContentAddressableStorage
	treeRepo *TreeRepository

	// The action that this sandbox is for.
	action *KajiyaAction

	// The directory of the sandbox.
	sandboxDir string

	// Whether to use overlayfs for the sandbox.
	strategy        SandboxStrategy
	overlayLowerDir string
	overlayUpperDir string
	overlayWorkDir  string
	extraNsjailArgs []string
}

// Id returns a unique identifier for the mount point of a directory. This is used to construct
// mount paths in the overlay filesystem. We use the address of the directory as the identifier,
// because it's unique, cheap to compute, deterministic, and short enough to be used as a filename.
func mountId(dir *KajiyaDirectory) string {
	// Drop the "0x". It's cleaner.
	return fmt.Sprintf("%p", dir)[2:]
}

// Prepare creates the directories and files in the sandbox for the given DirectoryTrie.
func (sb *Sandbox) Prepare(ka *KajiyaAction) (err error) {
	sb.overlayLowerDir = filepath.Join(sb.sandboxDir, "lower")
	if err = os.MkdirAll(sb.overlayLowerDir, 0755); err != nil {
		return fmt.Errorf("failed to create overlay lower directory: %w", err)
	}

	if sb.strategy == OverlayFS || sb.strategy == NestedOverlayFS {
		sb.overlayUpperDir = filepath.Join(sb.sandboxDir, "upper")
		sb.overlayWorkDir = filepath.Join(sb.sandboxDir, "work")
		if err = os.MkdirAll(sb.overlayUpperDir, 0755); err != nil {
			return fmt.Errorf("failed to create overlay upper directory: %w", err)
		}
		if err = os.MkdirAll(sb.overlayWorkDir, 0755); err != nil {
			return fmt.Errorf("failed to create overlay work directory: %w", err)
		}
	}

	ka.inputTrie.Root().Walk(func(k []byte, dir *KajiyaDirectory) bool {
		// Create the directory in the sandbox.
		switch sb.strategy {
		case Files:
			dirPath := filepath.Join(sb.overlayLowerDir, string(k))
			if err = MaterializeDirectory(sb.cas, dirPath, dir, true); err != nil {
				return true
			}
		case OverlayFS:
			dirPath := filepath.Join(sb.overlayLowerDir, string(k))
			if err = MaterializeDirectory(sb.cas, dirPath, dir, false); err != nil {
				return true
			}
			dirPath = filepath.Join(sb.overlayUpperDir, string(k))
			if err = CreateOutputDirectories(dirPath, dir); err != nil {
				return true
			}
		case NestedOverlayFS:
			mntTarget := filepath.Join("/mnt", string(k))
			mntLowerDir := sb.treeRepo.GetPath(dir.Digest)
			mntUpperDir := filepath.Join(sb.overlayUpperDir, mountId(dir))
			mntWorkDir := filepath.Join(sb.overlayWorkDir, mountId(dir))
			if err = CreateOutputDirectories(mntUpperDir, dir); err != nil {
				return true
			}
			if err = os.MkdirAll(mntWorkDir, 0755); err != nil {
				return true
			}

			sb.extraNsjailArgs = append(
				sb.extraNsjailArgs,
				"--mount",
				fmt.Sprintf("overlay:%s:overlay:lowerdir=%s,upperdir=%s,workdir=%s,userxattr,index=off,xino=off,volatile",
					mntTarget,
					mntLowerDir,
					mntUpperDir,
					mntWorkDir,
				),
			)
		}

		return false
	})

	switch sb.strategy {
	case Files:
		sb.extraNsjailArgs = append(
			sb.extraNsjailArgs,
			"--bindmount",
			fmt.Sprintf("%s:%s", sb.overlayLowerDir, "/mnt"),
		)
	case OverlayFS:
		sb.extraNsjailArgs = append(
			sb.extraNsjailArgs,
			"--mount",
			fmt.Sprintf("overlay:/mnt:overlay:lowerdir=%s,upperdir=%s,workdir=%s,userxattr,index=off,xino=off,volatile",
				sb.overlayLowerDir,
				sb.overlayUpperDir,
				sb.overlayWorkDir,
			),
		)
	}

	return err
}

// buildMerkleTree recursively walks through the given directory and builds a
// merkle tree of the directory. The returned slice contains the root directory
// and all subdirectories.
func (sb *Sandbox) buildMerkleTree(path string) (dirs []*repb.Directory, err error) {
	dir := &repb.Directory{}

	dirEntries, err := os.ReadDir(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory: %w", err)
	}

	for _, dirEntry := range dirEntries {
		if dirEntry.IsDir() {
			subDirs, err := sb.buildMerkleTree(filepath.Join(path, dirEntry.Name()))
			if err != nil {
				return nil, fmt.Errorf("failed to build merkle tree: %w", err)
			}
			d, err := digest.NewFromMessage(subDirs[0])
			if err != nil {
				return nil, fmt.Errorf("failed to get digest: %w", err)
			}
			dir.Directories = append(dir.Directories, &repb.DirectoryNode{
				Name:   dirEntry.Name(),
				Digest: d.ToProto(),
			})
			dirs = append(dirs, subDirs...)
		} else {
			d, err := digest.NewFromFile(filepath.Join(path, dirEntry.Name()))
			if err != nil {
				return nil, fmt.Errorf("failed to get digest: %w", err)
			}
			fi, err := dirEntry.Info()
			if err != nil {
				return nil, fmt.Errorf("failed to get file info: %w", err)
			}
			fileNode := &repb.FileNode{
				Name:         dirEntry.Name(),
				Digest:       d.ToProto(),
				IsExecutable: fi.Mode()&0111 != 0,
			}
			err = sb.cas.Adopt(d, filepath.Join(path, dirEntry.Name()))
			if err != nil {
				return nil, fmt.Errorf("failed to move file into CAS: %w", err)
			}
			dir.Files = append(dir.Files, fileNode)
		}
	}

	dirBytes, err := proto.Marshal(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal directory: %w", err)
	}
	if _, err = sb.cas.Put(dirBytes); err != nil {
		return nil, err
	}

	return append([]*repb.Directory{dir}, dirs...), nil
}

func (sb *Sandbox) UploadOutputs(ka *KajiyaAction, actionResult *repb.ActionResult) (err error) {
	violations := make([]*errpb.PreconditionFailure_Violation, 0)
	ka.inputTrie.Root().Walk(func(k []byte, dir *KajiyaDirectory) bool {
		for _, outputPath := range dir.Outputs {
			var fullPath, pathFromWorkDir string
			switch sb.strategy {
			case Files:
				fullPath = filepath.Join(sb.overlayLowerDir, string(k), outputPath.Name)
			case OverlayFS:
				fullPath = filepath.Join(sb.overlayUpperDir, string(k), outputPath.Name)
			case NestedOverlayFS:
				fullPath = filepath.Join(sb.overlayUpperDir, mountId(dir), outputPath.Name)
			}
			pathFromWorkDir, err = filepath.Rel(sb.action.workingDir, filepath.Join(string(k), outputPath.Name))
			if err != nil {
				log.Printf("🚨 failed to get relative path: %v", err)
				return true
			}

			var lfi os.FileInfo
			lfi, err = os.Lstat(fullPath)
			if err != nil {
				if errors.Is(err, fs.ErrNotExist) {
					// Ignore non-existing output files.
					log.Printf("🚨 output file %q does not exist, ignoring", fullPath)
					continue
				}
				return true
			}

			if lfi.Mode()&os.ModeSymlink != 0 {
				var fi os.FileInfo
				fi, err = os.Stat(fullPath)
				if err != nil {
					// Ignore dangling symlinks.
					log.Printf("🚨 output file %q is a dangling symlink, ignoring", fullPath)
					continue
				}
				if fi.Mode().IsDir() {
					switch outputPath.Type {
					case file:
						violations = append(violations, &errpb.PreconditionFailure_Violation{
							Type:        "INVALID_ARGUMENT",
							Subject:     pathFromWorkDir,
							Description: fmt.Sprintf("output %q links to directory, but was expected to link to a file", pathFromWorkDir),
						})
						continue
					case directory:
						actionResult.OutputDirectorySymlinks = append(actionResult.OutputDirectorySymlinks, &repb.OutputSymlink{
							Path:   pathFromWorkDir,
							Target: fi.Name(),
						})
					case unknown:
						actionResult.OutputSymlinks = append(actionResult.OutputSymlinks, &repb.OutputSymlink{
							Path:   pathFromWorkDir,
							Target: fi.Name(),
						})
					}
				} else if fi.Mode().IsRegular() {
					switch outputPath.Type {
					case file:
						actionResult.OutputFileSymlinks = append(actionResult.OutputFileSymlinks, &repb.OutputSymlink{
							Path:   pathFromWorkDir,
							Target: fi.Name(),
						})
					case directory:
						violations = append(violations, &errpb.PreconditionFailure_Violation{
							Type:        "INVALID_ARGUMENT",
							Subject:     pathFromWorkDir,
							Description: fmt.Sprintf("output %q links to a file, but was expected to link to a directory", pathFromWorkDir),
						})
						continue
					case unknown:
						actionResult.OutputSymlinks = append(actionResult.OutputSymlinks, &repb.OutputSymlink{
							Path:   pathFromWorkDir,
							Target: fi.Name(),
						})
					}
				} else {
					violations = append(violations, &errpb.PreconditionFailure_Violation{
						Type:        "INVALID_ARGUMENT",
						Subject:     pathFromWorkDir,
						Description: fmt.Sprintf("output %q links to a special file (mode: %q), which is not supported", pathFromWorkDir, fi.Mode().String()),
					})
					continue
				}
			} else if lfi.IsDir() {
				if outputPath.Type == file {
					violations = append(violations, &errpb.PreconditionFailure_Violation{
						Type:        "INVALID_ARGUMENT",
						Subject:     pathFromWorkDir,
						Description: fmt.Sprintf("output %q is a directory, but was expected to be a file", pathFromWorkDir),
					})
					continue
				}

				// Upload the directory to the CAS.
				var dirs []*repb.Directory
				dirs, err = sb.buildMerkleTree(fullPath)
				if err != nil {
					return true
				}

				tree := repb.Tree{
					Root: dirs[0],
				}
				if len(dirs) > 1 {
					tree.Children = dirs[1:]
				}

				var treeBytes []byte
				treeBytes, err = proto.Marshal(&tree)
				if err != nil {
					return true
				}

				var d digest.Digest
				d, err = sb.cas.Put(treeBytes)
				if err != nil {
					return true
				}

				actionResult.OutputDirectories = append(actionResult.OutputDirectories, &repb.OutputDirectory{
					Path:                  pathFromWorkDir,
					TreeDigest:            d.ToProto(),
					IsTopologicallySorted: false,
				})
			} else if lfi.Mode().IsRegular() {
				if outputPath.Type == directory {
					violations = append(violations, &errpb.PreconditionFailure_Violation{
						Type:        "INVALID_ARGUMENT",
						Subject:     pathFromWorkDir,
						Description: fmt.Sprintf("output %q is a file, but was expected to be a directory", pathFromWorkDir),
					})
					continue
				}

				// Upload the file to the CAS.
				var d digest.Digest
				d, err = digest.NewFromFile(fullPath)
				if err != nil {
					return true
				}
				if err = sb.cas.Adopt(d, fullPath); err != nil {
					return true
				}

				actionResult.OutputFiles = append(actionResult.OutputFiles, &repb.OutputFile{
					Path:         pathFromWorkDir,
					Digest:       d.ToProto(),
					IsExecutable: lfi.Mode()&0111 != 0,
				})
			} else {
				violations = append(violations, &errpb.PreconditionFailure_Violation{
					Type:        "INVALID_ARGUMENT",
					Subject:     pathFromWorkDir,
					Description: fmt.Sprintf("output %q is a special file (mode: %q), which is not supported", pathFromWorkDir, lfi.Mode().String()),
				})
				continue
			}
		}
		return false
	})
	return err
}
