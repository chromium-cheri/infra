// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package parse

import (
	"fmt"
	"infra/build/gong/gn/syntax"
)

type Parser struct {
	tokens []syntax.Token
}

func Parse(tokens []syntax.Token) (ParseNode, error) {
	p := Parser{tokens}
	return p.ParseFile()
}

func (p *Parser) ParseFile() (ParseNode, error) {
	file := BlockNode{
		ResultMode: DiscardsResult,
	}
	return nil, fmt.Errorf("ParseFile not implemented, file: %v", file)
}
