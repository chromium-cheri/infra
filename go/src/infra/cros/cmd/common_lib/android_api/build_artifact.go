// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package androidapi

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"

	atp "go.chromium.org/infra/cros/cmd/common_lib/ants/androidbuildinternal/v3"
)

// BuildArtifactService handles API calls related to testResults.
type BuildArtifactsService interface {
	Get(buildId, target, attemptId, resourceId string) (*atp.BuildArtifactMetadata, error)
	Download(ctx context.Context, buildId, target, attemptId, resourceId string) ([]byte, error)
	DownloadPartial(ctx context.Context, buildId, target, attemptId, resourceId string, start, end int64) ([]byte, error)
}

// BuildArtifactsServiceImpl is the RPC implementation of TestArtifactsService.
type BuildArtifactsServiceImpl struct {
	client *atp.BuildartifactService
}

// Get fetches artifact metadata for the requested resource.
func (w *BuildArtifactsServiceImpl) Get(buildId, target, attemptId, resourceId string) (*atp.BuildArtifactMetadata, error) {
	if w.client == nil {
		return nil, errInit
	}

	call := w.client.Get(buildId, target, attemptId, resourceId)

	return call.Do()
}

// Download downloads the requested resource.
func (w *BuildArtifactsServiceImpl) Download(ctx context.Context, buildId, target, attemptId, resourceId string) ([]byte, error) {
	if w.client == nil {
		return nil, errInit
	}

	call := w.client.Get(buildId, target, attemptId, resourceId)
	return getDownloadContent(call, ctx)
}

// Download partial downloads just the requested range.
func (w *BuildArtifactsServiceImpl) DownloadPartial(ctx context.Context, buildId, target, attemptId, resourceId string, start, end int64) ([]byte, error) {
	if w.client == nil {
		return nil, errInit
	}

	call := w.client.Get(buildId, target, attemptId, resourceId)
	// Append range header to request.
	call.Header().Set("Range", fmt.Sprintf("bytes=%d-%d", start, end))
	return getDownloadContent(call, ctx)
}

// getDownloadContent downloads the content from a BuildartifactGetCall and returns the data.
func getDownloadContent(call *atp.BuildartifactGetCall, ctx context.Context) ([]byte, error) {
	resp, err := call.Download()
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Printf("Error closing response body: %v", err)
		}
	}()

	var bytesRead int64 = 0
	buf := make([]byte, resp.ContentLength)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		n, err := resp.Body.Read(buf[bytesRead:])
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, fmt.Errorf("failed to read bytes from request body")
		}
		bytesRead += int64(n)
	}
	if bytesRead != resp.ContentLength {
		return nil, fmt.Errorf("failed to read file, expected: %d bytes got: %d", len(buf), bytesRead)
	}
	return buf, nil
}

// RemoteFileReadAt implements io.ReadAt for a remote artifact.
// Wraps file access for zip reader so we don't have to download the entire artifact.
// Instead it will read the manifest/"central directory" at the end of the .zip
// file and then seek each file individually that we need to download.
type RemoteZipReader struct {
	buildId    string
	target     string
	attemptId  string
	resourceId string
	meta       *atp.BuildArtifactMetadata
	service    BuildArtifactsService
	bufStart   int64
	buf        []byte
	context    context.Context
}

// Size returns the size of the remote file.
func (r *RemoteZipReader) Size() int64 {
	return r.meta.Size
}

// NewRemoteZipReader creates a new reader for the specified file.
func NewRemoteZipReader(service BuildArtifactsService, buildId, target, attemptId, resourceId string) (*RemoteZipReader, error) {
	meta, err := service.Get(buildId, target, attemptId, resourceId)
	if err != nil {
		return nil, fmt.Errorf("failed to get artifact metadata: %v", err)
	}

	return &RemoteZipReader{
		buildId:    buildId,
		target:     target,
		attemptId:  attemptId,
		resourceId: resourceId,
		service:    service,
		meta:       meta,
	}, nil
}

