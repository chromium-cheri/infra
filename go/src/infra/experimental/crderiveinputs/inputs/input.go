// Copyright 2023 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package inputs

import (
	"fmt"
	"infra/experimental/crderiveinputs/inputpb"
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

func Sources(s *inputpb.Manifest, path string) *inputpb.Sources {
	if s.Sources == nil {
		s.Sources = map[string]*inputpb.Sources{}
	}
	ret := s.Sources[path]
	if ret == nil {
		ret = &inputpb.Sources{Path: path}
		s.Sources[path] = ret
	}
	return ret
}

func AddGitSource(s *inputpb.Sources, URL string, version *inputpb.ResolvableString) {
	if s.Git != nil {
		panic(fmt.Sprintf("adding git repo to path with git repo: %q", s.Path))
	}
	s.Git = &inputpb.GitCheckout{
		Repo:    URL,
		Version: version,
	}
}

func AddCIPD(s *inputpb.Sources, pkg, vers *inputpb.ResolvableString) {
	s.Cipd = append(s.Cipd, &inputpb.CIPDPackage{
		Pkg:     pkg,
		Version: vers,
	})
}
