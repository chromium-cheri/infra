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
		{kind: kindString, value: "\"string with whitespace\""},
		{kind: kindLParen, value: "("},
		{kind: kindText, value: "43"},
		{kind: kindAnd, value: "AND"},
		{kind: kindText, value: "44"},
		{kind: kindRParen, value: ")"},
		{kind: kindOr, value: "OR"},
		{kind: kindText, value: "45"},
		{kind: kindNegate, value: "NOT "},
		{kind: kindText, value: "function"},
		{kind: kindLParen, value: "("},
		{kind: kindText, value: "arg1"},
		{kind: kindComma, value: ","},
		{kind: kindText, value: "arg2"},
		{kind: kindRParen, value: ")"},
		{kind: kindComparator, value: ":"},
		{kind: kindText, value: "hello"},
		{kind: kindNegate, value: "-"},
		{kind: kindText, value: "field1"},
		{kind: kindDot, value: "."},
		{kind: kindText, value: "field2"},
		{kind: kindComparator, value: ":"},
		{kind: kindText, value: "hello"},
		{kind: kindText, value: "field"},
		{kind: kindComparator, value: "<"},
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

// TODO(mwarton): test properly!
func TestFullParse(t *testing.T) {
	filter, err := Parse("-web_test:hello hello2 ns.func(\"yipee\")")
	if err != nil {
		t.Fatal(err)
	}
	t.Errorf("got filter: %v", filter)
}
