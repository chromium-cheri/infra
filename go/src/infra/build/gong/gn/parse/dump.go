// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package parse

import (
	"fmt"
	"strings"
)

type parseNodeDump struct {
	Type       string          `json:"type"`
	Value      string          `json:"value,omitempty"`
	Children   []parseNodeDump `json:"child,omitempty"`
	BeginToken string          `json:"begin_token,omitempty"`
	End        *parseNodeDump  `json:"end,omitempty"`
}

// RenderDumpAsText renders a ParseNode's dump format representation as text,
// matching GN's output when running `gn format --dump_tree=text`.
func RenderDumpAsText(dump parseNodeDump) (string, error) {
	return renderDumpAsText(dump, 0)
}

func renderDumpAsText(dump parseNodeDump, indentLevel int) (string, error) {
	if dump.Type == "" {
		return "", fmt.Errorf("node does not have a type")
	}
	var sb strings.Builder
	sb.WriteString(strings.Repeat(" ", indentLevel))
	sb.WriteString(dump.Type)
	if dump.Value != "" {
		sb.WriteString(fmt.Sprintf("(%s)", dump.Value))
	}
	sb.WriteString("\n")
	for _, childNode := range dump.Children {
		sub, err := renderDumpAsText(childNode, indentLevel+1)
		if err != nil {
			return "", fmt.Errorf("failed to serialize sub-node: %w", err)
		}
		sb.WriteString(sub)
	}
	return sb.String(), nil
}

// Dump returns a JSON-serializable of this node.
func (n *BlockNode) Dump() parseNodeDump {
	end := n.End.Dump()
	dump := parseNodeDump{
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
func (n *FunctionCallNode) Dump() parseNodeDump {
	dump := parseNodeDump{
		Type:  "FUNCTION",
		Value: n.Function.Value(),
		Children: []parseNodeDump{
			n.Args.Dump(),
		},
	}
	if n.Block != nil {
		dump.Children = append(dump.Children, n.Block.Dump())
	}
	return dump
}

// Dump returns a JSON-serializable of this node.
func (n *IdentifierNode) Dump() parseNodeDump {
	return parseNodeDump{
		Type:  "IDENTIFIER",
		Value: n.Value.Value(),
	}
}

// Dump returns a JSON-serializable of this node.
func (n *ListNode) Dump() parseNodeDump {
	end := n.End.Dump()
	dump := parseNodeDump{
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
func (n *LiteralNode) Dump() parseNodeDump {
	return parseNodeDump{
		Type:  "LITERAL",
		Value: n.Token.Value(),
	}
}

// Dump returns a JSON-serializable of this node.
func (n *UnaryOpNode) Dump() parseNodeDump {
	return parseNodeDump{
		Type:  "UNARY_OP",
		Value: n.Op.Value(),
		Children: []parseNodeDump{
			n.Operand.Dump(),
		},
	}
}

// Dump returns a JSON-serializable of this node.
func (n *BlockCommentNode) Dump() parseNodeDump {
	return parseNodeDump{
		Type:  "BLOCK_COMMENT",
		Value: n.Comment.Value(),
	}
}

// Dump returns a JSON-serializable of this node.
func (n *EndNode) Dump() parseNodeDump {
	return parseNodeDump{
		Type:  "END",
		Value: n.Value.Value(),
	}
}
