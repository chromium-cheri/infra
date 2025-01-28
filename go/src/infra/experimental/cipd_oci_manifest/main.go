// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:generate cproto

package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"runtime"
	"sync/atomic"

	"go.chromium.org/luci/cipd/client/cipd/fs"
	"go.chromium.org/luci/cipd/client/cipd/pkg"
	"go.chromium.org/luci/cipd/client/cipd/reader"
	"go.chromium.org/luci/common/sync/parallel"
)

func must[T any](val T, err error) T {
	if err != nil {
		panic(err)
	}
	return val
}

type manifester interface {
	init(packageName string)
	process(file fs.File)
	dump(dumpType string, out io.Writer)
}

const InlineThreshold = 256

// Transforms an existing CIPD package on disk into a theoretical OCI Image
// Manifest 1.1 JSON.
//
// Manifest spec: https://github.com/opencontainers/image-spec/blob/main/manifest.md
//
// Some things (like mediaType fields) are made up for this theoretical format.
func main() {
	path := ""
	opts := reader.OpenInstanceOpts{
		VerificationMode: reader.SkipHashVerification,
		// Just some random InstanceID - it doesn't matter for this tool.
		InstanceID: "Ie7jj9gt87p4M9aSPqoogrnGqkR8aNKYTR5m3gUOc3oC",
	}
	var output manifester
	dumpType := "oci"
	switch {
	case len(os.Args) == 3:
		dumpType = os.Args[2]
		switch dumpType {
		case "pb", "jsonpb":
			output = &ProtoManifest{}
		case "oci":
			output = &OCI{}
		default:
			fmt.Fprintln(os.Stderr, "unknown dumpType %q", dumpType)
			os.Exit(1)
		}
		fallthrough
	case len(os.Args) == 2:
		path = os.Args[1]
	default:
		fmt.Fprintln(os.Stderr, "cipd_oci_manifest path/to/pkg [oci|pb|jsonpb]")
		os.Exit(1)
	}

	ctx := context.Background()
	input := must(reader.OpenInstance(ctx, must(pkg.NewFileSource(path)), opts))
	defer input.Close(ctx, false)

	P := runtime.NumCPU() * 2

	files := input.Files()
	fcount := len(files)

	output.init(input.Pin().PackageName)

	counter := int64(0)
	parallel.WorkPool(P, func(c chan<- func() error) {
		for _, file := range files {
			c <- func() error {
				output.process(file)
				if cval := atomic.AddInt64(&counter, 1); cval%1000 == 0 {
					fmt.Fprintf(os.Stderr, "added %d/%d files\r", cval, fcount)
				}
				return nil
			}
		}
	})

	fmt.Fprintf(os.Stderr, "added %d/%d files\r", counter, fcount)
	fmt.Fprintln(os.Stderr, "\nserializing")

	output.dump(dumpType, os.Stdout)
}
