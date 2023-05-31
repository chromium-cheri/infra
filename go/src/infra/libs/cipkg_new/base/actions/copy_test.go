// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package actions

import (
	"context"
	"embed"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"infra/libs/cipkg_new/core"
	"infra/libs/cipkg_new/testutils"

	"go.chromium.org/luci/common/system/environ"

	. "github.com/smartystreets/goconvey/convey"
	"github.com/spf13/afero"
	"google.golang.org/protobuf/encoding/protojson"
)

func TestProcessCopy(t *testing.T) {
	Convey("Test action processor for copy", t, func() {
		ap := NewActionProcessor("", testutils.NewMockPackageManage(""))

		copy := &core.Action_FilesCopy{
			Files: map[string]*core.Action_FilesCopy_Source{
				"test/file": {
					Content: &core.Action_FilesCopy_Source_Local_{
						Local: &core.Action_FilesCopy_Source_Local{Path: "something"},
					},
					Mode: uint32(fs.ModeSymlink),
				},
			},
		}

		pkg, err := ap.Process(&core.Action{
			Metadata: &core.Action_Metadata{Name: "copy"},
			Deps:     []*core.Action_Dependency{ReexecDependency()},
			Spec:     &core.Action_Copy{Copy: copy},
		})
		So(err, ShouldBeNil)

		b, err := protojson.Marshal(copy)
		So(err, ShouldBeNil)
		So(pkg.Dependencies, ShouldHaveLength, 1)
		So(pkg.Derivation.Args[0], ShouldStartWith, pkg.Dependencies[0].Package.Handler.OutputDirectory())
		So(pkg.Derivation.Args, ShouldContain, cmdCoreCopy)
		So(pkg.Derivation.Args, ShouldContain, string(b))
		So(environ.New(pkg.Derivation.Env).Get(reexecActionName), ShouldEqual, pkg.Dependencies[0].Package.Handler.OutputDirectory())
	})
}

//go:embed copy_test.go
var actionCopyTestEmbed embed.FS

