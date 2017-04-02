// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"strings"
)

// FlagParserDef is the definition for a compiled FlagParser.
type FlagParserDef struct {
	OneArg       []string
	TwoArg       []string
	TwoArgEquals []string
}

// Compile compiles d into a FlagParser.
func (d FlagParserDef) Compile() FlagParser {
	// Compile our total flag set into a quick lookup map.
	fp := make(FlagParser, len(d.OneArg)+len(d.TwoArg)+len(d.TwoArgEquals))
	fp.registerFlags(d.OneArg, flagParserFlag{Size: 1, AllowEquals: false})
	fp.registerFlags(d.TwoArg, flagParserFlag{Size: 2, AllowEquals: false})
	fp.registerFlags(d.TwoArgEquals, flagParserFlag{Size: 2, AllowEquals: true})
	return fp
}

// flagParserFlag is a flag definition for FlagParser.
type flagParserFlag struct {
	Size        int
	AllowEquals bool
}

// FlagParser contains a compiled mapping of command-line flags and their
// handling details. It is used via Parse to split a set of command-line
// argument.
type FlagParser map[string]flagParserFlag

func (fp FlagParser) registerFlags(flags []string, fpf flagParserFlag) {
	for _, v := range flags {
		fp[v] = fpf
	}
}

// Parse parses a set of command-line arguments into recognized flags and an
// unrecognized remainder, extra.
func (fp FlagParser) Parse(args []string) (flags, extra []string) {
	pos := fp.findFirstNonFlag(args)
	flags, extra = args[:pos], args[pos:]
	return
}

func (fp FlagParser) findFirstNonFlag(args []string) int {
	// Iterate through args and classify.
	pos := 0
	for pos < len(args) {
		flag := args[pos]
		if !strings.HasPrefix(flag, "-") {
			// Not a flag. Everything is "extra".
			return pos
		}

		// If there is an "=" in the flag, then this is a joint two-argument flag.
		hasArg := false
		if idx := strings.IndexRune(flag, '='); idx > 0 {
			flag, hasArg = flag[:idx], true
		}
		fpf := fp[flag]

		// If this flag has an argument, but does not allow "=", then treat it as
		// an unrecognized flag.
		if hasArg && !fpf.AllowEquals {
			return pos
		}

		switch count := fpf.Size; count {
		case 0:
			// Unrecognized flag.
			return pos

		case 1:
			pos++

		case 2:
			if hasArg {
				count = 1
			}
			pos += count

		default:
			panic("don't support more than two arguments")
		}

		if pos > len(args) {
			// This can happen with a multi-part flag that is missing its additional
			// parts.
			return len(args)
		}
	}

	return pos
}
