// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package builtins

import (
	"context"
	"io"
	"io/fs"
	"os"
	"testing"

	"infra/libs/cipkg/actions"
	"infra/libs/cipkg/builds"
	"infra/libs/cipkg/fsutils"

	. "github.com/smartystreets/goconvey/convey"
	"github.com/spf13/afero"
)

func addFile(t *testing.T, afs afero.Fs, name, content string, mode fs.FileMode) {
	t.Helper()
	f, err := afs.Create(name)
	So(err, ShouldBeNil)
	_, err = f.WriteString(content)
	So(err, ShouldBeNil)
	err = f.Close()
	So(err, ShouldBeNil)
	err = afs.Chmod(name, mode)
	So(err, ShouldBeNil)
}

func TestExecuteCopy(t *testing.T) {
	Convey("Test execute copy", t, func() {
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

		src := fsutils.NewAferoMemMapFs()

		Convey("Test copy normal file", func() {
			addFile(t, src, "test", "something", 0o777)

			a, err := CopyFiles{
				Files: fsutils.NewAferoIOFS(src),
			}.Generate(bctx)
			So(err, ShouldBeNil)

			_, err = actions.Execute(ectx, a)
			So(err, ShouldBeNil)

			{
				f, err := dst.Open("out/test")
				So(err, ShouldBeNil)
				b, err := io.ReadAll(f)
				So(err, ShouldBeNil)
				So(string(b), ShouldEqual, "something")
				info, err := f.Stat()
				So(err, ShouldBeNil)
				So(info.Mode().Perm(), ShouldEqual, 0o777)
			}
		})

		Convey("Test copy directory", func() {
			err := src.MkdirAll("test1/test2", os.ModePerm)
			So(err, ShouldBeNil)

			a, err := CopyFiles{
				Files: fsutils.NewAferoIOFS(src),
			}.Generate(bctx)
			So(err, ShouldBeNil)

			_, err = actions.Execute(ectx, a)
			So(err, ShouldBeNil)

			for _, name := range []string{"out/test1", "out/test1/test2"} {
				f, err := dst.Open(name)
				So(err, ShouldBeNil)
				info, err := f.Stat()
				So(err, ShouldBeNil)
				So(info.IsDir(), ShouldBeTrue)
				So(info.Mode().Perm(), ShouldEqual, 0o777)
			}
		})
	})
}
