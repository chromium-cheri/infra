// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"strings"

	"github.com/google/go-containerregistry/pkg/v1/google"

	"infra/cros/cmd/k8s-management/tag_manager/internal/image"
)

// appConfig is the image config for a K8s application.
// appConfig provides a series operation to the reserved tags on level of
// official images. In other words, after initialization, all non-official
// images will be hide from the view of an appConfig. So moving a tag to one
// version away in the context of appConfig actually means moving to the next
// official version.
type appConfig struct {
	// officialTagRegex is a regex to check whether a tag is official or not.
	// '^' and '$' will be added to the regex automatically if the caller
	// doesn't specify it in order to match the official tag more strictly.
	officialTagRegex *regexp.Regexp
	// reservedTags is the list of reserved tags defined to the application.
	// The order of them matters that the tag being followed must be added
	// before all its follower, because we use the same order to check policies.
	// For example, tag 'prod' follows 'canary', so we must add 'canary' first
	// and then 'prod'.
	reservedTags []*reservedTag
}

// newAppConfig creates a new appConfig.
func newAppConfig(officialTagPattern string, tags ...*reservedTag) *appConfig {
	if !strings.HasPrefix(officialTagPattern, "^") {
		officialTagPattern = fmt.Sprintf("^%s", officialTagPattern)
	}
	if !strings.HasSuffix(officialTagPattern, "$") {
		officialTagPattern = fmt.Sprintf("%s$", officialTagPattern)
	}
	return &appConfig{
		officialTagRegex: regexp.MustCompile(officialTagPattern),
		// Add "latestOfficial" to the reserved tag list as it's a default tag.
		// It also must be the first one since it may be a dependency of other
		// tags.
		reservedTags: append([]*reservedTag{newLatestOfficial()}, tags...),
	}
}

// apply applies the app config to the repo.
func (a *appConfig) apply(ctx context.Context, repo ImageRepo) error {
	log.Printf("%q: Applying config", repo)
	t, err := repo.List(ctx)
	if err != nil {
		return fmt.Errorf("apply %q: %s", repo, err)
	}
	img := image.NewList(repo.Name(), t.Manifests)

	a.initReservedTags(img)
	if err := a.ensureOnOfficial(img); err != nil {
		return fmt.Errorf("apply %q: %s", repo, err)
	}
	if err := a.checkAndMoveTags(img); err != nil {
		return fmt.Errorf("apply %q: %s", repo, err)
	}
	if err := a.updateRemote(repo); err != nil {
		return fmt.Errorf("apply config to %q: %s", repo, err)
	}
	return nil
}

// updateRemote updates the reserved tags to remote repo.
func (a *appConfig) updateRemote(r ImageRepo) error {
	for _, t := range a.reservedTags {
		if err := t.updateRemote(r); err != nil {
			return fmt.Errorf("update %q on remote %q: %s", t, r, err)
		}
	}
	return nil
}

// initReservedTags initializes all reserved tags.
func (a *appConfig) initReservedTags(img *image.List) {
	for _, rt := range a.reservedTags {
		rt.setImageList(img)
	}
}

// ensureOnOfficial ensures all reserved tags are on an official image.
// If not, the tag will be moved to the oldest younger image.
// If the tag is not on any image yet (e.g. the first time we apply config to an
// image list) or the tag is "latest-official", it will be moved to the latest
// image as the initial position.
func (a *appConfig) ensureOnOfficial(img *image.List) error {
	for _, rt := range a.reservedTags {
		tn := rt.name
		if _, ok := img.Manifest(tn); !ok || rt.isLatestOfficial() {
			t, err := img.YoungestTag()
			if err != nil {
				return fmt.Errorf("ensure %q on official: %s", rt, err)
			}
			tn = t
		}
		ok, err := img.Traverse(tn, image.TowardsOldest, func(m *google.ManifestInfo) (bool, error) {
			if t, ok := a.findOfficialTag(m); ok {
				if err := rt.move(t); err != nil {
					return false, fmt.Errorf("ensure %q on official: %s", rt, err)
				}
				return true, nil
			}
			return false, nil
		})
		if err != nil {
			return fmt.Errorf("ensure %q on official: %s", rt, err)
		}
		if !ok {
			log.Printf("%q: No more official images available. Will remote %q", img, rt)
			if err := rt.remove(); err != nil {
				return fmt.Errorf("ensure %q on official: %s", rt, err)
			}
		}
	}
	return nil
}

// findOfficialTag find an official tag of given manifest if it has.
// There's no guarantee which one will be returned when the image has multiple
// tags matche the official tag pattern.
func (a *appConfig) findOfficialTag(m *google.ManifestInfo) (string, bool) {
	for _, t := range m.Tags {
		if a.officialTagRegex.Match([]byte(t)) {
			return t, true
		}
	}
	return "", false
}

// checkAndMoveTags checks all reserved tags according to the defined polices
// and move/remove them if necessary.
func (a *appConfig) checkAndMoveTags(img *image.List) error {
	for _, rt := range a.reservedTags {
		log.Printf("%q: Checking tag %q", img, rt)
		if rt.isRemoved() {
			log.Printf("%q: Skip %q due to no eligible images", img, rt)
			continue
		}
		if err := rt.applyPolicy(a); err != nil {
			return fmt.Errorf("apply policy to %q:%q: %s", rt, img, err)
		}
	}
	return nil
}

// moveTag moves a tag to 'versionCount' of official images older/younger away
// on the specified direction.
func (a *appConfig) moveTag(img *image.List, t *reservedTag, versionCount int, d image.Direction) error {
	ok, err := img.Traverse(t.name, d, func(m *google.ManifestInfo) (bool, error) {
		lastTag, ok := a.findOfficialTag(m)
		if !ok {
			return false, nil
		}
		versionCount--
		// The first element we traverse is the current image (instead of the
		// one next to it), so when we meet the target image, the 'versionCount'
		// is -1.
		if versionCount < 0 {
			if err := t.move(lastTag); err != nil {
				return false, fmt.Errorf("move tag %q of %q: %s", t, img, err)
			}
			return true, nil
		}
		return false, nil
	})
	if err != nil {
		return fmt.Errorf("move tag %q of %q: %s", t, img, err)
	}
	if !ok {
		if err := t.remove(); err != nil {
			return fmt.Errorf("move tag %q of %q: %s", t, img, err)
		}
		return nil
	}
	return nil
}

// distance returns the count of official images from one image specified to the
// other.
func (a *appConfig) distance(img *image.List, tagName1, tagName2 string) (int, image.Direction, error) {
	younger, err := img.Younger(tagName1, tagName2)
	if err != nil {
		return 0, image.TowardsOldest, fmt.Errorf("distance %q (%s<->%s): %s", img, tagName1, tagName2, err)
	}
	direction := image.TowardsYoungest
	if younger {
		direction = image.TowardsOldest
	}

	distance := 0
	ok, err := img.Traverse(tagName1, direction, func(m *google.ManifestInfo) (bool, error) {
		for _, t := range m.Tags {
			if t == tagName2 {
				return true, nil
			}
		}
		if _, ok := a.findOfficialTag(m); ok {
			distance++
		}
		return false, nil
	})
	if err != nil {
		return 0, image.TowardsOldest, fmt.Errorf("distance %q (%s<->%s): %s", img, tagName1, tagName2, err)
	}
	if !ok {
		return 0, image.TowardsOldest, fmt.Errorf("this shouldn't happen")
	}
	return distance, direction, nil
}
