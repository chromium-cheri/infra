// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package actions

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"infra/libs/cipkg_new/core"

	"github.com/spf13/afero"
	"go.chromium.org/luci/common/system/environ"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

const cmdCoreCopy = "core/copy"

func ActionFilesCopyTransformer(m proto.Message, deps []PackageDependency) (*core.Derivation, error) {
	drv, err := ReexecDerivation(cmdCoreCopy, m.(*core.Action_FilesCopy), deps, false)
	if err != nil {
		return nil, err
	}

	for _, d := range deps {
		name := d.Package.Action.Metadata.Name
		outDir := d.Package.Handler.OutputDirectory()
		drv.Env = append(drv.Env, fmt.Sprintf("%s=%s", name, outDir))
	}
	return drv, nil
}

var defaultFilesCopyExecutor = filesCopyExecutor{}

// RegisterEmbed regists the embedded fs with ref. It can be retrieved by copy
// actions using "embed://${ref}". Embedded fs need to be registered in init() for
// re-exec executor.
func RegisterEmbed(ref string, e embed.FS) {
	defaultFilesCopyExecutor.StoreEmbed(ref, e)
}

// All fs.FS must be registered in init() so when being executed from reexec,
// they are still available.
type filesCopyExecutor struct {
	embeds sync.Map
}

func (f *filesCopyExecutor) StoreEmbed(ref string, e embed.FS) {
	f.embeds.LoadOrStore(ref, e)
}

func (f *filesCopyExecutor) LoadEmbed(ref string) (embed.FS, bool) {
	e, ok := f.embeds.Load(ref)
	if !ok {
		return embed.FS{}, false
	}
	return e.(embed.FS), true
}

func (f *filesCopyExecutor) Execute(ctx context.Context, raw string, dstFS afero.Fs) error {
	var a core.Action_FilesCopy
	if err := protojson.Unmarshal([]byte(raw), &a); err != nil {
		return err
	}

	env := environ.FromCtx(ctx)
	for dst, srcFile := range a.Files {
		if err := dstFS.MkdirAll(path.Dir(dst), fs.ModePerm); err != nil {
			return fmt.Errorf("failed to create directory: %s: %w", path.Base(dst), err)
		}
		m := fs.FileMode(srcFile.Mode)

		switch c := srcFile.Content.(type) {
		case *core.Action_FilesCopy_File_Ref:
			if err := f.copyRef(c.Ref, a.FollowSymlinks, env, dst, m, dstFS); err != nil {
				return err
			}
		case *core.Action_FilesCopy_File_Raw:
			if err := f.copyRaw(c.Raw, dst, m, dstFS); err != nil {
				return err
			}
		}
	}
	return nil
}

func (f *filesCopyExecutor) copyRef(ref string, followSymlinks bool, env environ.Env, dst string, m fs.FileMode, dstFS afero.Fs) error {
	u, err := url.Parse(ref)
	if err != nil {
		return fmt.Errorf("failed to parse ref for %s: %s: %w", dst, ref, err)
	}
	switch u.Scheme {
	case "file":
		src := filepath.Join(env.Get(u.Host), filepath.FromSlash(u.Path))
		switch m.Type() {
		case fs.ModeSymlink:
			if followSymlinks == true {
				return fmt.Errorf("invalid file spec: followSymlinks can't be used with symlink file: %s", dst)
			}
			dstFS, ok := dstFS.(afero.Symlinker)
			if !ok {
				return fmt.Errorf("symlink not supported on the destination filesystem: %s", dst)
			}
			if err := dstFS.SymlinkIfPossible(src, dst); err != nil {
				return fmt.Errorf("failed to create symlink: %s -> %s: %w", dst, src, err)
			}
			return nil
		case fs.ModeDir:
			if m != 0 {
				return fmt.Errorf("invalid file spec: mode for dir fs must be empty: %s", dst)
			}
			if err := copyFS(src, os.DirFS(src), followSymlinks, afero.NewBasePathFs(dstFS, dst)); err != nil {
				return fmt.Errorf("failed to copy dir fs: %s -> %s: %w", src, dst, err)
			}
			return nil
		case 0: // Regular File
			f, err := os.Open(src)
			if err != nil {
				return fmt.Errorf("failed to open source file for %s: %s: %w", dst, u, err)
			}
			defer f.Close()
			if err := createFile(dst, f, m, dstFS); err != nil {
				return fmt.Errorf("failed to create file for %s: %s: %w", dst, u, err)
			}
			return nil
		default:
			return fmt.Errorf("unknown file type for %s: %s", dst, m.Type())
		}
	case "embed":
		if m != 0 {
			return fmt.Errorf("invalid file spec: mode for embed fs must be empty: %s", dst)
		}
		ref, err := url.PathUnescape(u.Host)
		if err != nil {
			return fmt.Errorf("failed to unescape ref for %s: %s: %w", dst, u.Path, err)
		}
		e, ok := f.LoadEmbed(ref)
		if !ok {
			return fmt.Errorf("failed to load embedded fs for %s: %s", dst, ref)
		}

		var src fs.FS = e
		if u.Path != "/" {
			src, err = fs.Sub(e, strings.TrimPrefix(u.Path, "/"))
		}
		if err != nil {
			return fmt.Errorf("failed to load subdir fs for %s: %s: %w", dst, u.Path, err)
		}
		if err := copyFS("", src, followSymlinks, afero.NewBasePathFs(dstFS, dst)); err != nil {
			return fmt.Errorf("failed to copy embedded fs for %s: %s: %w", dst, ref, err)
		}
		return nil
	default:
		return fmt.Errorf("unknown ref scheme %s: %s", dst, u)
	}
}

