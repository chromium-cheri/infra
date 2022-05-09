package cipkg

import (
	"context"
	"time"
)

// BuildContext provides context for the build environment.
// Platform: The cross-compile tuple for the build.
// Storage: The package storage for add and get packages.
// TODO: Maybe change to GenerationContext since it's not used in build?
type BuildContext struct {
	Platform Platform
	Storage  Storage
	context.Context
}

func (ctx *BuildContext) WithPlatform(plat Platform) *BuildContext {
	return &BuildContext{
		Platform: plat,
		Storage:  ctx.Storage,
		Context:  ctx,
	}
}

// Cross-compile platform tuple.
type Platform struct {
	Build  string
	Host   string
	Target string
}

// Storage represents the management interface for packages. Generator relies on
// storage to provide a place to store and retrieve packages.
type Storage interface {
	Get(id string) Package
	Add(drv Derivation) Package
	Prune(ctx context.Context, ttl time.Duration, max int)
}

// Package is the interface for a package in the storage. The content of a package
// can be built by calling Build(func(Package) error) error, which will make
// package available if successful and can be referenced by other packages.
// Package shouldn't be modified after build. Only read lock is provided in the
// interface, but the implementation should ensure it's exclusively locked during
// the build.
type Package interface {
	Derivation() Derivation
	Directory() string
	Build(func(Package) error) error
	TryRemove() (ok bool, err error)
	Available() (ok bool, mtime time.Time)

	// Package shouldn't be modified after build. Only read lock is provided to
	// prevent the package from being pruned when in use.
	RLock() error
	RUnlock() error
}
