// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package coverage

// METRIC_DETAILS provides a brief overview of each of the
// following metrics.
// Note that METRIC_DETAILS being a map cannot be declared as
// a const but is here because the description isn't supposed to
// be changed in code.
var METRIC_DETAILS = map[string]string{
	"line": `Line coverage is the percentage of code lines which have been executed at least once. 
		Only executable lines within function bodies are considered to be code lines.`,
	"function": `Function coverage is the percentage of functions which have been 
		executed at least once. A function is considered to be executed if 
		any of its instantiations are executed.`,
	"region": `Region coverage is the percentage of code regions which have been 
		executed at least once. A code region may span multiple lines (e.g in 
		a large function body with no control flow). However, it's also 
		possible for a single line to contain multiple code regions (e.g in 
		'return x || y &amp;&amp; z').`,
	"branch": `Branch coverage is the percentage of branches from each decision 
		point is executed at least once.`,
	"instruction": `Java instruction coverage is the percentage of the Java byte code 
		instructions which have been executed at least once.`,
}
