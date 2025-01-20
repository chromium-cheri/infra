// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package parse

import "infra/build/gong/gn/syntax"

// ParseNode is a node in the AST.
type ParseNode interface {
	GetRange() syntax.LocationRange
}

type BlockNodeResultMode int

const (
	ReturnsScope BlockNodeResultMode = iota
	DiscardsResult
)

type BlockNode struct {
	ResultMode BlockNodeResultMode
	BeginToken syntax.Token
	End        EndNode
	Statements []ParseNode
}

func (n BlockNode) GetRange() syntax.LocationRange {
	return syntax.LocationRange{}
}

// EndNode is used as the end_ object for lists and blocks (rather than
// just the end ']', '}', or ')' syntax.Token). This is so that during formatting
// traversal there is a node that appears at the end of the block to which
// comments can be attached.
type EndNode struct {
	Value syntax.Token
}