func (f *filesCopyExecutor) copyRaw(raw []byte, dst string, m fs.FileMode, dstFS afero.Fs) error {
	switch m.Type() {
	case fs.ModeSymlink:
		return fmt.Errorf("invalid file spec for %s: symlink must be used with reference file:///", dst)
	case fs.ModeDir:
		if err := dstFS.MkdirAll(dst, m); err != nil {
			return fmt.Errorf("failed to create directory: %s: %w", path.Base(dst), err)
		}
		return nil
	case 0: // Regular File
		if err := createFile(dst, bytes.NewReader(raw), m, dstFS); err != nil {
			return fmt.Errorf("failed to create file: %s: %w", dst, err)
		}
		return nil
	default:
		return fmt.Errorf("unknown file type for %s: %s", dst, m.Type())
	}
}

func createFile(dst string, r io.Reader, m fs.FileMode, dstFS afero.Fs) error {
	f, err := dstFS.Create(dst)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := io.Copy(f, r); err != nil {
		return err
	}
	if err := dstFS.Chmod(dst, m); err != nil {
		return err
	}
	return nil
}

func copyFS(srcPath string, src fs.FS, followSymlinks bool, dstFS afero.Fs) error {
	return fs.WalkDir(src, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		log.Printf("copying %s\n", name)

		var cerr error
		err = func() error {
			switch {
			case d.Type() == fs.ModeSymlink && !followSymlinks:
				src, ok := src.(ReadLinkFS)
				if !ok {
					return fmt.Errorf("readlink not supported on the source filesystem: %s", name)
				}
				target, err := src.ReadLink(name)
				if err != nil {
					return fmt.Errorf("failed to read link: %s: %w", name, err)
				}
				target = filepath.Join(srcPath, filepath.FromSlash(target))

				dstFS, ok := dstFS.(afero.Symlinker)
				if !ok {
					return fmt.Errorf("symlink not supported on the destination filesystem: %s", name)
				}
				if err := dstFS.SymlinkIfPossible(target, name); err != nil {
					return fmt.Errorf("failed to create symlink: %s -> %s: %w", name, target, err)
				}
			case d.Type() == fs.ModeDir:
				if err := dstFS.MkdirAll(name, fs.ModePerm); err != nil {
					return fmt.Errorf("failed to create dir: %s: %w", name, err)
				}
				return nil
			default: // Regular File
				// Copy file content
				dstFile, err := dstFS.Create(name)
				if err != nil {
					return fmt.Errorf("failed to create dst file: %s: %w", name, err)
				}
				defer func() { cerr = errors.Join(cerr, dstFile.Close()) }()

				srcFile, err := src.Open(name)
				if err != nil {
					return fmt.Errorf("failed to open src file: %s: %w", name, err)
				}
				defer func() { cerr = errors.Join(cerr, srcFile.Close()) }()

				info, err := fs.Stat(src, name)
				if err != nil {
					return fmt.Errorf("failed to get file mode: %s: %w", name, err)
				}

				if err := createFile(name, srcFile, info.Mode(), dstFS); err != nil {
					return fmt.Errorf("failed to create file: %s: %w", name, err)
				}
			}
			return nil
		}()

		return errors.Join(err, cerr)
	})
}

// ReadLinkFS is the interface implemented by a file system that supports
// symbolic links.
// TODO(fancl): Replace it with https://github.com/golang/go/issues/49580
type ReadLinkFS interface {
	fs.FS

	// ReadLink returns the destination of the named symbolic link.
	// Link destinations will always be slash-separated paths.
	// NOTE: Although in the standard library the link destination is guaranteed
	// to be a path inside FS. We may return host destination for our use cases.
	ReadLink(name string) (string, error)
}
