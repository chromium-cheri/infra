// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package spec

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"infra/libs/cipkg"
	"infra/libs/cipkg/builtins"
	"infra/libs/cipkg/utilities"
	"infra/tools/pkgbuild/pkg/stdenv"

	"go.chromium.org/luci/cipd/client/cipd/platform"
	"google.golang.org/protobuf/proto"
)

// TODO(fancl): Use all:from_spec/build-support after go 1.18.
//go:embed from_spec/*
var fromSpecSupport embed.FS

// Load 3pp Spec and convert it into a stdenv generator.
type SpecLoader struct {
	packagePrefix     string
	sourceCachePrefix string

	embedSupportFilesDerivation cipkg.Generator

	uris  map[string]string
	specs map[string]*PackageDef
	pkgs  map[string]*stdenv.Generator
}

type SpecLoaderConfig struct {
	PackagePrefix     string
	SourceCachePrefix string
}

func DefaultSpecLoaderConfig() *SpecLoaderConfig {
	return &SpecLoaderConfig{
		PackagePrefix:     "",
		SourceCachePrefix: "sources",
	}
}

func NewSpecLoader(dir fs.FS, cfg *SpecLoaderConfig) (*SpecLoader, error) {
	if cfg == nil {
		cfg = DefaultSpecLoaderConfig()
	}

	// Copy embedded files
	fromSpecFS, err := fs.Sub(fromSpecSupport, "from_spec")
	if err != nil {
		return nil, err
	}
	embedSupportFilesDerivation := &builtins.CopyFiles{
		Name:  "from_spec_support",
		Files: fromSpecFS,
	}

	defs, err := FindPackageDefs(dir)
	if err != nil {
		return nil, err
	}

	uris := make(map[string]string)
	specs := make(map[string]*PackageDef)
	for _, def := range defs {
		uri := def.URI()
		uris[def.RawName] = uri
		specs[uri] = def
	}

	return &SpecLoader{
		packagePrefix:     cfg.PackagePrefix,
		sourceCachePrefix: cfg.SourceCachePrefix,

		embedSupportFilesDerivation: embedSupportFilesDerivation,

		uris:  uris,
		specs: specs,
		pkgs:  make(map[string]*stdenv.Generator),
	}, nil
}

// List all loaded specs' names by alphabetical order.
func (l *SpecLoader) ListAllByName() (names []string) {
	for name := range l.uris {
		names = append(names, name)
	}
	sort.Strings(names)
	return
}

// FromSpecByName convert the 3pp spec to stdenv generator by name.
// See also: FromSpecByURI
func (l *SpecLoader) FromSpecByName(name, host string) (*stdenv.Generator, error) {
	uri, ok := l.uris[name]
	if !ok {
		return nil, fmt.Errorf("package spec not available by name: %s", name)
	}
	return l.FromSpecByURI(uri, host)
}

