// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:generate go install infra/cmd/bqexport
//go:generate bqexport -name LegacyCompletedBuild -out ../../../tools/bqschemaupdater/rawevents/legacy_build_completed.json

// Package buildevent defines a BigQuery schema to use for representing Infra
// build events.
package buildevent