func TestExecuteCopy(t *testing.T) {
	Convey("Test execute action copy", t, func() {
		ctx := context.Background()
		dst := testutils.NewAferoMemMapFs()
		e := &FilesCopyExecutor{}

		Convey("output", func() {
			ctx = environ.New([]string{"somedrv=/abc/efg"}).SetInCtx(ctx)
			a := &core.Action_FilesCopy{
				Files: map[string]*core.Action_FilesCopy_Source{
					filepath.Join("test", "file"): {
						Content: &core.Action_FilesCopy_Source_Output_{
							Output: &core.Action_FilesCopy_Source_Output{Name: "somedrv", Path: "something"},
						},
						Mode: uint32(fs.ModeSymlink),
					},
				},
			}
			b, err := protojson.Marshal(a)
			So(err, ShouldBeNil)

			err = e.Execute(ctx, string(b), dst)
			So(err, ShouldBeNil)

			{
				dst := dst.(afero.Symlinker)
				l, err := dst.ReadlinkIfPossible("test/file")
				So(err, ShouldBeNil)
				So(l, ShouldEqual, filepath.Join(fmt.Sprintf("%c", os.PathSeparator), "abc", "efg", "something"))
			}
		})

		Convey("local", func() {
			Convey("symlink", func() {
				a := &core.Action_FilesCopy{
					Files: map[string]*core.Action_FilesCopy_Source{
						filepath.Join("test", "file"): {
							Content: &core.Action_FilesCopy_Source_Local_{
								Local: &core.Action_FilesCopy_Source_Local{Path: "something"},
							},
							Mode: uint32(fs.ModeSymlink),
						},
					},
				}
				b, err := protojson.Marshal(a)
				So(err, ShouldBeNil)

				err = e.Execute(ctx, string(b), dst)
				So(err, ShouldBeNil)

				{
					dst := dst.(afero.Symlinker)
					l, err := dst.ReadlinkIfPossible("test/file")
					So(err, ShouldBeNil)
					So(l, ShouldEqual, "something")
				}
			})
		})

		Convey("embed", func() {
			e.StoreEmbed("something", actionCopyTestEmbed)

			a := &core.Action_FilesCopy{
				Files: map[string]*core.Action_FilesCopy_Source{
					filepath.Join("test", "files"): {
						Content: &core.Action_FilesCopy_Source_Embed_{
							Embed: &core.Action_FilesCopy_Source_Embed{Ref: "something"},
						},
						Mode: uint32(fs.ModeDir),
					},
					filepath.Join("test", "file"): {
						Content: &core.Action_FilesCopy_Source_Embed_{
							Embed: &core.Action_FilesCopy_Source_Embed{Ref: "something", Path: "copy_test.go"},
						},
						Mode: 0o666,
					},
				},
			}
			b, err := protojson.Marshal(a)
			So(err, ShouldBeNil)

			err = e.Execute(ctx, string(b), dst)
			So(err, ShouldBeNil)

			{
				f, err := dst.Open(filepath.Join("test", "files", "copy_test.go"))
				So(err, ShouldBeNil)
				b, err := io.ReadAll(f)
				So(err, ShouldBeNil)
				So(string(b), ShouldContainSubstring, "Test copy ref embed")
			}
			{
				f, err := dst.Open(filepath.Join("test", "file"))
				So(err, ShouldBeNil)
				b, err := io.ReadAll(f)
				So(err, ShouldBeNil)
				So(string(b), ShouldContainSubstring, "Test copy ref embed")
			}
		})

		Convey("raw", func() {
			Convey("symlink", func() {
				a := &core.Action_FilesCopy{
					Files: map[string]*core.Action_FilesCopy_Source{
						filepath.Join("test", "file"): {
							Content: &core.Action_FilesCopy_Source_Raw{Raw: []byte("something")},
							Mode:    uint32(os.ModeSymlink),
						},
					},
				}
				b, err := protojson.Marshal(a)
				So(err, ShouldBeNil)

				e := &FilesCopyExecutor{}
				err = e.Execute(ctx, string(b), dst)
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "symlink is not supported")
			})

			Convey("dir", func() {
				a := &core.Action_FilesCopy{
					Files: map[string]*core.Action_FilesCopy_Source{
						filepath.Join("test", "file"): {
							Content: &core.Action_FilesCopy_Source_Raw{},
							Mode:    uint32(fs.ModeDir),
						},
					},
				}
				b, err := protojson.Marshal(a)
				So(err, ShouldBeNil)

				e := &FilesCopyExecutor{}
				err = e.Execute(ctx, string(b), dst)
				So(err, ShouldBeNil)

				{
					ok, err := afero.IsDir(dst, filepath.Join("test", "file"))
					So(err, ShouldBeNil)
					So(ok, ShouldBeTrue)
				}
			})

			Convey("file", func() {
				a := &core.Action_FilesCopy{
					Files: map[string]*core.Action_FilesCopy_Source{
						filepath.Join("test", "file"): {
							Content: &core.Action_FilesCopy_Source_Raw{Raw: []byte("something")},
							Mode:    0o777,
						},
					},
				}
				b, err := protojson.Marshal(a)
				So(err, ShouldBeNil)

				e := &FilesCopyExecutor{}
				err = e.Execute(ctx, string(b), dst)
				So(err, ShouldBeNil)

				{
					f, err := dst.Open(filepath.Join("test", "file"))
					So(err, ShouldBeNil)
					b, err := io.ReadAll(f)
					So(err, ShouldBeNil)
					So(string(b), ShouldEqual, "something")
					info, err := f.Stat()
					So(err, ShouldBeNil)
					So(info.Mode().Perm(), ShouldEqual, 0o777)
				}
			})
		})
	})
}

func TestReexecExecuteCopy(t *testing.T) {
	Convey("Test re-execute action copy", t, func() {
		ap := NewActionProcessor("", testutils.NewMockPackageManage(""))

		pkg, err := ap.Process(&core.Action{
			Metadata: &core.Action_Metadata{Name: "copy"},
			Deps:     []*core.Action_Dependency{ReexecDependency()},
			Spec: &core.Action_Copy{Copy: &core.Action_FilesCopy{
				Files: map[string]*core.Action_FilesCopy_Source{
					filepath.Join("test", "file"): {
						Content: &core.Action_FilesCopy_Source_Raw{Raw: []byte("something")},
						Mode:    0o777,
					},
				},
			}},
		})
		So(err, ShouldBeNil)

		dst := testutils.NewAferoMemMapFs()
		NewMain().RunWithArgs(dst, environ.New([]string{"out=out"}), pkg.Derivation.Args, func() {
			panic("unreachable")
		})

		{
			f, err := dst.Open(filepath.Join("out", "test", "file"))
			So(err, ShouldBeNil)
			b, err := io.ReadAll(f)
			So(err, ShouldBeNil)
			So(string(b), ShouldEqual, "something")
			info, err := f.Stat()
			So(err, ShouldBeNil)
			So(info.Mode().Perm(), ShouldEqual, 0o777)
		}
	})
}
