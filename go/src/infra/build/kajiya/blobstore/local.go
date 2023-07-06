// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package blobstore

import (
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/bazelbuild/remote-apis-sdks/go/pkg/digest"
)

type ContentAddressableStorage interface {
	// Stat returns os.FileInfo for the requested digest if it exists.
	Stat(d digest.Digest) (os.FileInfo, error)

	// Open returns an io.ReadCloser for the requested digest if it exists.
	Open(d digest.Digest, offset int64, limit int64) (io.ReadCloser, error)

	// Get reads a file for the given digest from disk and returns its contents.
	Get(d digest.Digest) ([]byte, error)

	// Put stores the given data in the CAS and returns its digest.
	Put(data []byte) (digest.Digest, error)

	// Adopt moves a file from the given path into the CAS.
	// The digest is assumed to have been validated by the caller.
	Adopt(d digest.Digest, path string) error

	// LinkTo creates a hard link to the given file in the CAS.
	// If the operating system supports cloning files via copy-on-write semantics,
	// the file is cloned instead of hard linked.
	LinkTo(fileDigest digest.Digest, path string) error
}

// localCAS is a simple ContentAddressableStorage implementation that stores files on the local disk.
type localCAS struct {
	dataDir string
}

// NewLocalCAS creates a new local CAS. The data directory is created if it does not exist.
func NewLocalCAS(dataDir string) (ContentAddressableStorage, error) {
	if dataDir == "" {
		return nil, fmt.Errorf("data directory must be specified")
	}

	if err := os.MkdirAll(dataDir, 0777); err != nil {
		return nil, err
	}

	// Ensure that we have the "empty blob" present in the CAS.
	// Clients will usually not upload it, but just assume that it's always available.
	// A faster way would be to special case the empty digest in the CAS implementation,
	// but this is simpler and more robust.
	f, err := os.Create(filepath.Join(dataDir, digest.Empty.Hash))
	if err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}

	return &localCAS{
		dataDir: dataDir,
	}, nil
}

// Stat returns os.FileInfo for the requested digest if it exists.
func (c *localCAS) Stat(d digest.Digest) (os.FileInfo, error) {
	p := filepath.Join(c.dataDir, d.Hash)

	fi, err := os.Lstat(p)
	if err != nil {
		return nil, err
	}

	if fi.Size() != d.Size {
		log.Printf("actual file size %d does not match requested size of digest %s", fi.Size(), d.String())
		return nil, fs.ErrNotExist
	}

	return fi, nil
}

// Open returns an io.ReadCloser for the requested digest if it exists.
// The returned ReadCloser is limited to the given offset and limit.
// The offset must be non-negative and no larger than the file size.
// A limit of 0 means no limit, and a limit that's larger than the file size is truncated to the file size.
func (c *localCAS) Open(d digest.Digest, offset int64, limit int64) (io.ReadCloser, error) {
	p := filepath.Join(c.dataDir, d.Hash)

	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}

	// Ensure that the file has the expected size.
	size, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		return nil, err
	}

	if size != d.Size {
		log.Printf("actual file size %d does not match requested size of digest %s", offset, d.String())
		return nil, fs.ErrNotExist
	}

	// Ensure that the offset is not negative and not larger than the file size.
	if offset < 0 || offset > size {
		return nil, fs.ErrInvalid
	}

	// Seek to the requested offset.
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return nil, err
	}

	// Cap the limit to the file size, taking the offset into account.
	if limit == 0 || limit > size-offset {
		limit = size - offset
	}

	return LimitReadCloser(f, limit), nil
}

// Get reads a file for the given digest from disk, validates it and returns its contents.
func (c *localCAS) Get(d digest.Digest) ([]byte, error) {
	// Just call Open and read the whole file.
	f, err := c.Open(d, 0, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close() // error is safe to ignore, because we're just reading
	return io.ReadAll(f)
}

// Put stores the given data in the CAS and returns its digest.
func (c *localCAS) Put(data []byte) (digest.Digest, error) {
	d := digest.NewFromBlob(data)
	p := filepath.Join(c.dataDir, d.Hash)

	// Check if the file already exists.
	// This is a fast path that avoids writing the file if it already exists.
	if _, err := os.Stat(p); err == nil {
		return d, nil
	}

	// Write the file to a temporary location and then rename it.
	// This ensures that we don't accidentally serve a partial file if the process is killed while writing.
	// It also ensures that we don't serve a file that's still being written.
	f, err := os.CreateTemp(c.dataDir, "tmp_")
	if err != nil {
		return d, err
	}
	if _, err := f.Write(data); err != nil {
		return d, err
	}
	if err := f.Close(); err != nil {
		return d, err
	}
	if err := os.Rename(f.Name(), p); err != nil {
		// This might happen on Windows if the file already exists and we can't replace it.
		// Because this is a CAS, we can assume that the file contains the same data that we wanted to write.
		// So we can ignore this error.
		if os.IsExist(err) {
			return d, nil
		}
		return d, err
	}

	return d, nil
}

// Adopt moves a file from the given path into the CAS.
func (c *localCAS) Adopt(d digest.Digest, path string) error {
	err := os.Rename(path, filepath.Join(c.dataDir, d.Hash))
	if err != nil {
		if os.IsExist(err) {
			// The file already exists, so we can ignore this error.
			// This might happen on Windows if the file already exists and we can't replace it.
			return nil
		}
		return err
	}
	return nil
}

// LinkTo creates a hard link to the given file in the CAS.
func (c *localCAS) LinkTo(fileDigest digest.Digest, path string) error {
	err := fastCopy(filepath.Join(c.dataDir, fileDigest.Hash), path)
	if err != nil {
		return err
	}

	return nil
}
