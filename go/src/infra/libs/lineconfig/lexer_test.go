// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package lineconfig

import (
	. "github.com/smartystreets/goconvey/convey"
	"testing"
)

func TestLexer(t *testing.T) {
	Convey("Given a lexer with an empty value", t, func() {
		l := Lexer("", ':')

		Convey("The lexer should start in a finished state.", func() {
			So(l.Finished(), ShouldBeTrue)
		})

		Convey("The next token should be empty.", func() {

			So(l.NextToken(), ShouldEqual, Token(""))
		})

		Convey("Splitting should yield a zero-length token slice.", func() {
			So(l.Split(), ShouldResemble, []Token{})
		})
	})

	Convey(`Given a complex test string: a: b c:d":e:f":g:h\"i:j\":k`, t, func() {
		l := Lexer(`a: b c:d":e:f":g:h\"i:j\":k`, ':')

		Convey("Should yield the expected token set and be finished.", func() {
			expectedTokens := []Token{
				`a`,
				` b c`,
				`d:e:f`,
				`g`,
				`h"i`,
				`j"`,
				`k`,
			}
			for _, expected := range expectedTokens {
				So(l.NextToken(), ShouldEqual, expected)
			}

			So(l.Finished(), ShouldBeTrue)
			So(l.NextToken(), ShouldEqual, Token(""))
		})
	})

	Convey("Given a simple lexer string: a:b:c", t, func() {
		l := Lexer(`a:b:c`, ':')

		Convey("Split should yield three elements.", func() {
			So(l.Split(), ShouldResemble, []Token{"a", "b", "c"})
		})
	})
}
