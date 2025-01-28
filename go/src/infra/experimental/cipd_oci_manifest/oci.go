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
	"io"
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

func (o *OCI) process(file fs.File) {
	desc := Descriptor{
		Annotations: map[string]string{
			"path": file.Name(),
		},
	}

	// TODO: model these attributes in a better way
	if file.Executable() {
		desc.Annotations["exec"] = "1"
	}
	if file.Writable() {
		desc.Annotations["writeable"] = "1"
	}
	if mt := file.ModTime(); !mt.IsZero() {
		desc.Annotations["modtime"] = mt.String()
	}
	if wa := file.WinAttrs(); wa != 0 {
		desc.Annotations["win_attrs"] = wa.String()
	}

	h := sha256.New()
	var data []byte
	if file.Symlink() {
		desc.MediaType = "application/vnd.google.archive.symlink.v1"
		data = []byte(must(file.SymlinkTarget()))
		desc.Data = base64.RawStdEncoding.EncodeToString(data)
	} else {
		desc.MediaType = "application/octet-stream"
		rc := must(file.Open())
		defer rc.Close()
		// TODO: avoid paging all data into memory
		data = must(io.ReadAll(rc))
		if len(data) < InlineThreshold {
			// inline it, unfortunately we still need to calculate the hash and add
			// size :/
			desc.Data = base64.RawStdEncoding.EncodeToString(data)
		}
	}
	// TODO: implement multi-chunk files
	desc.Size = int64(len(data))
	must(h.Write(data))
	desc.Digest = "sha256:" + hex.EncodeToString(h.Sum(nil))

	o.mu.Lock()
	defer o.mu.Unlock()
	i, _ := slices.BinarySearchFunc(o.schema.Layers, desc, func(el, target Descriptor) int {
		return cmp.Compare(el.Annotations["path"], target.Annotations["path"])
	})
	o.schema.Layers = slices.Insert(o.schema.Layers, i, desc)
}

func (o *OCI) dump(dumpType string, out io.Writer) {
	// TODO: Deterministically serialize manifest
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	if err := enc.Encode(o.schema); err != nil {
		panic(err)
	}
}