// Check entries in a zip file without downloading.
func (r *RemoteZipReader) ListZipEntries(ctx context.Context) ([]string, error) {
	r.context = ctx
	zipReader, err := zip.NewReader(r, r.Size())
	if err != nil {
		return nil, fmt.Errorf("failed to create zip reader %v", err)
	}

	entries := make([]string, len(zipReader.File))
	for i, f := range zipReader.File {
		entries[i] = f.Name
	}
	return entries, nil
}

// DownloadZipArtifacts partial downloads the requested files from a zip file.
func (r *RemoteZipReader) DownloadArtifacts(ctx context.Context, directory string, artifacts []string) ([]string, error) {
	// Make child context so we can cancel other goroutines on error.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	r.context = ctx

	zipReader, err := zip.NewReader(r, r.Size())
	if err != nil {
		return nil, fmt.Errorf("failed to create zip reader %v", err)
	}

	seen := make(map[string]bool)
	for _, f := range artifacts {
		seen[f] = true
	}

	// Just read straight through files, files are in-order so it's pretty fast
	// to just use a large buffer and extract linearly than parallelizing as we'd
	// need to share the same buffer.
	files := []string{}
	for _, f := range zipReader.File {
		if !seen[f.Name] {
			continue
		}

		path := filepath.Join(directory, f.Name)
		if err := extractZipFile(f, path); err != nil {
			return nil, err
		}
		files = append(files, path)
	}
	return files, nil
}

func extractZipFile(f *zip.File, path string) error {
	if f.FileInfo().IsDir() {
		os.MkdirAll(path, os.ModePerm)
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), os.ModePerm); err != nil {
		return err
	}
	var err error
	var dstFile *os.File
	if dstFile, err = os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode()); err == nil {
		var fileInArchive io.ReadCloser
		if fileInArchive, err = f.Open(); err == nil {
			_, err = io.Copy(dstFile, fileInArchive)
			fileInArchive.Close()
		}
		dstFile.Close()
	}
	if err != nil {
		return err
	}
	return nil
}

// Read as many bytes as we can from the buffer.
func (r *RemoteZipReader) ReadFromBuffer(p []byte, start int64) int {
	if r.bufStart-start > math.MaxUint32 {
		panic("buffer too large")
	}

	offset := int(start - r.bufStart)
	size := len(p)
	for i := 0; i < size; i++ {
		p[i] = r.buf[offset+i]
	}
	return size
}

// ReadAt implements io.ReadAt.
func (r *RemoteZipReader) ReadAt(p []byte, off int64) (int, error) {
	const targetBufferSize int64 = 1 << 24

	end := off + int64(len(p)) - 1
	if end >= r.meta.Size {
		end = r.meta.Size - 1
	}

	if r.isInBuffer(off, end) {
		return r.ReadFromBuffer(p, off), nil
	}

	// Expand our window +/- targetBufferSize
	start := off
	if end-start < targetBufferSize {
		start = clamp64(0, r.Size()-1, start-targetBufferSize)
		end = clamp64(0, r.Size()-1, end+targetBufferSize)
	}

	data, err := r.service.DownloadPartial(r.context, r.buildId, r.target, r.attemptId, r.resourceId, start, end)
	if err != nil {
		return 0, err
	}

	r.buf = data
	r.bufStart = start
	return r.ReadFromBuffer(p, off), nil
}

// check if in [buffer start, buffer end]
func (r *RemoteZipReader) isInBuffer(off, end int64) bool {
	if off < r.bufStart {
		return false
	}

	// request treats ends as inclusive
	if r.bufStart+int64(len(r.buf)) <= end {
		return false
	}
	return true
}

func clamp64(min, max, val int64) int64 {
	if min > max {
		panic("min is greater than max..")
	}
	if val < min {
		val = min
	}
	if val > max {
		val = max
	}
	return val
}
