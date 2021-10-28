// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/google"
	"github.com/google/go-containerregistry/pkg/v1/remote"
)

// gcrRepo is an implementation of ImageRepo interface for the repository hosted
// on 'gcr.io'.
type gcrRepo struct {
	name string
	auth authn.Authenticator
}

// list lists all tags of the repo.
func (g *gcrRepo) list(ctx context.Context) (*google.Tags, error) {
	repo, err := name.NewRepository(g.name)
	if err != nil {
		return nil, fmt.Errorf("list %q: %s", g.name, err)
	}
	t, err := google.List(repo, google.WithContext(ctx), google.WithAuth(g.auth))
	if err != nil {
		return nil, fmt.Errorf("list %q: %s", g.name, err)
	}
	return t, nil
}

// tag updates(add or move) the tag on the remote repo.
func (g *gcrRepo) tag(ctx context.Context, newTag, existingTag string) error {
	targetImg := fmt.Sprintf("%s:%s", g.name, existingTag)
	ref, err := name.ParseReference(targetImg)
	if err != nil {
		return fmt.Errorf("tag remote %q with %q: %s", targetImg, newTag, err)
	}
	desc, err := remote.Get(ref, remote.WithContext(ctx), remote.WithAuth(g.auth))
	if err != nil {
		return fmt.Errorf("tag remote %q with %q: %s", targetImg, newTag, err)
	}
	dst := desc.Ref.Context().Tag(newTag)
	if err := remote.Tag(dst, desc, remote.WithContext(ctx), remote.WithAuth(g.auth)); err != nil {
		return fmt.Errorf("tag remote %q with %q: %s", targetImg, newTag, err)
	}
	return nil
}

// untag remove the tag from the remote repo.
func (g *gcrRepo) untag(ctx context.Context, tag string) error {
	ref, err := name.ParseReference(fmt.Sprintf("%s:%s", g.name, tag))
	if err != nil {
		return fmt.Errorf("untag remote %q of %q: %s", g, tag, err)
	}
	if err := remote.Delete(ref, remote.WithContext(ctx), remote.WithAuth(g.auth)); err != nil {
		return fmt.Errorf("untag remote %q of %q: %s", g, tag, err)
	}
	return nil
}

func (g *gcrRepo) String() string {
	return g.name
}
