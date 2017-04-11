// Copyright 2017 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"cloud.google.com/go/storage"
	"golang.org/x/net/context"
	"google.golang.org/api/iterator"

	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/gcloud/gs"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/common/sync/parallel"
)

// AtomicCounter is a 64-bit atomic counter.
type AtomicCounter struct {
	v int64
}

// Add adds a value to the counter.
func (ac *AtomicCounter) Add(v int64) { atomic.AddInt64(&ac.v, v) }

// Increment increments the counter's value by 1.
func (ac *AtomicCounter) Increment() { ac.Add(1) }

// Value returns the counter's current value.
func (ac *AtomicCounter) Value() int64 { return atomic.LoadInt64(&ac.v) }

// Mirror uses a Scraper to mirror file contents to Google Storage.
type Mirror struct {
	Scraper Scraper

	GSPath   gs.Path
	GSClient *storage.Client
	DryRun   bool
	Workers  int
}

// MirrorStats are stats generated during mirroring.
type MirrorStats struct {
	RemoteDirs  AtomicCounter
	RemoteFiles AtomicCounter

	UpToDateFiles AtomicCounter
	UpdatedFiles  AtomicCounter
	NewFiles      AtomicCounter
	MirrorBytes   AtomicCounter
}

// MirroredFile is a base mirrored file.
//
// Since mirroring may encounter multiple files with the same filename, we
// use a versioning scheme to allow them to coexist. A MirroredFile holds
// information for all versions for a given base name.
type MirroredFile struct {
	// Name is the name of the mirrored file.
	Name string

	// Versions is a map of actual mirrored version to its mirrored path.
	//
	// Version 0 will have the base name. All other versions will have permuted
	// names.
	Versions map[int]*storage.ObjectAttrs
}

func (mf *MirroredFile) String() string {
	return fmt.Sprintf("%s (%d version(s))", mf.Name, len(mf.Versions))
}

// Latest returns the latest timestamp across all Versions.
func (mf *MirroredFile) Latest() (latest time.Time) {
	for _, v := range mf.Versions {
		if v.Updated.After(latest) {
			latest = v.Updated
		}
	}
	return
}

// Update updates the Mirror from its remote source.
func (m *Mirror) Update(c context.Context) error {
	// Reset our stats.
	var stats MirrorStats
	defer func() {
		// Always report our update stats.
		logging.Fields{
			"remoteDirs":    stats.RemoteDirs.Value(),
			"remoteFiles":   stats.RemoteFiles.Value(),
			"upToDateFiles": stats.UpToDateFiles.Value(),
			"updatedFiles":  stats.UpdatedFiles.Value(),
			"newFiles":      stats.NewFiles.Value(),
			"mirroredBytes": stats.MirrorBytes.Value(),
		}.Infof(c, "Finished update round.")
	}()

	mirrorWorkers := m.Workers
	if mirrorWorkers <= 0 {
		mirrorWorkers = 1
	}

	c, cancelFunc := context.WithCancel(c)
	defer cancelFunc()

	// Scrape the remote site and process each directory.
	var scrapeErr error
	poolErr := parallel.WorkPool(mirrorWorkers, func(workC chan<- func() error) {
		scrapeErr = m.Scraper.Walk(c, func(dir string, files []*RemoteFile) error {
			stats.RemoteDirs.Increment()
			gsDir := m.gsPathFor(dir)
			bucket := m.GSClient.Bucket(gsDir.Bucket())

			// Scan all of the files in the Google Storage bucket. Since we can have
			// duplicates, we store each file in a MirroredFile.
			logging.Debugf(c, "Processing %d file(s) for mirror: %s", len(files), gsDir)
			mirrorFiles, err := m.loadMirroredFiles(c, bucket, gsDir)
			if err != nil {
				cancelFunc()
				return errors.Annotate(err).Reason("failed to load mirror files for: %(path)s").
					D("path", gsDir).
					Err()
			}
			for _, f := range files {
				// Check to see if we've been cancelled.
				select {
				case <-c.Done():
					return c.Err()
				default:
				}

				f := f
				stats.RemoteFiles.Increment()

				mirrorCur := mirrorFiles[f.Name]
				if mirrorCur != nil {
					if !isNewerThan(f, mirrorCur) {
						// This file is already mirrored, and the remote file is not newer than
						// our mirror, so skip.
						stats.UpToDateFiles.Increment()
						logging.Debugf(c, "Remote file [%s] is not newer than [%s]; ignoring", f, mirrorCur)
						continue
					}

					stats.UpdatedFiles.Increment()
				} else {
					stats.NewFiles.Increment()
				}

				// Dispatch a mirror task for this file.
				workC <- func() error {
					return m.mirrorFile(c, bucket, gsDir, mirrorCur, f, &stats)
				}
			}

			return nil
		})
	})
	switch {
	case poolErr != nil:
		return poolErr
	case scrapeErr != nil:
		return scrapeErr
	default:
		return nil
	}
}

