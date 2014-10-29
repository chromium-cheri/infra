// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package lineconfig

import (
	"flag"
	"fmt"
	"strings"
)

type LineConfig struct {
	Flags flag.FlagSet
}

func (lc *LineConfig) Parse(line string) error {
	lexerTokens := Lexer(line, ',').Split()

	for _, token := range lexerTokens {
		name, value := token.Split()
		if err := lc.Flags.Set(name, value); err != nil {
			return err
		}
	}

	return nil
}

func (lc *LineConfig) Usage() string {
	parts := []string{}
	lc.Flags.VisitAll(func(f *flag.Flag) {
		parts = append(parts, fmt.Sprintf("[,%s=<%s>]", f.Name, f.Name))
	})
	return strings.Join(parts, "")
}
