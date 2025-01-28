// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package parse

import (
	"fmt"
	"io"
	"strings"
)

// ParseNodeDump is a JSON-serializable representation of a ParseNode.
type ParseNodeDump struct {
	Type       string          `json:"type"`
	Value      string          `json:"value,omitempty"`
	Children   []ParseNodeDump `json:"child,omitempty"`
	BeginToken string          `json:"begin_token,omitempty"`
	End        *ParseNodeDump  `json:"end,omitempty"`
}

// RenderDump renders a ParseNodeDump as text, matching GN's output when
// running `gn format --dump_tree=text`.
func RenderDump(dump ParseNodeDump, w io.Writer) error {
	return renderDumpAsText(dump, w, 0)
}

func renderDumpAsText(dump ParseNodeDump, w io.Writer, indentLevel int) error {
	if dump.Type == "" {
		return fmt.Errorf("node does not have a type")
	}
	_, err := fmt.Fprintf(w, "%s%s", strings.Repeat(" ", indentLevel), dump.Type)
	if err != nil {
		return err
	}
	if dump.Value != "" {
		_, err = fmt.Fprintf(w, "(%s)", dump.Value)
		if err != nil {
			return err
		}
	}
	_, err = io.WriteString(w, "\n")
	if err != nil {
		return err
	}
	for _, childNode := range dump.Children {
		err := renderDumpAsText(childNode, w, indentLevel+1)
		if err != nil {
			return fmt.Errorf("failed to dump sub-node: %w", err)
		}
	}
	return nil
}

// Dump returns a JSON-serializable of this node.
func (n *BlockNode) Dump() ParseNodeDump {
	end := n.End.Dump()
	dump := ParseNodeDump{
		Type:       "BLOCK",
		BeginToken: n.BeginToken.Value(),
		End:        &end,
	}
	for _, c := range n.Statements {
		dump.Children = append(dump.Children, c.Dump())
	}
	return dump
}

// Dump returns a JSON-serializable of this node.
func (n *FunctionCallNode) Dump() ParseNodeDump {
	dump := ParseNodeDump{
		Type:  "FUNCTION",
		Value: n.Function.Value(),
		Children: []ParseNodeDump{
			n.Args.Dump(),
		},
	}
	if n.Block != nil {
		dump.Children = append(dump.Children, n.Block.Dump())
	}
	return dump
}

// Dump returns a JSON-serializable of this node.
func (n *IdentifierNode) Dump() ParseNodeDump {
	return ParseNodeDump{
		Type:  "IDENTIFIER",
		Value: n.Value.Value(),
	}
}

// Dump returns a JSON-serializable of this node.
func (n *ListNode) Dump() ParseNodeDump {
	end := n.End.Dump()
	dump := ParseNodeDump{
		Type:       "LIST",
		BeginToken: n.BeginToken.Value(),
		End:        &end,
	}
	for _, c := range n.Contents {
		dump.Children = append(dump.Children, c.Dump())
	}
	return dump
}

// Dump returns a JSON-serializable of this node.
func (n *LiteralNode) Dump() ParseNodeDump {
	return ParseNodeDump{
		Type:  "LITERAL",
		Value: n.Token.Value(),
	}
}

// Dump returns a JSON-serializable of this node.
func (n *UnaryOpNode) Dump() ParseNodeDump {
	return ParseNodeDump{
		Type:  "UNARY_OP",
		Value: n.Op.Value(),
		Children: []ParseNodeDump{
			n.Operand.Dump(),
		},
	}
}

// Dump returns a JSON-serializable of this node.
func (n *BlockCommentNode) Dump() ParseNodeDump {
	return ParseNodeDump{
		Type:  "BLOCK_COMMENT",
		Value: n.Comment.Value(),
	}
}

// Dump returns a JSON-serializable of this node.
func (n *EndNode) Dump() ParseNodeDump {
	return ParseNodeDump{
		Type:  "END",
		Value: n.Value.Value(),
	}
}
