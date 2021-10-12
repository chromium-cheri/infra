// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

// appYAMLData is the applications configuration data used by the tag manager to
// scan the images.
// The tags currently supported are 'canary' and 'prod'.
// If no tags specified, it indicates that the app uses the latest official
// image.
var appYAMLData = `
- repo: gcr.io/chromeos-drone-images/drone
  tag_pattern: ^\d{8}T\d{6}-chromeos-test$
  tags:
  - canary
  - prod
- repo: gcr.io/cros-lab-servers/k8s-metrics
  tag_pattern: ^\d{8}T\d{6}$
`
