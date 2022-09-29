package testing

import (
	"context"
	"fmt"
	"infra/libs/cipkg"
	"infra/libs/cipkg/utilities"
	"time"
)

type MockBuild struct {
	Packages []cipkg.Package
}

func NewMockBuild() *MockBuild {
	return &MockBuild{
		Packages: make([]cipkg.Package, 0),
	}
}

func (b *MockBuild) Build(p cipkg.Package) error {
	b.Packages = append(b.Packages, p)
	return nil
}
func (b *MockBuild) Reset() { b.Packages = b.Packages[:0] }

type MockStorage struct {
	pkgs map[string]cipkg.Package
}

func NewMockStorage() cipkg.Storage {
	return &MockStorage{
		pkgs: make(map[string]cipkg.Package),
	}
}

func (s *MockStorage) Get(id string) cipkg.Package { return s.pkgs[id] }
func (s *MockStorage) Add(drv cipkg.Derivation, metadata cipkg.PackageMetadata) cipkg.Package {
	pkg := &MockPackage{
		derivation: drv,
		metadata:   metadata,
		available:  false,
	}
	s.pkgs[drv.ID()] = pkg
	return pkg
}
func (s *MockStorage) Prune(ctx context.Context, ttl time.Duration, max int) {}

type MockPackage struct {
	derivation cipkg.Derivation
	metadata   cipkg.PackageMetadata
	available  bool
}

func (p *MockPackage) Derivation() cipkg.Derivation    { return p.derivation }
func (p *MockPackage) Metadata() cipkg.PackageMetadata { return p.metadata }
func (p *MockPackage) Directory() string {
	// This is not a valid directory, but can help us determine which package we
	// are using.
	plat := p.derivation.Platform
	if plat == "" {
		plat = utilities.NewPlatform("unknown", "unknown").String()
	}
	return fmt.Sprintf("%s@%s", p.derivation.Name, plat)
}
func (p *MockPackage) Build(f func(cipkg.Package) error) error {
	if err := f(p); err != nil {
		return err
	}
	p.available = true
	return nil
}
func (p *MockPackage) TryRemove() (ok bool, err error) {
	if !p.available {
		return false, nil
	}
	p.available = false
	return true, nil
}
func (p *MockPackage) Available() (ok bool, mtime time.Time) { return p.available, time.Time{} }
func (p *MockPackage) RLock() error                          { return nil }
func (p *MockPackage) RUnlock() error                        { return nil }
