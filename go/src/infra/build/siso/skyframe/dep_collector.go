// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

// DepCollector corresponds to a single SkyFunction call.
// It collects all SkyFunctions called by said SkyFunction to determine its dependencies.
type DepCollector struct {
	graph *CalculatingSkyGraph
	deps map[*skyNode]struct{}
}

func (dc *DepCollector) collect() []*skyNode {
	var deps []*skyNode
	for dep := range dc.deps {
		deps = append(deps, dep)
	}
	return deps
}
