// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"sync"

	"go.chromium.org/luci/cipd/client/cipd/fs"
)

type Descriptor struct {
	MediaType    string            `json:"mediaType,omitempty"`
	Digest       string            `json:"digest,omitempty"`
	Size         int64             `json:"size,omitempty"`
	Urls         []string          `json:"urls,omitempty"`
	Annotations  map[string]string `json:"annotations,omitempty"`
	Data         string            `json:"data,omitempty"`
	ArtifactType string            `json:"artifactType,omitempty"`
}

type Schema struct {
	Version      int          `json:"schemaVersion,omitempty"`
	MediaType    string       `json:"mediaType,omitempty"`
	ArtifactType string       `json:"artifactType,omitempty"`
	Config       Descriptor   `json:"config,omitempty"`
	Layers       []Descriptor `json:"layers,omitempty"`
}

type OCI struct {
	schema *Schema
	hashes [][]byte
	mu     sync.Mutex
}

var _ manifester = (*OCI)(nil)

func (o *OCI) init(packageName string) {
	o.schema = &Schema{
		Version: 2,
		// I think this mediaType may be incorrect, because we're going to have
		// out-of-spec layer descriptors?
		MediaType:    "application/vnd.oci.image.manifest.v1+json",
		ArtifactType: "application/vnd.google.archive.v1+json",
		// Config? We need package name in here somewhere.
		Layers: []Descriptor{},
	}
}

func (o *OCI) makeAttrs(desc *Descriptor, file fs.File) {
	// TODO: model these attributes in a better way
	if file.Executable() {
		desc.Annotations["exec"] = "1"
	}
	if file.Writable() {
		desc.Annotations["writable"] = "1"
	}
	if mt := file.ModTime(); !mt.IsZero() {
		desc.Annotations["modtime"] = mt.String()
	}
	if wa := file.WinAttrs(); wa != 0 {
		desc.Annotations["win_attrs"] = wa.String()
	}
}

func (o *OCI) handleSymlink(file fs.File) []Descriptor {
	data := []byte(must(file.SymlinkTarget()))

	desc := Descriptor{
		Annotations: map[string]string{
			"path": file.Name(),
		},
		MediaType: "application/vnd.google.archive.symlink.v1",
		Data:      base64.RawStdEncoding.EncodeToString(data),
		Size:      int64(len(data)),
		Digest:    o.digest(data),
	}
	return []Descriptor{desc}
}

func (o *OCI) digest(data []byte) string {
	h := sha256.New()
	h.Write(data)
	hsh := h.Sum(nil)
	o.mu.Lock()
	o.hashes = append(o.hashes, hsh)
	o.mu.Unlock()
	return "sha256:" + hex.EncodeToString(hsh)
}

func (o *OCI) handleFile(file fs.File) []Descriptor {
	rc := must(file.Open())
	defer rc.Close()
	// TODO: avoid paging all data into memory
	data := must(io.ReadAll(rc))
	overallHash := o.digest(data)

	var rets []Descriptor

	if file.Size() > LargeFileThreshold {
		chunkNum := 0
		for chunk := range slices.Chunk(data, LargeFileThreshold) {
			rets = append(rets, Descriptor{
				MediaType: "application/vnd.google.archive.filechunk.v1",
				Annotations: map[string]string{
					"path":   file.Name(),
					"offset": fmt.Sprint(chunkNum * LargeFileThreshold),
				},
				Size:   int64(len(chunk)),
				Digest: o.digest(chunk),
			})
			chunkNum++
		}
		rets[len(rets)-1].Annotations["overallSize"] = fmt.Sprint(len(data))
		rets[len(rets)-1].Annotations["overallDigest"] = overallHash
	} else {
		desc := Descriptor{
			MediaType: "application/octet-stream",
			Digest:    overallHash,
			Annotations: map[string]string{
				"path": file.Name(),
			},
		}
		if file.Size() < InlineThreshold {
			desc.Data = base64.RawStdEncoding.EncodeToString(data)
			desc.Size = int64(len(data))
		}

		rets = []Descriptor{desc}
	}

	return rets
}

func (o *OCI) process(file fs.File) {
	var descs []Descriptor
	if file.Symlink() {
		descs = o.handleSymlink(file)
	} else {
		descs = o.handleFile(file)
	}

	o.makeAttrs(&descs[len(descs)-1], file)

	o.mu.Lock()
	defer o.mu.Unlock()
	i, _ := slices.BinarySearchFunc(o.schema.Layers, descs[0], func(el, target Descriptor) int {
		return cmp.Compare(el.Annotations["path"], target.Annotations["path"])
	})
	o.schema.Layers = slices.Insert(o.schema.Layers, i, descs...)
}

func (o *OCI) fixup() {}

func (o *OCI) dump(dumpType string, outPath string) {
	ofile := must(os.Create(outPath))
	defer ofile.Close()

	// TODO: Deterministically serialize manifest
	enc := json.NewEncoder(ofile)
	enc.SetIndent("", "  ")
	if err := enc.Encode(o.schema); err != nil {
		panic(err)
	}
}

func (o *OCI) getrefs() *HashGroups {
	return &HashGroups{Groups: []*HashGroups_Group{
		makeHashGroup(o.hashes),
	}}
}
