// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package actions

import (
	"crypto"
	"errors"
	"fmt"

	"infra/libs/cipkg_new/core"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// PackageDependency is the dependency of a package.
type PackageDependency struct {
	Package Package
	Runtime bool
}

// Package represents a high-level package including:
// - A unique package id.
// - A storage handler for the package.
// - The transformed derivation and its unique id.
// - All its dependencies.
// - The action responsible for the package's content.
type Package struct {
	PackageID string
	Handler   core.PackageHandler

	DerivationID string
	Derivation   *core.Derivation

	Dependencies []PackageDependency

	Action *core.Action
}

var (
	ErrUnsupportedAction = errors.New("unsupported action spec")
)

// Transformer is the function transforms an action specification to a
// derivation.
type Transformer func(proto.Message, []PackageDependency) (*core.Derivation, error)

// ActionProcessor processes and transforms actions into packages.
type ActionProcessor struct {
	buildPlatform string
	packages      core.PackageManager
	transformers  map[protoreflect.FullName]Transformer
}

func NewActionProcessor(buildPlat string, pm core.PackageManager) *ActionProcessor {
	ap := &ActionProcessor{
		buildPlatform: buildPlat,
		packages:      pm,
		transformers:  make(map[protoreflect.FullName]Transformer),
	}
	SetTransformer[*core.Action_Command](ap, ActionCommandTransformer)
	SetTransformer[*core.Action_Reexec](ap, ActionReexecTransformer)
	SetTransformer[*core.Action_URLFetch](ap, ActionURLFetchTransformer)
	SetTransformer[*core.Action_FilesCopy](ap, ActionFilesCopyTransformer)
	SetTransformer[*core.Action_CIPDExport](ap, ActionCIPDExportTransformer)
	return ap
}

// SetTransformer set the transformer for the action specification M.
func SetTransformer[M proto.Message](ap *ActionProcessor, tf Transformer) {
	var m M
	ap.transformers[proto.MessageName(m)] = tf
}

func (t *ActionProcessor) Process(a *core.Action) (Package, error) {
	if a.Metadata == nil {
		return Package{}, fmt.Errorf("action name can't be empty: %s", a.Spec)
	}

	pkg := Package{
		Action: a,
	}

	// Recursivedly process all dependencies
	for _, d := range a.Deps {
		dpkg, err := t.Process(d.Action)
		if err != nil {
			return Package{}, err
		}

		pkg.Dependencies = append(pkg.Dependencies, PackageDependency{
			Package: dpkg,
			Runtime: d.Runtime,
		})
	}

	// Parse spec message
	msg, err := func() (proto.Message, error) {
		if s, ok := a.Spec.(*core.Action_Extension); ok {
			return s.Extension.UnmarshalNew()
		}

		rm := a.ProtoReflect()
		fds := rm.Descriptor().Oneofs().ByName("spec")
		fd := rm.WhichOneof(fds)
		if fd == nil {
			return nil, fmt.Errorf("no action spec available: %w", ErrUnsupportedAction)
		}
		return rm.Get(fd).Message().Interface(), nil
	}()
	if err != nil {
		return Package{}, fmt.Errorf("%s: %w", a.Spec, err)
	}

	// Transform spec message
	tr := t.transformers[proto.MessageName(msg)]
	if tr == nil {
		return Package{}, ErrUnsupportedAction
	}
	drv, err := tr(msg, pkg.Dependencies)
	if err != nil {
		return Package{}, fmt.Errorf("%s: %w", a.Spec, err)
	}

	// Update common derivation fields
	drv.Platform = t.buildPlatform
	for _, d := range pkg.Dependencies {
		drv.Inputs = append(drv.Inputs, d.Package.DerivationID)
	}
	pkg.Derivation = drv

	// Calculate DerivationID
	drvID, err := core.GetDerivationID(pkg.Derivation)
	if err != nil {
		return Package{}, err
	}
	pkg.DerivationID = drvID

	// Calculate PackageID
	pkgID := fmt.Sprintf("%s-%s", a.Metadata.Name, drvID)
	pkg.PackageID = pkgID
	pkg.Handler = t.packages.Get(pkgID)

	return pkg, nil
}

func sha256String(m proto.Message) (string, error) {
	const algo = crypto.SHA256
	h := algo.New()
	if err := core.StableHash(h, m); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s:%x", algo, h.Sum(nil)), nil
}
