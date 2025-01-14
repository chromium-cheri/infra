// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package syntax

import (
	"fmt"
	"os"

	"infra/build/gong/gn/fs"
)

type WhitespaceTransform int

// Tab (0x09), vertical tab (0x0B), and formfeed (0x0C) are illegal in GN files.
// Almost always these are errors. However, in the case of running the formatter
// it's nice to convert these to spaces when encountered so that the input can
// still be parsed and rewritten correctly by the formatter.
const (
	WhitespaceTransformMaintainOriginalInput WhitespaceTransform = iota
	WhitespaceTransformInvalidToSpace
)

type Tokenizer struct {
	tokens              []Token
	inputFile           fs.InputFile
	input               string
	err                 error
	whitespaceTransform WhitespaceTransform
	cur                 int // Byte offset into input buffer.
	lineNumber          int
	columnNumber        int
}

func Tokenize(inputFile fs.InputFile) ([]Token, error) {
	return TokenizeWithTransform(inputFile, WhitespaceTransformMaintainOriginalInput)
}

func TokenizeWithTransform(inputFile fs.InputFile, whitespaceTransform WhitespaceTransform) ([]Token, error) {
	tokenizer := Tokenizer{
		inputFile:           inputFile,
		input:               inputFile.Contents,
		whitespaceTransform: whitespaceTransform,
		lineNumber:          1,
		columnNumber:        1,
	}
	return tokenizer.Run(), tokenizer.err
}

func (s *Tokenizer) Run() []Token {
	for !s.done() {
		s.advanceToNextToken()
		if s.done() {
			break
		}
		location := s.getCurrentLocation()

		tokenType := s.classifyCurrent()
		if tokenType == TokenInvalid {
			s.err = s.getErrorForInvalidToken(location)
			break
		}

		s.tokens = append(s.tokens, Token{
			location:  location,
			tokenType: tokenType,
		})
	}
	return nil
}

func IsNewline(input string, offset int) bool {
	// We may need more logic here to handle different line ending styles.
	return input[offset] == '\n'
}

func (s *Tokenizer) advanceToNextToken() {
	for !s.atEnd() && s.isCurrentWhitespace() {
		s.advance()
	}
}

func ClassifyToken(nextChar byte, followingChar byte) TokenType {
	return TokenInvalid
}

func (s *Tokenizer) classifyCurrent() TokenType {
	nextChar := s.curChar()
	var followingChar byte
	if s.canIncrement() {
		followingChar = s.input[s.cur+1]
	}
	return ClassifyToken(nextChar, followingChar)
}

func (s *Tokenizer) isCurrentWhitespace() bool {
	c := s.input[s.cur]
	// Note that tab (0x09), vertical tab (0x0B), and formfeed (0x0C) are illegal.
	return c == 0x0A || c == 0x0D || c == 0x20 ||
		(s.whitespaceTransform == WhitespaceTransformInvalidToSpace &&
			(c == 0x09 || c == 0x0B || c == 0x0C))
}

func (s *Tokenizer) isCurrentNewline() bool {
	return IsNewline(s.input, s.cur)
}

func (s *Tokenizer) canIncrement() bool {
	return s.cur < len(s.input)-1
}

func (s *Tokenizer) advance() {
	fmt.Fprintf(os.Stderr, "hi from advance\n")
	if s.isCurrentNewline() {
		s.lineNumber++
		s.columnNumber = 1
	} else {
		s.columnNumber++
	}
	s.cur++
}

func (s *Tokenizer) getCurrentLocation() Location {
	return Location{
		&s.inputFile,
		s.lineNumber,
		s.columnNumber,
	}
}

func (s *Tokenizer) getErrorForInvalidToken(location Location) error {
	var help string
	if s.curChar() == ';' {
		// Semicolon.
		help = "Semicolons are not needed, delete this one."
	} else if s.curChar() == '\t' {
		// Tab.
		help = "You got a tab character in here. Tabs are evil. Convert to spaces."
	} else if s.curChar() == '/' && s.cur+1 < len(s.input) && (s.input[s.cur+1] == '/' || s.input[s.cur+1] == '*') {
		// Different types of comments.
		help = "Comments should start with # instead"
	} else if s.curChar() == '\'' {
		help = "Strings are delimited by \" characters, not apostrophes."
	} else {
		help = "I have no idea what this is."
	}

	// TODO: GN error struct?
	return fmt.Errorf("invalid token at %s:%d:%d: %s", location.file.Name.Value(), location.lineNumber, location.columnNumber, help)
}

func (s *Tokenizer) done() bool {
	return s.atEnd() || s.hasError()
}

func (s *Tokenizer) atEnd() bool {
	return s.cur == len(s.input)
}

func (s *Tokenizer) curChar() byte {
	return s.input[s.cur]
}

func (s *Tokenizer) hasError() bool {
	return s.err != nil
}
