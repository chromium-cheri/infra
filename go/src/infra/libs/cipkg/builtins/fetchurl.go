// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package builtins

import (
	"bytes"
	"crypto"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"infra/libs/cipkg/actions"
	"infra/libs/cipkg/builds"
	"infra/libs/cipkg/fsutils"
)

var _ builds.Generator = &FetchURLs{}

type FetchURL struct {
	URL           string
	Mode          fs.FileMode
	HashAlgorithm crypto.Hash
	HashString    string
}

func (u *FetchURL) fixed() string {
	if u.HashAlgorithm != HashIgnore {
		return fmt.Sprintf("url:%s:%s", u.HashAlgorithm, u.HashString)
	}
	return fmt.Sprintf("url:%s", u.URL)
}

// FetchURLs downloads files from servers.
type FetchURLs map[string]FetchURL

func (f FetchURLs) Generate(ctx *builds.BuildContext) (actions.Action, error) {
	mfs := fsutils.NewMemFS()
	cleaned := make(FetchURLs)
	for name, u := range f {
		if u.HashAlgorithm == 0 {
			return nil, fmt.Errorf("unknown hash algorithm: %d", u.HashAlgorithm)
		}
		if u.Mode == 0 {
			// default rw-rw-r--
			u.Mode = 0664
		}

		name = path.Clean(name)
		fixed := u.fixed()
		if err := mfs.Add(fsutils.FileData{
			Name: name,
			Mode: u.Mode,
			Size: int64(len(fixed)),
		}.ToFSFile(strings.NewReader(fixed))); err != nil {
			return nil, err
		}
		cleaned[name] = u
	}

	hf := crypto.MD5
	h := hf.New()
	if err := getHashFromFS(mfs, false, h); err != nil {
		return nil, err
	}
	fixed := fmt.Sprintf("url:%s:%x", hf, h.Sum(nil))

	mfs.Overlay = cleaned
	actions.StoreOutput(fixed, mfs)

	return &actions.Files{
		FixedOutput: fixed,
	}, nil
}

func (f FetchURLs) Open(name string) (fs.File, error) {
	name = path.Clean(name)

	u, ok := f[name]
	if !ok {
		return nil, fs.ErrNotExist
	}

	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DisableCompression = true
	clt := &http.Client{
		Transport: tr,
	}

	resp, err := clt.Get(u.URL)
	if err != nil {
		return nil, fmt.Errorf("get url failed: %w", err)
	}

	r := resp.Body
	if u.HashAlgorithm != HashIgnore {
		h := u.HashAlgorithm.New()
		expected, err := hex.DecodeString(u.HashString)
		if err != nil {
			return nil, fmt.Errorf("decode hash string failed: %s: %w", u.HashString, err)
		}
		r = newVerifyReader(r, h, expected)
	}

	return fsutils.FileData{
		Name: name,
		Size: resp.ContentLength,
		Mode: u.Mode,
	}.ToFSFile(r), nil
}

type verifyReader struct {
	io.Reader
	hash     hash.Hash
	expected []byte
}

func newVerifyReader(r io.Reader, h hash.Hash, expected []byte) io.ReadCloser {
	return &verifyReader{
		Reader:   io.TeeReader(r, h),
		hash:     h,
		expected: expected,
	}
}

func (r *verifyReader) Close() error {
	actual := r.hash.Sum(nil)
	if !bytes.Equal(r.expected, actual) {
		return fmt.Errorf("hash mismatch: expected: %x, actual: %x", r.expected, actual)
	}

	if c, ok := r.Reader.(io.Closer); ok {
		return c.Close()
	}
	return nil
}

const HashIgnore crypto.Hash = 255

// If no hash algorithm is provided, we will use an empty hash to skip the
// check and assume the artifact from the url is always same. This is only
// used for legacy content.
type emptyHash struct{}

func (h *emptyHash) Write(p []byte) (int, error) { return len(p), nil }
func (h *emptyHash) Sum(b []byte) []byte         { return []byte{} }
func (h *emptyHash) Reset()                      {}
func (h *emptyHash) Size() int                   { return 0 }
func (h *emptyHash) BlockSize() int              { return 0 }
