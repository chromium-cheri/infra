// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"log"

	"infra/cros/cmd/k8s-management/tag_manager/internal/image"
)

// tagPolicy is the interface for all tag policies.
// A policy is the actions apply to a tag. One example is the max distance
// between a tag and another.
type tagPolicy interface {
	// apply applies the policy of a tag to an image list.
	apply(*image.OfficialList) error
	// tagToControl returns the name of controlled tag by the policy.
	// On tag policy has and only has one tag to control.
	tagToControl() string
}

// maxDistancePolicy defines a policy of the max distance of two tags.
// If the distance is further than the requirement, the policy will move the tag
// to control towards the tag to follow until it meets the max distance
// requirement.
type maxDistancePolicy struct {
	tagToCtrl   string
	tagToFollow string
	before      int
	after       int
}

func (p *maxDistancePolicy) String() string {
	return fmt.Sprintf("max distance (%q, %q)", p.tagToCtrl, p.tagToFollow)
}

func (p *maxDistancePolicy) apply(img *image.OfficialList) error {
	log.Printf("Applying %q", p)
	if aligned, err := img.Align(p.tagToCtrl); err != nil {
		return fmt.Errorf("apply %q: %s", p, err)
	} else if !aligned {
		log.Printf("%q: Abort %q: cannot align the controlled tag to an official image", img, p)
		return nil
	}
	for {
		d, dir, err := img.Distance(p.tagToCtrl, p.tagToFollow)
		if err != nil {
			return fmt.Errorf("apply %q: %s", p, err)
		}
		if steps := d - int(p.after); steps > 0 && dir == image.TowardsYoungest {
			if err := img.ShiftTag(p.tagToCtrl, steps, image.TowardsYoungest); err != nil {
				return fmt.Errorf("apply %q: %s", p, err)
			}
			continue
		}
		if steps := d - int(p.before); steps > 0 && dir == image.TowardsOldest {
			if err := img.ShiftTag(p.tagToCtrl, steps, image.TowardsOldest); err != nil {
				return fmt.Errorf("apply %q: %s", p, err)
			}
			continue
		}
		break
	}
	return nil
}

func (p *maxDistancePolicy) tagToControl() string { return p.tagToCtrl }

// latestPolicy is a tag policy that always pin the controlled tag to the
// youngest image of the list to be applied.
type latestPolicy struct {
	tag string
}

func (p *latestPolicy) String() string {
	return fmt.Sprintf("latest policy (%q)", p.tag)
}

func (p *latestPolicy) apply(img *image.OfficialList) error {
	target, ok := img.YoungestTag()
	if !ok {
		log.Printf("%q: apply %q: No youngest tag found", img, p)
		return nil
	}
	if err := img.PutTag(p.tagToControl(), target); err != nil {
		return fmt.Errorf("apply %q: %s", p, err)
	}
	return nil
}

func (p *latestPolicy) tagToControl() string { return p.tag }
