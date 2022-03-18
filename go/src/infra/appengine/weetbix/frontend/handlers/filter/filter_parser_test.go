package filter

import "testing"

// const (
// 	kindComparator = "COMPARATOR"
// 	kindNegate     = "NEGATE"
// 	kindAnd        = "AND"
// 	kindOr         = "OR"
// 	kindDot        = "DOT"
// 	kindLParen     = "LPAREN"
// 	kindRParen     = "RPAREN"
// 	kindComma      = "COMMA"
// 	kindText       = "TEXT"
// 	kindString     = "STRING"
// 	kindEnd        = "END"
// )

func TestTokenKinds(t *testing.T) {
	tests := []struct {
		input string
		kind  string
		value string
	}{
		{input: "<= 10", kind: kindComparator, value: "<="},
		{input: "-file", kind: kindNegate, value: "-"},
		{input: "AND", kind: kindAnd, value: "AND"},
		{input: "OR", kind: kindOr, value: "OR"},
		{input: ".field", kind: kindDot, value: "."},
		{input: "(arg)", kind: kindLParen, value: "("},
		{input: ")", kind: kindRParen, value: ")"},
		{input: ", arg2)", kind: kindComma, value: ","},
		{input: "text", kind: kindText, value: "text"},
		{input: "\"string\"", kind: kindString, value: "\"string\""},
		{input: " ", kind: kindWhitespace, value: " "},
	}
	for _, test := range tests {
		t.Run(test.value, func(t *testing.T) {
			token, err := NewLexer(test.input).Next()
			if err != nil {
				t.Fatalf("Error when lexing: %v", err)
			}
			if token.kind != test.kind {
				t.Errorf("Wrong kind: got %s, want %s", token.kind, test.kind)
			}
			if token.value != test.value {
				t.Errorf("Wrong kind: got %s, want %s", token.value, test.value)
			}
		})
	}
}

func TestWhitespaceLexing(t *testing.T) {
	filter := "text \"string with whitespace\" (43 AND 44) OR 45 NOT function(arg1, arg2):hello -field1.field2: hello field < 36"
	tokens := []token{
		{kind: kindText, value: "text"},
		{kind: kindWhitespace, value: " "},
		{kind: kindString, value: "\"string with whitespace\""},
		{kind: kindWhitespace, value: " "},
		{kind: kindLParen, value: "("},
		{kind: kindText, value: "43"},
		{kind: kindWhitespace, value: " "},
		{kind: kindAnd, value: "AND"},
		{kind: kindWhitespace, value: " "},
		{kind: kindText, value: "44"},
		{kind: kindRParen, value: ")"},
		{kind: kindWhitespace, value: " "},
		{kind: kindOr, value: "OR"},
		{kind: kindWhitespace, value: " "},
		{kind: kindText, value: "45"},
		{kind: kindWhitespace, value: " "},
		{kind: kindNegate, value: "NOT"},
		{kind: kindWhitespace, value: " "},
		{kind: kindText, value: "function"},
		{kind: kindLParen, value: "("},
		{kind: kindText, value: "arg1"},
		{kind: kindComma, value: ","},
		{kind: kindWhitespace, value: " "},
		{kind: kindText, value: "arg2"},
		{kind: kindRParen, value: ")"},
		{kind: kindComparator, value: ":"},
		{kind: kindText, value: "hello"},
		{kind: kindWhitespace, value: " "},
		{kind: kindNegate, value: "-"},
		{kind: kindText, value: "field1"},
		{kind: kindDot, value: "."},
		{kind: kindText, value: "field2"},
		{kind: kindComparator, value: ":"},
		{kind: kindWhitespace, value: " "},
		{kind: kindText, value: "hello"},
		{kind: kindWhitespace, value: " "},
		{kind: kindText, value: "field"},
		{kind: kindWhitespace, value: " "},
		{kind: kindComparator, value: "<"},
		{kind: kindWhitespace, value: " "},
		{kind: kindText, value: "36"},
		{kind: kindEnd, value: ""},
		{kind: kindEnd, value: ""},
	}
	l := NewLexer(filter)
	for i, expected := range tokens {
		actual, err := l.Next()
		if err != nil {
			t.Fatalf("Error getting next token: %v", err)
		}
		if actual.kind != expected.kind {
			t.Errorf("wrong token kind for token %d: got %s, want %s", i, actual.kind, expected.kind)
		}
		if actual.value != expected.value {
			t.Errorf("wrong token value for token %d: got %s, want %s", i, actual.value, expected.value)
		}
	}
}

