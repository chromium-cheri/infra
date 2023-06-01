// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package actions

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"infra/libs/cipkg_new/core"

	"github.com/spf13/afero"
	"go.chromium.org/luci/common/system/environ"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

type Executor func(ctx context.Context, raw string, dstFS afero.Fs) error

// actions.Main adds --cipkg-exec to main binary for reexec. If --cipkg-exec is
// specified, an executor registered to the main module will be called.
type Main struct {
	execs map[string]Executor
}

func NewMain() *Main {
	return &Main{
		execs: map[string]Executor{
			cmdCoreReexec: ActionReexecExecutor,
			cmdCoreURL:    ActionURLFetchExecutor,
			cmdCoreCopy:   defaultFilesCopyExecutor.Execute,
			cmdCoreCIPD:   ActionCIPDExportExecutor,
		},
	}
}

// Execute the main function.
func (m *Main) Run(main func()) {
	m.RunWithArgs(afero.NewOsFs(), environ.System(), os.Args, main)
}

// Execute the main function with environment and args.
func (m *Main) RunWithArgs(dstFS afero.Fs, env environ.Env, args []string, main func()) {
	// cipkg-exec isn't intended to be called manually.
	// ${self} --cipkg-exec ${cmd} ${protojson}
	if len(args) != 4 || args[1] != "--cipkg-exec" {
		main()
		return
	}

	f := m.execs[args[2]]
	if f == nil {
		panic(fmt.Sprintf("unknown cipkg-exec command: %s", args))
	}

	ctx := env.SetInCtx(context.Background())
	out := NewBasePathFs(dstFS, env.Get("out"))
	if err := f(ctx, args[3], out); err != nil {
		log.Fatalln(err)
	}
}

const cmdCoreReexec = "core/reexec"

// TODO(fancl): Use runtime/debug for git commit/module version if possible.
var reexecFixed = fmt.Sprintf("now:%s", time.Now().UTC())

// ActionReexecTransformer is the default transformer for reexec action.
func ActionReexecTransformer(m proto.Message, deps []PackageDependency) (*core.Derivation, error) {
	a := m.(*core.Action_Reexec)

	b, err := protojson.Marshal(a)
	if err != nil {
		return nil, err
	}

	self, err := os.Executable()
	if err != nil {
		return nil, err
	}

	return &core.Derivation{
		Args:        []string{self, "--cipkg-exec", cmdCoreReexec, string(b)},
		FixedOutput: reexecFixed,
	}, nil
}

// ActionReexecExecutor is the default executor for reexec action.
func ActionReexecExecutor(ctx context.Context, raw string, dstFS afero.Fs) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}

	src, err := os.Open(self)
	if err != nil {
		return err
	}
	defer src.Close()

	dstFile := "cipkg_exec"
	if runtime.GOOS == "windows" {
		dstFile += ".exe"
	}
	dst, err := dstFS.Create(dstFile)
	if err != nil {
		return err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return err
	}

	if err := dstFS.Chmod(dstFile, os.ModePerm); err != nil {
		return err
	}

	return nil
}

const reexecActionName = "_cipkg_exec"

// ReexecDependency returns a default action dependency for any action require
// re-executing the binary.
func ReexecDependency() *core.Action_Dependency {
	return &core.Action_Dependency{
		Action: &core.Action{
			Metadata: &core.Action_Metadata{Name: reexecActionName},
			Spec:     &core.Action_Reexec_{},
		},
		Runtime: false,
	}
}

var (
	ErrReexecNotFound = errors.New("reexec not found in dependencies")
)

// ReexecDerivation returns a derivation for re-executing the self-duplicated
// binary. It sets the FixedOutput using hash generated from action spec.
func ReexecDerivation(cmd string, m proto.Message, deps []PackageDependency, hostEnv bool) (*core.Derivation, error) {
	if len(deps) == 0 {
		return nil, ErrReexecNotFound
	}
	var cipkgExec string
	for _, d := range deps {
		if d.Package.Action.Metadata.Name == reexecActionName {
			cipkgExec = filepath.Join(d.Package.Handler.OutputDirectory(), "cipkg_exec")
			if runtime.GOOS == "windows" {
				cipkgExec += ".exe"
			}
		}
	}
	if cipkgExec == "" {
		return nil, ErrReexecNotFound
	}

	b, err := protojson.Marshal(m)
	if err != nil {
		return nil, err
	}

	fixed, err := sha256String(m)
	if err != nil {
		return nil, err
	}

	env := environ.New(nil)
	if hostEnv {
		env = environ.System()
	}

	return &core.Derivation{
		Args:        []string{cipkgExec, "--cipkg-exec", cmd, string(b)},
		Env:         env.Sorted(),
		FixedOutput: fixed,
	}, nil
}
