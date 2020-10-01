// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package gs exports helpers to upload log data to Google Storage.
package gs

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/dustin/go-humanize"
	"go.chromium.org/luci/common/sync/parallel"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/gcloud/gs"
	gcgs "go.chromium.org/luci/common/gcloud/gs"
	"go.chromium.org/luci/common/logging"
)

// DirWriter exposes methods to write a local directory to Google Storage.
type DirWriter struct {
	client               gsClient
	maxConcurrentUploads int
}

// gsClient is a Google Storage client.
//
// This interface is a subset of the gcgs.Client interface.
type gsClient interface {
	NewWriter(p gcgs.Path) (gs.Writer, error)
}

// NewDirWriter creates an object which can write a directory and its subdirectories to the given Google Storage path
func NewDirWriter(client gsClient) *DirWriter {
	return &DirWriter{
		client:               client,
		maxConcurrentUploads: maxConcurrentUploads,
	}
}

func verifyPaths(localPath string, gsPath string) error {
	problems := []string{}
	if _, err := os.Stat(localPath); err != nil {
		problems = append(problems, fmt.Sprintf("invalid local path (%s)", localPath))
	}
	if _, err := url.Parse(gsPath); err != nil {
		problems = append(problems, fmt.Sprintf("invalid GS path (%s)", gsPath))
	}
	if len(problems) > 0 {
		return errors.Reason("path errors: %s", strings.Join(problems, ", ")).Err()
	}
	return nil
}

const maxConcurrentUploads = 10

