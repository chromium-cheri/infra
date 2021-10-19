// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
)

// tagPolicy is a policy will be applied to a reserved tag.
// A policy is the actions apply to the current tag according to the application
// config.
// One example is the max distance between current tag and another tag defined
// in the application config.
type tagPolicy func(cfg *AppConfig, currentTag *reservedTag) error

// reservedTag is a container tag with a reserved name, e.g. canary, prod, etc.
// The behavior of a reserved tag is defined by the tag policies associated with
// it.
type reservedTag struct {
	// Name is the name of the tag.
	Name string
	// Policies is the policies will apply to the current tag.
	Policies []tagPolicy
	// Target is the string value of the tag which the reserved tag pointing to.
	// For example, a reserved tag "canary" pointing to the image
	// "drone:official-1", then the target will be "official-1".
	Target    string
	OldDigest string
}

func (t reservedTag) String() string {
	return t.Name
}

type before int
type after int

var (
	// latestOfficial is the built-in tag for all applications. It always
	// indicates the latest (i.e. youngest) official image.
	latestOfficial = reservedTag{Name: "latest-official"}

	canary = reservedTag{
		Name: "canary",
		Policies: []tagPolicy{
			maxDistance(latestOfficial, before(0), after(0)),
		},
	}
	prod = reservedTag{
		Name: "prod",
		Policies: []tagPolicy{
			maxDistance(canary, before(0), after(1)),
		},
	}
)

// maxDistance defines a policy that the max distance (before and after) of one
// reserved tag and the other.
func maxDistance(t reservedTag, b before, a after) tagPolicy {
	f := func(appcfg *AppConfig, currentTag *reservedTag) error {
		for {
			d, dir, err := appcfg.Distance(currentTag.Name, t.Name)
			if err != nil {
				return fmt.Errorf("check distance of %q and %q: %s", currentTag, t, err)
			}
			if delta := d - int(a); delta > 0 && dir == towardsYoungest {
				if err := appcfg.MoveTag(currentTag, delta, towardsYoungest); err != nil {
					return fmt.Errorf("check distance of %q and %q: %s", currentTag, t, err)
				}
				continue
			}
			if delta := d - int(b); delta > 0 && dir == towardsOldest {
				if err := appcfg.MoveTag(currentTag, delta, towardsOldest); err != nil {
					return fmt.Errorf("check distance of %q and %q: %s", currentTag, t, err)
				}
				continue
			}
			break
		}
		return nil
	}
	return tagPolicy(f)
}
