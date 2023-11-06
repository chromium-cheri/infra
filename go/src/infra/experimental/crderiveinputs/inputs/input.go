// Copyright 2023 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package inputs

import (
	"fmt"
	"infra/experimental/crderiveinputs/inputpb"
	"path"
	"strings"
)

func Unresolved(requested string) *inputpb.ResolvableString {
	return &inputpb.ResolvableString{
		Requested: requested,
	}
}

func Resolved(requested, resolved, source string) *inputpb.ResolvableString {
	return &inputpb.ResolvableString{
		Requested:        requested,
		Resolved:         resolved,
		ResolutionSource: source,
	}
}

func GetSource(s *inputpb.Manifest, path string) *inputpb.Source {
	if s.Sources == nil {
		s.Sources = map[string]*inputpb.Source{}
	}
	ret := s.Sources[path]
	if ret == nil {
		ret = &inputpb.Source{Path: path}
		s.Sources[path] = ret
	}
	return ret
}

func AddGitSource(s *inputpb.Source, URL string, version *inputpb.ResolvableString) {
	if s.Content != nil {
		panic(fmt.Sprintf("adding git repo to path with existing content: %q", s.Content))
	}

	s.Content = &inputpb.Source_Git{
		Git: &inputpb.GitCheckout{
			Repo:    URL,
			Version: version,
		},
	}
}

func AddCIPD(s *inputpb.Source, pkg, vers *inputpb.ResolvableString) {
	if s.Content == nil {
		s.Content = &inputpb.Source_Cipd{Cipd: &inputpb.CIPDPackages{}}
	}

	cipd, ok := s.Content.(*inputpb.Source_Cipd)
	if !ok {
		panic(fmt.Sprintf("adding cipd package to path with existing content: %q", s.Content))
	}

	cipd.Cipd.Packges = append(cipd.Cipd.Packges, &inputpb.CIPDPackage{
		Pkg:     pkg,
		Version: vers,
	})
}

func AddGCSFile(s *inputpb.Source, blob *inputpb.GCSBlob) {
	if s.Content != nil {
		panic(fmt.Sprintf("adding gcs file to path with existing content: %q", s.Content))
	}

	s.Content = &inputpb.Source_GcsFile{
		GcsFile: blob,
	}
}

func AddGCSArchive(s *inputpb.Source, blob *inputpb.GCSBlob, format inputpb.GCSArchive_Format) {
	if s.Content != nil {
		panic(fmt.Sprintf("adding gcs file to path with existing content: %q", s.Content))
	}

	s.Content = &inputpb.Source_GcsArchive{GcsArchive: &inputpb.GCSArchive{
		Archive: blob,
		Format:  format,
	}}
}

func NearestSource(manifest *inputpb.Manifest, originalPath string) (src *inputpb.Source, remainingPath string) {
	target := originalPath
	for target != "" && target != "." {
		if src := manifest.Sources[target]; src != nil {
			prefix := src.Path + "/"
			if !strings.HasPrefix(originalPath, prefix) {
				panic("impossible")
			}
			return src, originalPath[len(prefix):]
		}
		target = path.Dir(target)
	}
	return nil, ""
}