// WriteDir writes a local directory to Google Storage.
//
// If ctx is canceled, WriteDir() returns after completing in-flight uploads,
// skipping remaining contents of the directory and returns ctx.Err().
func (w *DirWriter) WriteDir(ctx context.Context, srcDir string, dstDir gcgs.Path) error {
	if err := verifyPaths(srcDir, string(dstDir)); err != nil {
		return err
	}

	sa := newStatsAccumulator()
	defer sa.Summarize(ctx)

	bctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		for {
			select {
			case <-bctx.Done():
				return
			case <-time.After(10 * time.Second):
				sa.Summarize(bctx)
			}
		}
	}()

	logging.Debugf(ctx, "Writing %s and subtree to %s.", srcDir, dstDir)
	var genErr error
	err := parallel.WorkPool(w.maxConcurrentUploads, func(items chan<- func() error) {
		// genErr is captured.
		genErr = filepath.Walk(srcDir, func(src string, info os.FileInfo, err error) error {
			var item func() error

			if err == nil {
				item = func() error {
					return w.writeOne(ctx, sa, srcDir, dstDir, src, info)
				}
			} else {
				// Continue walking the directory tree on errors so that we upload as
				// many files as possible.
				item = func() error {
					return err
				}
			}
			select {
			case items <- item:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	})

	var merr errors.MultiError
	if err != nil {
		merr = append(merr, err)
	}
	if genErr != nil {
		merr = append(merr, genErr)
	}
	if len(merr) > 0 {
		return errors.Annotate(merr, "writing dir %s to %s", srcDir, dstDir).Err()
	}
	return nil
}

func (w *DirWriter) writeOne(ctx context.Context, sa *statsAccumulator, srcDir string, dstDir gcgs.Path, src string, info os.FileInfo) error {
	if info.IsDir() {
		return nil
	}
	txID := sa.RecordNew(info)
	defer sa.RecordEnd(txID)

	if skip, reason := shouldSkipUpload(info); skip {
		logging.Debugf(ctx, "Skipped %s because: %s.", src, reason)
		sa.RecordSkip(txID)
		return nil
	}

	relPath, err := filepath.Rel(srcDir, src)
	if err != nil {
		return errors.Annotate(err, "writing from %s to %s", src, dstDir).Err()
	}
	dest := dstDir.Concat(relPath)
	f, err := os.Open(src)
	if err != nil {
		return errors.Annotate(err, "writing from %s to %s", src, dest).Err()
	}
	defer f.Close()

	writer, err := w.client.NewWriter(dest)
	if err != nil {
		return errors.Annotate(err, "writing from %s to %s", src, dest).Err()
	}
	// Ignore errors as we may have already closed writer by the time this runs.
	defer writer.Close()

	bs := make([]byte, info.Size())
	if _, err = f.Read(bs); err != nil {
		return errors.Annotate(err, "writing from %s to %s", src, dest).Err()
	}
	n, err := writer.Write(bs)
	if err != nil {
		return errors.Annotate(err, "writing from %s to %s", src, dest).Err()
	}
	if int64(n) != info.Size() {
		return errors.Reason("length written to %s does not match source file size", dest).Err()
	}
	err = writer.Close()
	if err != nil {
		return errors.Annotate(err, "writer for %s failed to close", dest).Err()
	}
	return nil
}

// shouldSkipUpload determines if a particular file should be skipped.
//
// Also returns a reason for skipping the file.
func shouldSkipUpload(i os.FileInfo) (bool, string) {
	if i.Mode()&os.ModeType == 0 {
		return false, ""
	}

	switch {
	case i.Mode()&os.ModeSymlink == os.ModeSymlink:
		return true, "file is a symlink"
	case i.Mode()&os.ModeDevice == os.ModeDevice:
		return true, "file is a device"
	case i.Mode()&os.ModeNamedPipe == os.ModeNamedPipe:
		return true, "file is a named pipe"
	case i.Mode()&os.ModeSocket == os.ModeSocket:
		return true, "file is a unix domain socket"
	case i.Mode()&os.ModeIrregular == os.ModeIrregular:
		return true, "file is an irregular file of unknown type"
	default:
		return true, "file is a non-file of unknown type"
	}
}

func newStatsAccumulator() *statsAccumulator {
	return &statsAccumulator{
		startTime: time.Now(),
	}
}

type statsAccumulator struct {
	m   sync.Mutex
	txs []txStats

	startTime time.Time
}

type txStats struct {
	// Size of the file, in bytes.
	Size uint64

	Skipped   bool
	Completed bool

	StartTime time.Time
	EndTime   time.Time
}

// RecordNew notifies the beginning of a new transfer.
//
// Argument provides information about the file being transferred.
//
// Returns an opaque ID to be used to record progress of the new transfer.
// Clients should immediately defer RecordEnd() for the returned transfer id.
func (s *statsAccumulator) RecordNew(i os.FileInfo) int {
	s.m.Lock()
	defer s.m.Unlock()

	s.txs = append(s.txs, txStats{
		Size:      uint64(i.Size()),
		StartTime: time.Now(),
	})
	return len(s.txs) - 1
}

// RecordSkip notifies that the file corresponding to the transfer was skipped.
func (s *statsAccumulator) RecordSkip(id int) {
	s.m.Lock()
	defer s.m.Unlock()
	s.txs[id].Skipped = true
}

// RecordEnd marks the end of a particular transfer.
//
// RecordEnd must be called for each transfer begun with RecordNew().
func (s *statsAccumulator) RecordEnd(id int) {
	s.m.Lock()
	defer s.m.Unlock()
	s.txs[id].EndTime = time.Now()
	s.txs[id].Completed = true
}

// Summarize summarizes statistics for file transfers so far.
func (s *statsAccumulator) Summarize(ctx context.Context) {
	s.m.Lock()
	defer s.m.Unlock()

	completed := 0
	inFlight := 0
	sizes := make([]uint64, len(s.txs))
	speeds := make([]float64, len(s.txs))
	runtimes := make([]time.Duration, len(s.txs))
	totalSize := uint64(0)

	for i, tx := range s.txs {
		if !tx.Completed {
			inFlight++
			continue
		}
		completed++
		totalSize += tx.Size
		sizes[i] = tx.Size
		runtimes[i] = tx.EndTime.Sub(tx.StartTime)
		speeds[i] = float64(tx.Size) / runtimes[i].Seconds()
	}

	logging.Infof(ctx, "Elapsed: %s", time.Now().Sub(s.startTime).String())
	logging.Infof(ctx, "Total file transfers completed: %d", completed)
	logging.Infof(ctx, "Transfers still in-flight: %d", inFlight)
	logging.Infof(ctx, "Total size of *completed* file transfers: %s", humanize.Bytes(totalSize))

	if completed > 0 {
		sort.Slice(runtimes, func(i, j int) bool {
			return runtimes[i].Seconds() < runtimes[j].Seconds()
		})
		sort.Slice(sizes, func(i, j int) bool {
			return sizes[i] < sizes[j]
		})
		sort.Float64s(speeds)

		slowest := float64(0.0)
		for _, s := range speeds {
			if s > 0 {
				slowest = s
				break
			}
		}

		var medianSize uint64
		var medianRuntime time.Duration
		var medianSpeed float64
		if completed%2 == 0 {
			medianSize = (sizes[completed/2-1] + sizes[completed/2]) / 2
			medianRuntime = (runtimes[completed/2-1] + runtimes[completed/2]) / 2
			medianSpeed = (speeds[completed/2-1] + speeds[completed/2]) / 2
		} else {
			medianSize = sizes[completed/2]
			medianRuntime = runtimes[completed/2]
			medianSpeed = speeds[completed/2]
		}

		logging.Infof(ctx, "Size of *completed* file transfers: median %s, largest %s",
			humanize.Bytes(medianSize), humanize.Bytes(sizes[len(sizes)-1]))
		logging.Infof(ctx, "Runtime of *completed* transfers: median ~%s, slowest %s", medianRuntime.String(), runtimes[len(runtimes)-1].String())
		logging.Infof(ctx, "Speed of *completed* file transfers: median ~%s/second, slowest ~%s/second",
			humanize.Bytes(uint64(medianSpeed)), humanize.Bytes(uint64(slowest)))
	}
}
