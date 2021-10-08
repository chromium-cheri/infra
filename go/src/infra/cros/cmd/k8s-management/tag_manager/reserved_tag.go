// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
)

// TagPolicy is a policy will be applied to a reserved tag.
type TagPolicy func(*AppConfig, *reservedTag) error

type reservedTag struct {
	name     string
	policies []TagPolicy
}

func (t *reservedTag) String() string {
	return t.name
}

type before int
type after int

var (
	// latestOfficial is the built-in tag for all applications. It always
	// indicates the latest (i.e. youngest) official image.
	latestOfficial = &reservedTag{name: "latest-official"}

	canary = &reservedTag{
		name: "canary",
		policies: []TagPolicy{
			MaxDistance(latestOfficial, before(0), after(0)),
		},
	}
	prod = &reservedTag{
		name: "prod",
		policies: []TagPolicy{
			MaxDistance(canary, before(0), after(1)),
		},
	}

	tagDefined = map[string]*reservedTag{
		canary.name: canary,
		prod.name:   prod,
	}
)

// MaxDistance defines a policy that the max distance (before and after) of one
// reserved tag and the other.
func MaxDistance(t *reservedTag, b before, a after) TagPolicy {
	f := func(appcfg *AppConfig, self *reservedTag) error {
		for {
			d, dir, err := appcfg.Distance(self.name, t.name)
			if err != nil {
				return fmt.Errorf("check distance of %q and %q: %s", self, t, err)
			}
			if delta := d - int(a); delta > 0 && dir == towardsYoungest {
				if err := appcfg.MoveTag(self, delta, towardsYoungest); err != nil {
					return fmt.Errorf("check distance of %q and %q: %s", self, t, err)
				}
				continue
			}
			if delta := d - int(b); delta > 0 && dir == towardsOldest {
				if err := appcfg.MoveTag(self, delta, towardsOldest); err != nil {
					return fmt.Errorf("check distance of %q and %q: %s", self, t, err)
				}
				continue
			}
			break
		}
		return nil
	}
	return TagPolicy(f)
}