func (m *Mirror) gsPathFor(path string) gs.Path {
	gp := m.GSPath
	if path != "" {
		// Generate our equivalent GS path. We can use Concat, since both the
		// scraper and Google Storage paths use "/" as their delimiter.
		gp = gp.Concat(strings.Trim(path, "/"))
	}
	return gp
}

func (m *Mirror) loadMirroredFiles(c context.Context, b *storage.BucketHandle, gsDir gs.Path) (map[string]*MirroredFile, error) {
	dirName := gsDir.Filename() + "/"
	oi := b.Objects(c, &storage.Query{
		Delimiter: "/",
		Prefix:    dirName,
		Versions:  false,
	})

	files := make(map[string]*MirroredFile)
	for done := false; !done; {
		attrs, err := oi.Next()
		switch err {
		case nil:
		case iterator.Done:
			done = true
		default:
			return nil, errors.Annotate(err).Reason("failed to list bucket: %(path)s").
				D("path", gsDir).
				Err()
		}

		if attrs != nil {
			if !strings.HasPrefix(attrs.Name, dirName) {
				logging.Warningf(c, "Query for [%s] returned external file: %s", dirName, attrs.Name)
				continue
			}

			fileName := attrs.Name[len(dirName):]
			if strings.IndexRune(fileName, '/') >= 0 {
				logging.Warningf(c, "Query for [%s] returned non-local file: %s", dirName, attrs.Name)
				continue
			}

			baseName, version := parseVersionedName(fileName)
			mf := files[baseName]
			if mf == nil {
				mf = &MirroredFile{
					Name:     baseName,
					Versions: make(map[int]*storage.ObjectAttrs),
				}
				files[baseName] = mf
			}
			mf.Versions[version] = attrs
		}
	}
	return files, nil
}

func (m *Mirror) mirrorFile(c context.Context, b *storage.BucketHandle, gsDir gs.Path,
	cur *MirroredFile, rf *RemoteFile, stats *MirrorStats) error {

	name := rf.Name
	if cur != nil && cur.Versions[0] != nil {
		latest := 0
		for k := range cur.Versions {
			if latest < k {
				latest = k
			}
		}
		name = makeVersionedName(name, latest+1)
	}
	gsPath := gsDir.Concat(name)

	// If we're doing a dry run, stop here.
	if m.DryRun {
		logging.Infof(c, "(Dry-Run) Mirroring file [%s] => [%s]", rf, gsPath)
		return nil
	}

	// Download the remote file.
	rfd, err := rf.Open(c)
	if err != nil {
		return err
	}
	defer func() {
		if err := rfd.Close(); err != nil {
			logging.WithError(err).Warningf(c, "Failed to close remote file: %s", rf.URL)
		}
	}()

	logging.Infof(c, "Mirroring file [%s] => [%s]", rf, gsPath)
	obj := b.Object(gsPath.Filename()).If(storage.Conditions{
		DoesNotExist: true,
	})

	w := obj.NewWriter(c)
	cnt, err := copyWithBufferPool(w, rfd)
	if err != nil {
		// Explicitly do NOT close "w", so we don't actually create the new file.
		return errors.Annotate(err).Reason("failed to copy remote file to: %(dst)s").
			D("dst", gsPath).
			D("url", rf.URL.String()).
			Err()
	}
	stats.MirrorBytes.Add(cnt)

	// Close the mirror file, committing it to storage.
	if err := w.Close(); err != nil {
		return errors.Annotate(err).Reason("failed to close mirror file: %(dst)s").
			D("dst", gsPath).
			Err()
	}

	logging.Infof(c, "Mirrored file [%s] => [%s] (%d)", rf.URL, gsPath, cnt)
	return nil
}

func isNewerThan(f *RemoteFile, other *MirroredFile) bool {
	if other == nil {
		return true
	}

	latest := other.Latest()
	return latest.IsZero() || f.Modified.After(latest)
}

// bufferPoolSize is the size of buffers in the buffer pool (1MB).
const bufferPoolSize = 1 * 1024 * 1024

var bufferPool = sync.Pool{
	New: func() interface{} {
		return make([]byte, bufferPoolSize)
	},
}

func copyWithBufferPool(w io.Writer, r io.Reader) (int64, error) {
	buf := bufferPool.Get().([]byte)
	defer bufferPool.Put(buf)
	return io.CopyBuffer(w, r, buf)
}
