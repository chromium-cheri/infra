// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
)

// ReservedTag is a container image tag with a reserved name, e.g. canary, prod,
// etc. The behavior of a reserved tag is defined by the tag policies associated
// with it.
type ReservedTag struct {
	// Name is the name of the tag, e.g. "prod".
	Name string
	// Policies is the policies will apply to the tag.
	Policies []tagPolicy
	// Target is the string value of the tag which the reserved tag pointing to.
	// For example, a reserved tag "canary" pointing to the image
	// "drone:official-1", then the target will be "official-1".
	Target string
	// oldDigest is the old image digest of the tag pointing to. It's used to
	// check whether the tag is moved.
	OldDigest string
}

func (t ReservedTag) String() string {
	return t.Name
}

// IsLatestOfficial indicates if the current tag is "latest-official" or not.
func (t ReservedTag) IsLatestOfficial() bool {
	return t.Name == latestOfficial.Name
}

// applyPolicy applies all polices on this tag to the image list.
func (t *ReservedTag) applyPolicy(cfg *AppConfig, img *ImageList) error {
	for _, p := range t.Policies {
		if err := p.apply(cfg, img, t); err != nil {
			return fmt.Errorf("apply policy %q:%q: %s", img, t, err)
		}
	}
	return nil
}

// IsClean returns a boolean to indicates if the tag has no changes.
func (t *ReservedTag) IsClean(img *ImageList) bool {
	return t.OldDigest == img.TagToDigest[t.Target]
}

// IsRemoved indicates if the reserved tag is removed from an image list.
func (t *ReservedTag) IsRemoved() bool {
	return t.Target == ""
}

var (
	// latestOfficial is the built-in tag for all applications. It always
	// indicates the latest (i.e. youngest) official image.
	latestOfficial = ReservedTag{Name: "latest-official"}

	canary = ReservedTag{
		Name: "canary",
		Policies: []tagPolicy{
			&maxDistancePolicy{tagToFollow: latestOfficial, before: 0, after: 0},
		},
	}
	prod = ReservedTag{
		Name: "prod",
		Policies: []tagPolicy{
			&maxDistancePolicy{tagToFollow: canary, before: 0, after: 1},
		},
	}
)

// tagPolicy is the interface for all tag policies.
// A policy is the actions apply to the tag. One example is the max distance
// between a tag and another.

type tagPolicy interface {
	// apply applies the policies of a tag to a image list.
	apply(*AppConfig, *ImageList, *ReservedTag) error
}

// maxDistancePolicy defines a policy of the max distance of two tags.
// If the distance is bigger, the policy will move the tag towards the tag to
// follow until it meets the max distance requirement.
type maxDistancePolicy struct {
	tagToFollow ReservedTag
	before      int
	after       int
}

// apply implements the apply function of the tagPolicy interface.
func (m *maxDistancePolicy) apply(cfg *AppConfig, img *ImageList, t *ReservedTag) error {
	for {
		d, dir, err := cfg.Distance(img, t.Name, m.tagToFollow.Name)
		if err != nil {
			return fmt.Errorf("apply maxDistancePolicy to %q and %q: %s", t, m.tagToFollow, err)
		}
		if delta := d - int(m.after); delta > 0 && dir == towardsYoungest {
			if err := cfg.MoveTag(img, t, delta, towardsYoungest); err != nil {
				return fmt.Errorf("apply maxDistancePolicy to %q and %q: %s", t, m.tagToFollow, err)
			}
			continue
		}
		if delta := d - int(m.before); delta > 0 && dir == towardsOldest {
			if err := cfg.MoveTag(img, t, delta, towardsOldest); err != nil {
				return fmt.Errorf("apply maxDistancePolicy to %q and %q: %s", t, m.tagToFollow, err)
			}
			continue
		}
		break
	}
	return nil
}
