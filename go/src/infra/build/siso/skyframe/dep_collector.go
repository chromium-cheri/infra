// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

type DepCollector struct {
	graph *SkyGraph
	deps  map[SkyKey]struct{}
}

func (dc *DepCollector) Execute(k SkyKey) SkyValue {
	dc.deps[k] = struct{}{}
	return dc.graph.Execute(k)
}

func (dc *DepCollector) ExecuteAsync(k SkyKey) <-chan SkyValue {
	dc.deps[k] = struct{}{}
	return dc.graph.ExecuteAsync(k)
}

func (dc *DepCollector) collect() map[SkyKey]struct{} {
	return dc.deps
}