// FromSpecByURI convert the 3pp spec to stdenv generator by URI.
// Ideally we should use the Host Platform in BuildContext during the
// generation. But it's much easier to construct the Spec.Create before
// generate and call SpecLoader.FromSpec recursively for dependencies.
func (l *SpecLoader) FromSpecByURI(uri, host string) (*stdenv.Generator, error) {
	pkgCacheKey := fmt.Sprintf("%s@%s", uri, host)
	if g, ok := l.pkgs[pkgCacheKey]; ok {
		if g == nil {
			return nil, fmt.Errorf("circular dependency detected: %s", pkgCacheKey)
		}
		return g, nil
	}

	// Mark the package visited to prevent circular dependency.
	// Remove the mark if we end up with not updating the result.
	l.pkgs[pkgCacheKey] = nil
	defer func() {
		if l.pkgs[pkgCacheKey] == nil {
			delete(l.pkgs, pkgCacheKey)
		}
	}()

	def := l.specs[uri]
	if def == nil {
		return nil, fmt.Errorf("package spec not available by uri: %s", uri)
	}

	// Copy files for building from spec
	defDerivation := &builtins.CopyFiles{
		Name:  fmt.Sprintf("%s_from_spec_def", def.Name()),
		Files: def.Dir,
	}

	// Parse create spec for host
	create, err := newCreateParser(host, def.Spec.GetCreate())
	if err != nil {
		return nil, err
	}
	if err := create.ParseSource(uri, l.packagePrefix, l.sourceCachePrefix); err != nil {
		return nil, err
	}
	if err := create.FindPatches(defDerivation); err != nil {
		return nil, err
	}
	if err := create.ParseBuilder(defDerivation); err != nil {
		return nil, err
	}
	if err := create.LoadDependencies(l); err != nil {
		return nil, err
	}

	g := &stdenv.Generator{
		Name:   def.Name(),
		Source: create.Source,
		Dependencies: append([]utilities.BaseDependency{
			{Type: cipkg.DepsBuildHost, Generator: defDerivation},
			{Type: cipkg.DepsBuildHost, Generator: l.embedSupportFilesDerivation},
		}, create.Dependencies...),
		Env: []string{
			fmt.Sprintf("patches=%s", strings.Join(create.Patches, string(os.PathListSeparator))),
			fmt.Sprintf("fromSpecInstall=%s", create.Installer),
			fmt.Sprintf("_3PP_PLATFORM=%s", host),
			fmt.Sprintf("_3PP_TOOL_PLATFORM=%s", platform.CurrentPlatform()),
		},
		CacheKey: def.UploadPath(l.packagePrefix, host),
		Version:  create.Version,
	}

	if strings.HasPrefix(host, "mac-") {
		// TODO(fancl): Set CROSS_TRIPLE and MACOSX_DEPLOYMENT_TARGET for Mac.
	}

	l.pkgs[pkgCacheKey] = g
	return g, nil
}

// A parser for Spec_Create spec. It converts the merged create section in the
// spec to information we need for constructing a stdenv generator.
type createParser struct {
	Source       stdenv.Source
	Version      string
	Patches      []string
	Installer    string
	Dependencies []utilities.BaseDependency

	host   string
	create *Spec_Create
}

// Merge create specs for the host platform. Return a parser with the merged
// spec.
func newCreateParser(host string, creates []*Spec_Create) (*createParser, error) {
	p := &createParser{
		host: host,
	}

	for _, c := range creates {
		if c.GetPlatformRe() != "" {
			matched, err := regexp.MatchString(c.GetPlatformRe(), host)
			if err != nil {
				return nil, err
			}
			if !matched {
				continue
			}
		}

		if p.create == nil {
			p.create = &Spec_Create{}
		}
		proto.Merge(p.create, c)
	}

	if p.create == nil || p.create.GetUnsupported() == true {
		return nil, fmt.Errorf("package not available on %s", host)
	}

	return p, nil
}

// Fetch the latest version and convert source section in create to source
// definition in stdenv. Versions are fetched during the parsing so the source
// definition can be deterministic.
// Source may be cached based on CacheKey.
func (p *createParser) ParseSource(name, packagePrefix, sourceCachePrefix string) error {
	source := p.create.GetSource()

	s, v, err := func() (stdenv.Source, string, error) {
		switch source.GetMethod().(type) {
		case *Spec_Create_Source_Git:
			s := source.GetGit()
			ref, err := resolveGitRef(s)
			if err != nil {
				return nil, "", fmt.Errorf("failed to resolve git ref: %w", err)
			}
			return &stdenv.SourceGit{
				URL: s.GetRepo(),
				Ref: ref.Commit,

				CacheKey: (&url.URL{
					Path: path.Join("infra/3pp", packagePrefix, sourceCachePrefix, "git", gitCachePath(s.GetRepo())),
					RawQuery: url.Values{
						"subdir": {"src"},
						"tag":    {fmt.Sprintf("2@%s", ref.Tag)},
					}.Encode(),
				}).String(),
			}, ref.Tag, nil
		case *Spec_Create_Source_Url:
			s := source.GetUrl()
			ext := s.GetExtension()
			if ext == "" {
				ext = ".tar.gz"
			}
			return &stdenv.SourceURL{
				URL:           s.GetDownloadUrl(),
				Filename:      fmt.Sprintf("raw_source_0%s", ext),
				HashAlgorithm: builtins.HashIgnore,

				CacheKey: (&url.URL{
					Path: path.Join("infra/3pp", packagePrefix, sourceCachePrefix, "url", name, p.host),
					RawQuery: url.Values{
						"tag": {fmt.Sprintf("2@%s", s.GetVersion())},
					}.Encode(),
				}).String(),
			}, s.GetVersion(), nil
		case *Spec_Create_Source_Cipd:
			// source.GetCipd()
		case *Spec_Create_Source_Script:
			// source.GetScript()
		}
		return nil, "", fmt.Errorf("unknown source type from spec")
	}()
	if err != nil {
		return err
	}

	if pv := p.create.GetSource().GetPatchVersion(); pv != "" {
		v = v + "." + pv
	}
	p.Version = v
	p.Source = s

	return nil
}

