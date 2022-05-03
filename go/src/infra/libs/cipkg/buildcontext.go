package cipkg

import (
	"context"
)

type Package interface {
	Derivation() Derivation
	Directory() string
	Build(func(Package) error) error
	// Remove() error
	Available() bool

	// Package shouldn't be modified after build. Only read lock is provided to
	// prevent package from being pruned when in use.
	RLock() error
	RUnlock() error
}

type Storage interface {
	Get(id string) Package
	Add(drv Derivation) Package
}

type Platform struct {
	Build  string
	Host   string
	Target string
}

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
