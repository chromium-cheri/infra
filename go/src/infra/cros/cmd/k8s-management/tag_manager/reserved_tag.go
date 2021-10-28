// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"log"
	"time"
)

// reservedTag is a container image tag with a reserved name, e.g. canary, prod,
// etc. The behavior of a reserved tag is defined by the tag policies associated
// with it.
type reservedTag struct {
	// name is the name of the tag, e.g. "prod".
	name string
	// policies is the policies will apply to the tag.
	policies []tagPolicy
	// target is the string value of the tag which the reserved tag pointing to.
	// For example, a reserved tag "canary" pointing to the image
	// "drone:official-1", then the target will be "official-1".
	target string
	// oldDigest is the old image digest of the tag pointing to. It's used to
	// check whether the tag is moved.
	oldDigest string
	// images is the images the reserved tag associating with.
	images *imageList
}

func (t reservedTag) String() string {
	return t.name
}

// IsLatestOfficial indicates if the current tag is "latest-official" or not.
func (t reservedTag) isLatestOfficial() bool {
	return t.name == latestOfficial.name
}

// applyPolicy applies all polices on this tag to the image list.
func (t *reservedTag) applyPolicy(cfg *appConfig) error {
	for _, p := range t.policies {
		if err := p.apply(cfg, t); err != nil {
			return fmt.Errorf("apply policy %q:%q: %s", t.images, t, err)
		}
	}
	return nil
}

func (t *reservedTag) setImageList(img *imageList) {
	t.images = img
	t.oldDigest = img.tagToDigest[t.name]
}

// move moves the reserved tag in the image list.
func (t *reservedTag) move(target string) error {
	t.target = target
	if err := t.images.moveTag(t.name, target); err != nil {
		return fmt.Errorf("move tag %q->%q: %s", t, target, err)
	}
	log.Printf("%q: Tag moved locally: %q->%q", t.images, t, target)
	return nil
}

// remove removes the reserved tag from the image list.
func (t *reservedTag) remove() error {
	t.target = ""
	if err := t.images.deleteTag(t.name); err != nil {
		return fmt.Errorf("remove tag %q: %s", t, err)
	}
	log.Printf("%q: Tag removed locally %q", t.images, t)
	return nil
}

// updateRemote updates the reserved tag on the remote image repo side.
func (t *reservedTag) updateRemote(remote *gcrRepo) error {
	if t.isClean() {
		log.Printf("%q: Skip updating %q:%q (no changes)", t.images, t, t.target)
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if t.isRemoved() {
		if err := remote.untag(ctx, t.String()); err != nil {
			return fmt.Errorf("update remote tag %q: %s", t, err)
		}
		log.Printf("%q: Remote untagged %q", t.images, t)
	} else {
		if err := remote.tag(ctx, t.String(), t.target); err != nil {
			return fmt.Errorf("update remote tag %q: %s", t, err)
		}
		log.Printf("%q: Remote tagged %q->%q", t.images, t, t.target)
	}
	return nil
}

// isClean returns a boolean to indicates if the tag is unchanged.
func (t *reservedTag) isClean() bool {
	return t.oldDigest == t.images.tagToDigest[t.target]
}

// isRemoved indicates if the reserved tag is removed from an image list.
func (t *reservedTag) isRemoved() bool {
	return t.target == ""
}

var (
	// latestOfficial is the built-in tag for all applications. It always
	// indicates the latest (i.e. youngest) official image.
	latestOfficial = reservedTag{name: "latest-official"}

	canary = reservedTag{
		name: "canary",
		policies: []tagPolicy{
			&maxDistancePolicy{tagToFollow: latestOfficial, before: 0, after: 0},
		},
	}
	prod = reservedTag{
		name: "prod",
		policies: []tagPolicy{
			&maxDistancePolicy{tagToFollow: canary, before: 0, after: 1},
		},
	}
)

// tagPolicy is the interface for all tag policies.
// A policy is the actions apply to the tag. One example is the max distance
// between a tag and another.
type tagPolicy interface {
	// apply applies the policies of a tag to a image list.
	apply(*appConfig, *reservedTag) error
}

// maxDistancePolicy defines a policy of the max distance of two tags.
// If the distance is bigger, the policy will move the tag towards the tag to
// follow until it meets the max distance requirement.
type maxDistancePolicy struct {
	tagToFollow reservedTag
	before      int
	after       int
}

// apply implements the apply function of the tagPolicy interface.
func (m *maxDistancePolicy) apply(cfg *appConfig, t *reservedTag) error {
	for {
		d, dir, err := cfg.distance(t.images, t.name, m.tagToFollow.name)
		if err != nil {
			return fmt.Errorf("apply maxDistancePolicy to %q and %q: %s", t, m.tagToFollow, err)
		}
		if delta := d - int(m.after); delta > 0 && dir == towardsYoungest {
			if err := cfg.moveTag(t.images, t, delta, towardsYoungest); err != nil {
				return fmt.Errorf("apply maxDistancePolicy to %q and %q: %s", t, m.tagToFollow, err)
			}
			continue
		}
		if delta := d - int(m.before); delta > 0 && dir == towardsOldest {
			if err := cfg.moveTag(t.images, t, delta, towardsOldest); err != nil {
				return fmt.Errorf("apply maxDistancePolicy to %q and %q: %s", t, m.tagToFollow, err)
			}
			continue
		}
		break
	}
	return nil
}