func (p *createParser) FindPatches(drv *builtins.CopyFiles) error {
	source := p.create.GetSource()

	prefix := fmt.Sprintf("{{.%s}}", drv.Name)
	for _, pdir := range source.GetPatchDir() {
		dir, err := fs.ReadDir(drv.Files, pdir)
		if err != nil {
			return err
		}

		for _, d := range dir {
			p.Patches = append(p.Patches, filepath.Join(prefix, pdir, d.Name()))
		}
	}

	return nil
}

func (p *createParser) ParseBuilder(drv *builtins.CopyFiles) error {
	build := p.create.GetBuild()

	installArgs := build.GetInstall()
	if len(installArgs) == 0 {
		installArgs = []string{"install.sh"}
	}
	installArgs[0] = filepath.Join(fmt.Sprintf("{{.%s}}", drv.Name), installArgs[0])

	installer, err := json.Marshal(installArgs)
	if err != nil {
		return err
	}
	p.Installer = string(installer)

	return nil
}

func (p *createParser) LoadDependencies(l *SpecLoader) error {
	build := p.create.GetBuild()

	fromSpecByURI := func(dep, host string) (cipkg.Generator, error) {
		// go117@1.17.10
		var uri, ver string
		ss := strings.SplitN(dep, "@", 2)
		uri = ss[0]
		if len(ss) == 2 {
			ver = ss[1]
		}

		g, err := l.FromSpecByURI(uri, host)
		if err != nil {
			return nil, err
		}
		if ver != "" && ver != g.Version {
			return nil, fmt.Errorf("dependency version mismatch: %s, require: %s, have: %s", dep, ver, g.Version)
		}

		return g, nil
	}

	buildPlat := platform.CurrentPlatform()
	for _, dep := range build.GetTool() {
		g, err := fromSpecByURI(dep, buildPlat)
		if err != nil {
			return err
		}
		p.Dependencies = append(p.Dependencies, utilities.BaseDependency{
			Type:      cipkg.DepsBuildHost,
			Generator: g,
		})
	}
	for _, dep := range build.GetDep() {
		g, err := fromSpecByURI(dep, p.host)
		if err != nil {
			return err
		}
		p.Dependencies = append(p.Dependencies, utilities.BaseDependency{
			Type:      cipkg.DepsHostTarget,
			Generator: g,
		})
	}

	return nil
}

// Convert CIPD platform to cipkg platform.
func ParseCIPDPlatform(plat string) (cipkg.Platform, error) {
	idx := strings.Index(plat, "-")
	if idx == -1 {
		return nil, fmt.Errorf("invalid cipd target platform: %s", plat)
	}
	os, arch := plat[:idx], plat[idx+1:]
	if os == "mac" {
		os = "darwin"
	}
	if arch == "armv6l" {
		arch = "arm"
	}
	return utilities.NewPlatform(os, arch), nil
}
