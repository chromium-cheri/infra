// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package builtins

import (
	"context"
	"crypto"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"infra/libs/cipkg/actions"
	"infra/libs/cipkg/builds"
	"infra/libs/cipkg/fsutils"

	. "github.com/smartystreets/goconvey/convey"
)

func TestExecuteFetchURL(t *testing.T) {
	Convey("Test execute fetch url", t, func() {
		mux := http.NewServeMux()
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if _, err := w.Write([]byte(r.URL.Path)); err != nil {
				panic(err)
			}
		})
		s := httptest.NewServer(mux)
		defer s.Close()

		bctx := &builds.BuildContext{
			Context: context.Background(),
		}

		dst := fsutils.NewAferoMemMapFs()
		ectx := &actions.ExecutionContext{
			OutputDir: "out",
			Context:   context.WithValue(context.Background(), actions.TargetFSKey, dst),

			Stdout: os.Stdout,
			Stderr: os.Stderr,
		}

		Convey("Test fetch files", func() {
			a, err := FetchURLs{
				"test1": {
					URL:           s.URL + "/something/test1",
					HashAlgorithm: HashIgnore,
				},
				"dir/test2": {
					URL:           s.URL + "/test2",
					HashAlgorithm: HashIgnore,
				},
			}.Generate(bctx)
			So(err, ShouldBeNil)

			_, err = actions.Execute(ectx, a)
			So(err, ShouldBeNil)

			f, err := dst.Open("out/test1")
			So(err, ShouldBeNil)
			b, err := io.ReadAll(f)
			So(err, ShouldBeNil)
			So(string(b), ShouldEqual, "/something/test1")

			f, err = dst.Open("out/dir/test2")
			So(err, ShouldBeNil)
			b, err = io.ReadAll(f)
			So(err, ShouldBeNil)
			So(string(b), ShouldEqual, "/test2")
		})

		Convey("Test verify file succeeded", func() {
			a, err := FetchURLs{
				"test1": {
					URL:           s.URL + "/something/test1",
					HashAlgorithm: crypto.SHA256,
					HashString:    "c8277b7eba9ad1ad56b1bda568b7cf24fc2845d7019bf7c8ca4c5fc0597adcc4",
				},
			}.Generate(bctx)
			So(err, ShouldBeNil)

			_, err = actions.Execute(ectx, a)
			So(err, ShouldBeNil)

			f, err := dst.Open("out/test1")
			So(err, ShouldBeNil)
			b, err := io.ReadAll(f)
			So(err, ShouldBeNil)
			So(string(b), ShouldEqual, "/something/test1")
		})

		Convey("Test verify file failed", func() {
			a, err := FetchURLs{
				"test1": {
					URL:           s.URL + "/something/test1",
					HashAlgorithm: crypto.SHA256,
					HashString:    "1234",
				},
			}.Generate(bctx)
			So(err, ShouldBeNil)

			_, err = actions.Execute(ectx, a)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldStartWith, "hash mismatch:")
		})
	})
}