func TestFullParse(t *testing.T) {
	tests := []struct {
		input     string
		ast       string
		expectErr bool
	}{
		{input: "", ast: "filter{}"},
		{input: " ", ast: "filter{}"},
		{input: "simple", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"simple\"}}}}}}}}}}"},
		{input: " wsBefore", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"wsBefore\"}}}}}}}}}}"},
		{input: "wsAfter ", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"wsAfter\"}}}}}}}}}}"},
		{input: " wsAround ", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"wsAround\"}}}}}}}}}}"},
		{input: "\"string\"", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"string\"}}}}}}}}}}"},
		{input: " \"string\" ", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"string\"}}}}}}}}}}"},
		{input: "\"ws string\"", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"ws string\"}}}}}}}}}}"},
		{input: "-negated", ast: "filter{expression{sequence{factor{term{-simple{restriction{comparable{member{\"negated\"}}}}}}}}}}"},
		{input: " - negated ", ast: "filter{expression{sequence{factor{term{-simple{restriction{comparable{member{\"negated\"}}}}}}}}}}"},
		// This is a common case (lots of test names are separated by -).
		{input: "dash-separated-name", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"dash-separated-name\"}}}}}}}}}}"},
		{input: "term -negated-term", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"term\"}}}}}}},factor{term{-simple{restriction{comparable{member{\"negated-term\"}}}}}}}}}}"},
		{input: "NOT negated", ast: "filter{expression{sequence{factor{term{-simple{restriction{comparable{member{\"negated\"}}}}}}}}}}"},
		{input: " NOT negated ", ast: "filter{expression{sequence{factor{term{-simple{restriction{comparable{member{\"negated\"}}}}}}}}}}"},
		{input: " NOTnegated ", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"NOTnegated\"}}}}}}}}}}"},
		{input: "implicit and", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"implicit\"}}}}}}},factor{term{simple{restriction{comparable{member{\"and\"}}}}}}}}}}"},
		{input: " implicit and ", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"implicit\"}}}}}}},factor{term{simple{restriction{comparable{member{\"and\"}}}}}}}}}}"},
		{input: "explicit AND and", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"explicit\"}}}}}}}},sequence{factor{term{simple{restriction{comparable{member{\"and\"}}}}}}}}}}"},
		{input: " explicit AND and ", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"explicit\"}}}}}}}},sequence{factor{term{simple{restriction{comparable{member{\"and\"}}}}}}}}}}"},
		{input: " explicitANDand ", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"explicitANDand\"}}}}}}}}}}"},
		{input: "test OR or", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"test\"}}}}}},term{simple{restriction{comparable{member{\"or\"}}}}}}}}}}"},
		{input: " test OR or ", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"test\"}}}}}},term{simple{restriction{comparable{member{\"or\"}}}}}}}}}}"},
		{input: " testORor ", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"testORor\"}}}}}}}}}}"},
		{input: "implicit and AND explicit", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"implicit\"}}}}}}},factor{term{simple{restriction{comparable{member{\"and\"}}}}}}}},sequence{factor{term{simple{restriction{comparable{member{\"explicit\"}}}}}}}}}}"},
		{input: "implicit with OR term AND explicit OR term", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"implicit\"}}}}}}},factor{term{simple{restriction{comparable{member{\"with\"}}}}}},term{simple{restriction{comparable{member{\"term\"}}}}}}}},sequence{factor{term{simple{restriction{comparable{member{\"explicit\"}}}}}},term{simple{restriction{comparable{member{\"term\"}}}}}}}}}}"},
		{input: "(composite)", ast: "filter{expression{sequence{factor{term{simple{expression{sequence{factor{term{simple{restriction{comparable{member{\"composite\"}}}}}}}}}}}}}}}"},
		{input: " (composite) ", ast: "filter{expression{sequence{factor{term{simple{expression{sequence{factor{term{simple{restriction{comparable{member{\"composite\"}}}}}}}}}}}}}}}"},
		{input: "( composite )", ast: "filter{expression{sequence{factor{term{simple{expression{sequence{factor{term{simple{restriction{comparable{member{\"composite\"}}}}}}}}}}}}}}}"},
		{input: " ( composite ) ", ast: "filter{expression{sequence{factor{term{simple{expression{sequence{factor{term{simple{restriction{comparable{member{\"composite\"}}}}}}}}}}}}}}}"},
		{input: " ( composite multi) ", ast: "filter{expression{sequence{factor{term{simple{expression{sequence{factor{term{simple{restriction{comparable{member{\"composite\"}}}}}}},factor{term{simple{restriction{comparable{member{\"multi\"}}}}}}}}}}}}}}}"},
		{input: "value<21", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"value\"}}},\"<\",arg{comparable{member{\"21\"}}}}}}}}}}}"},
		{input: "value < 21", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"value\"}}},\"<\",arg{comparable{member{\"21\"}}}}}}}}}}}"},
		{input: " value < 21 ", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"value\"}}},\"<\",arg{comparable{member{\"21\"}}}}}}}}}}}"},
		{input: "value<=21", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"value\"}}},\"<=\",arg{comparable{member{\"21\"}}}}}}}}}}}"},
		{input: "value>21", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"value\"}}},\">\",arg{comparable{member{\"21\"}}}}}}}}}}}"},
		{input: "value>=21", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"value\"}}},\">=\",arg{comparable{member{\"21\"}}}}}}}}}}}"},
		{input: "value=21", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"value\"}}},\"=\",arg{comparable{member{\"21\"}}}}}}}}}}}"},
		{input: "value!=21", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"value\"}}},\"!=\",arg{comparable{member{\"21\"}}}}}}}}}}}"},
		{input: "value:21", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"value\"}}},\":\",arg{comparable{member{\"21\"}}}}}}}}}}}"},
		// Note: although this parses correctly as a "global" restriction, the implementation doesn't handle this type of restriction, so an error will be returned higher in the stack.
		{input: "member.field", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"member\", {\"field\"}}}}}}}}}}"},
		{input: "member. field", expectErr: true},
		{input: "member .field", expectErr: true},
		{input: "member . field", expectErr: true},
		{input: " member.field > 4 ", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"member\", {\"field\"}}},\">\",arg{comparable{member{\"4\"}}}}}}}}}}}"},
		{input: "composite (expression)", ast: "filter{expression{sequence{factor{term{simple{restriction{comparable{member{\"composite\"}}}}}}},factor{term{simple{expression{sequence{factor{term{simple{restriction{comparable{member{\"expression\"}}}}}}}}}}}}}}}"},
		// This should parse as a function, but is parsing as a composite expression (same as above).
		// {input: "function(expression)", ast: ""},
	}
	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			filter, err := Parse(test.input)
			if test.expectErr {
				if err == nil {
					t.Fatalf("expected error but no error produced from input: %q", test.input)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			ast := filter.String()
			if ast != test.ast {
				t.Errorf("incorrect AST parsed from input %q:\ngot %q\nwant %q", test.input, ast, test.ast)
			}
		})
	}
}
