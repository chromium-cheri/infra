package filter

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const (
	kindComparator = "COMPARATOR"
	kindNegate     = "NEGATE"
	kindAnd        = "AND"
	kindOr         = "OR"
	kindDot        = "DOT"
	kindLParen     = "LPAREN"
	kindRParen     = "RPAREN"
	kindComma      = "COMMA"
	kindText       = "TEXT"
	kindString     = "STRING"
	kindEnd        = "END"
)

// lexerRegexp has one group for each kind of token that can be lexed, in the order of the kind consts above.
var lexerRegexp = regexp.MustCompile(`(<=|>=|!=|<|>|=|\:)|(NOT\s|-)|(AND)|(OR)|(\.)|(\()|(\))|(,)|([^\s"\.,<>=!:\-\(\)]+)|("(?:[^"\\]|\\.)*")`)

type token struct {
	kind  string
	value string
}

type lexer struct {
	input string
	next  *token
}

func NewLexer(input string) *lexer {
	return &lexer{input: input}
}

func (l *lexer) Peek() (*token, error) {
	if l.next == nil {
		var err error
		l.next, err = l.Next()
		if err != nil {
			return nil, err
		}
	}
	return l.next, nil
}

func (l *lexer) Next() (*token, error) {
	if l.next != nil {
		next := l.next
		l.next = nil
		return next, nil
	}
	l.next = nil
	l.input = strings.TrimLeft(l.input, " \t\r\n")
	if l.input == "" {
		return &token{kind: kindEnd}, nil
	}
	matches := lexerRegexp.FindStringSubmatch(l.input)
	if matches == nil {
		return nil, fmt.Errorf("error: unable to lex token from %q", l.input)
	}
	l.input = strings.TrimPrefix(l.input, matches[0])
	if matches[1] != "" {
		return &token{kind: kindComparator, value: matches[1]}, nil
	}
	if matches[2] != "" {
		return &token{kind: kindNegate, value: matches[2]}, nil
	}
	if matches[3] != "" {
		return &token{kind: kindAnd, value: matches[3]}, nil
	}
	if matches[4] != "" {
		return &token{kind: kindOr, value: matches[4]}, nil
	}
	if matches[5] != "" {
		return &token{kind: kindDot, value: matches[5]}, nil
	}
	if matches[6] != "" {
		return &token{kind: kindLParen, value: matches[6]}, nil
	}
	if matches[7] != "" {
		return &token{kind: kindRParen, value: matches[7]}, nil
	}
	if matches[8] != "" {
		return &token{kind: kindComma, value: matches[8]}, nil
	}
	if matches[9] != "" {
		return &token{kind: kindText, value: matches[9]}, nil
	}
	if matches[10] != "" {
		return &token{kind: kindString, value: matches[10]}, nil
	}
	return nil, fmt.Errorf("error: unhandled lexer regexp match %q", matches[0])
}

// AST Nodes.  These are based on the EBNF at https://google.aip.dev/assets/misc/ebnf-filtering.txt

// Filter, possibly empty
type Filter struct {
	Expression *Expression
}

func (v *Filter) String() string {
	var s strings.Builder
	s.WriteString("Filter{")
	if v.Expression == nil {
		s.WriteString("nil")
	} else {
		s.WriteString(v.Expression.String())
	}
	s.WriteString("}")
	return s.String()
}

// Expressions may either be a conjunction (AND) of sequences or a simple
// sequence.
//
// Note, the AND is case-sensitive.
//
// Example: `a b AND c AND d`
//
// The expression `(a b) AND c AND d` is equivalent to the example.
type Expression struct {
	// Sequences are always joined by an AND operator
	Sequences []*Sequence
}

func (v *Expression) String() string {
	var s strings.Builder
	s.WriteString("Expression{")
	for i, c := range v.Sequences {
		if i > 0 {
			s.WriteString(", ")
		}
		if c == nil {
			s.WriteString("nil")
		} else {
			s.WriteString("&")
			s.WriteString(c.String())
		}
	}
	s.WriteString("}")
	return s.String()
}

// Sequence is composed of one or more whitespace (WS) separated factors.
//
// A sequence expresses a logical relationship between 'factors' where
// the ranking of a filter result may be scored according to the number
// factors that match and other such criteria as the proximity of factors
// to each other within a document.
//
// When filters are used with exact match semantics rather than fuzzy
// match semantics, a sequence is equivalent to AND.
//
// Example: `New York Giants OR Yankees`
//
// The expression `New York (Giants OR Yankees)` is equivalent to the
// example.
type Sequence struct {
	// Factors are always joined by an (implicit) AND operator
	Factors []*Factor
}

func (v *Sequence) String() string {
	var s strings.Builder
	s.WriteString("Sequence{")
	for i, c := range v.Factors {
		if i > 0 {
			s.WriteString(", ")
		}
		if c == nil {
			s.WriteString("nil")
		} else {
			s.WriteString("&")
			s.WriteString(c.String())
		}
	}
	s.WriteString("}")
	return s.String()
}

// Factors may either be a disjunction (OR) of terms or a simple term.
//
// Note, the OR is case-sensitive.
//
// Example: `a < 10 OR a >= 100`
type Factor struct {
	// Terms are always joined by an OR operator
	Terms []*Term
}

func (v *Factor) String() string {
	var s strings.Builder
	s.WriteString("Factor{")
	for i, c := range v.Terms {
		if i > 0 {
			s.WriteString(", ")
		}
		if c == nil {
			s.WriteString("nil")
		} else {
			s.WriteString("&")
			s.WriteString(c.String())
		}
	}
	s.WriteString("}")
	return s.String()
}

// Terms may either be unary or simple expressions.
//
// Unary expressions negate the simple expression, either mathematically `-`
// or logically `NOT`. The negation styles may be used interchangeably.
//
// Note, the `NOT` is case-sensitive and must be followed by at least one
// whitespace (WS).
//
// Examples:
// * logical not     : `NOT (a OR b)`
// * alternative not : `-file:".java"`
// * negation        : `-30`
type Term struct {
	Negated bool
	Simple  *Simple
}

func (v *Term) String() string {
	var s strings.Builder
	s.WriteString(fmt.Sprintf("Term{%v, ", v.Negated))
	if v.Simple == nil {
		s.WriteString("nil")
	} else {
		s.WriteString("&")
		s.WriteString(v.Simple.String())
	}
	s.WriteString("}")
	return s.String()
}

// Simple expressions may either be a restriction or a nested (composite)
// expression.
type Simple struct {
	Restriction *Restriction
	// Composite is a parenthesized expression, commonly used to group
	// terms or clarify operator precedence.
	//
	// Example: `(msg.endsWith('world') AND retries < 10)`
	Composite *Expression
}

func (v *Simple) String() string {
	var s strings.Builder
	s.WriteString("Simple{")
	if v.Restriction == nil {
		s.WriteString("nil")
	} else {
		s.WriteString("&")
		s.WriteString(v.Restriction.String())
	}
	s.WriteString(", ")
	if v.Composite == nil {
		s.WriteString("nil")
	} else {
		s.WriteString("&")
		s.WriteString(v.Composite.String())
	}
	s.WriteString("}")
	return s.String()
}

// Restrictions express a relationship between a comparable value and a
// single argument. When the restriction only specifies a comparable
// without an operator, this is a global restriction.
//
// Note, restrictions are not whitespace sensitive.
//
// Examples:
// * equality         : `package=com.google`
// * inequality       : `msg != 'hello'`
// * greater than     : `1 > 0`
// * greater or equal : `2.5 >= 2.4`
// * less than        : `yesterday < request.time`
// * less or equal    : `experiment.rollout <= cohort(request.user)`
// * has              : `map:key`
// * global           : `prod`
//
// In addition to the global, equality, and ordering operators, filters
// also support the has (`:`) operator. The has operator is unique in
// that it can test for presence or value based on the proto3 type of
// the `comparable` value. The has operator is useful for validating the
// structure and contents of complex values.
type Restriction struct {
	Comparable *Comparable
	// Comparators supported by list filters: <=, <. >=, >, !=, =, :
	Comparator string
	Arg        *Arg
}

func (v *Restriction) String() string {
	var s strings.Builder
	s.WriteString("Restriction{")
	if v.Comparable == nil {
		s.WriteString("nil")
	} else {
		s.WriteString("&")
		s.WriteString(v.Comparable.String())
	}
	s.WriteString(", ")
	s.WriteString(strconv.Quote(v.Comparator))
	s.WriteString(", ")
	if v.Arg == nil {
		s.WriteString("nil")
	} else {
		s.WriteString("&")
		s.WriteString(v.Arg.String())
	}
	s.WriteString("}")
	return s.String()
}

type Arg struct {
	Comparable *Comparable
	// Composite is a parenthesized expression, commonly used to group
	// terms or clarify operator precedence.
	//
	// Example: `(msg.endsWith('world') AND retries < 10)`
	Composite *Expression
}

func (v *Arg) String() string {
	var s strings.Builder
	s.WriteString("Arg{")
	if v.Comparable == nil {
		s.WriteString("nil")
	} else {
		s.WriteString("&")
		s.WriteString(v.Comparable.String())
	}
	s.WriteString(", ")
	if v.Composite == nil {
		s.WriteString("nil")
	} else {
		s.WriteString("&")
		s.WriteString(v.Composite.String())
	}
	s.WriteString("}")
	return s.String()
}

// Comparable may either be a member or function.
type Comparable struct {
	Member   *Member
	Function *Function
}

func (v *Comparable) String() string {
	var s strings.Builder
	s.WriteString("Comparable{")
	if v.Member == nil {
		s.WriteString("nil")
	} else {
		s.WriteString("&")
		s.WriteString(v.Member.String())
	}
	s.WriteString(", ")
	if v.Function == nil {
		s.WriteString("nil")
	} else {
		s.WriteString("&")
		s.WriteString(v.Function.String())
	}
	s.WriteString("}")
	return s.String()
}

// Member expressions are either value or DOT qualified field references.
//
// Example: `expr.type_map.1.type`
type Member struct {
	Value  string
	Fields []string
}

func (v *Member) String() string {
	var s strings.Builder
	s.WriteString("Member{")
	s.Write([]byte(strconv.Quote(v.Value)))
	s.WriteString(", {")
	for i, c := range v.Fields {
		if i > 0 {
			s.WriteString(", ")
		}
		s.WriteString(strconv.Quote(c))
	}
	s.WriteString("}}")
	return s.String()
}

// Function calls may use simple or qualified names with zero or more
// arguments.
//
// All functions declared within the list filter, apart from the special
// `arguments` function must be provided by the host service.
//
// Examples:
// * `regex(m.key, '^.*prod.*$')`
// * `math.mem('30mb')`
//
// Antipattern: simple and qualified function names may include keywords:
// NOT, AND, OR. It is not recommended that any of these names be used
// within functions exposed by a service that supports list filters.
type Function struct {
	// dot separated names
	Names []string
	// comma separated args
	Args []*Arg
}

func (v *Function) String() string {
	var s strings.Builder
	s.WriteString("Function{{")
	for i, c := range v.Names {
		if i > 0 {
			s.WriteString(", ")
		}
		s.WriteString(strconv.Quote(c))
	}
	s.WriteString("}, {")
	for i, c := range v.Args {
		if i > 0 {
			s.WriteString(", ")
		}
		if c == nil {
			s.WriteString("nil")
		} else {
			s.WriteString(c.String())
		}
	}
	s.WriteString("}}")
	return s.String()
}

// Parse an AIP-160 filter string into an AST.
func Parse(filter string) (*Filter, error) {
	ast, err := newParser(filter).filter()
	if err != nil {
		fmt.Printf("got error parsing %q: %v\n", filter, err)
		return nil, err
	}
	fmt.Printf("parsed %q into %+v\n", filter, ast)
	return ast, nil
}

type parser struct {
	lexer lexer
}

func newParser(input string) *parser {
	return &parser{lexer: *NewLexer(input)}
}

func (p *parser) expect(kind string) error {
	t, err := p.lexer.Peek()
	if err != nil {
		return err
	}
	if t.kind != kind {
		return fmt.Errorf("expected %s but got %s(%q)", kind, t.kind, t.value)
	}
	_, err = p.lexer.Next()
	fmt.Printf("expected %s, got %s(%q)\n", kind, t.kind, t.value)
	return err
}

func (p *parser) accept(kind string) (*token, error) {
	t, err := p.lexer.Peek()
	if err != nil {
		return nil, err
	}
	if t.kind != kind {
		fmt.Printf("tried to accept %s, got %s(%q) instead\n", kind, t.kind, t.value)
		return nil, nil
	}
	fmt.Printf("accepted %s, got %q\n", kind, t.value)
	return p.lexer.Next()
}

func (p *parser) filter() (*Filter, error) {
	t, err := p.accept(kindEnd)
	if err != nil {
		return nil, err
	}
	if t != nil {
		return &Filter{}, nil
	}
	e, err := p.expression()
	if err != nil {
		return nil, err
	}
	return &Filter{Expression: e}, p.expect(kindEnd)
}

func (p *parser) expression() (*Expression, error) {
	e := &Expression{}
	for {
		s, err := p.sequence()
		if err != nil {
			return nil, err
		}
		if s == nil {
			break
		}
		e.Sequences = append(e.Sequences, s)
		and, err := p.accept(kindAnd)
		if err != nil {
			return nil, err
		}
		if and == nil {
			break
		}
	}
	if len(e.Sequences) == 0 {
		return nil, nil
	}
	return e, nil
}

func (p *parser) sequence() (*Sequence, error) {
	s := &Sequence{}
	for {
		f, err := p.factor()
		if err != nil {
			return nil, err
		}
		if f == nil {
			break
		}
		s.Factors = append(s.Factors, f)
	}
	if len(s.Factors) == 0 {
		return nil, nil
	}
	return s, nil
}

func (p *parser) factor() (*Factor, error) {
	f := &Factor{}
	for {
		t, err := p.term()
		if err != nil {
			return nil, err
		}
		if t == nil {
			break
		}
		f.Terms = append(f.Terms, t)
		or, err := p.accept(kindOr)
		if err != nil {
			return nil, err
		}
		if or == nil {
			break
		}
	}
	if len(f.Terms) == 0 {
		return nil, nil
	}
	return f, nil
}

func (p *parser) term() (*Term, error) {
	n, err := p.accept(kindNegate)
	if err != nil {
		return nil, err
	}
	s, err := p.simple()
	if err != nil {
		return nil, err
	}
	if s == nil {
		if n != nil {
			return nil, fmt.Errorf("expected simple term after negation %q", n.value)
		}
		return nil, nil
	}
	return &Term{Negated: n != nil, Simple: s}, nil
}

func (p *parser) simple() (*Simple, error) {
	r, err := p.restriction()
	if err != nil {
		return nil, err
	}
	if r != nil {
		return &Simple{Restriction: r}, nil
	}
	c, err := p.composite()
	if err != nil {
		return nil, err
	}
	if c != nil {
		return &Simple{Composite: c}, nil
	}
	return nil, nil
}

func (p *parser) restriction() (*Restriction, error) {
	comparable, err := p.comparable()
	if err != nil {
		return nil, err
	}
	if comparable == nil {
		return nil, nil
	}
	comparator, err := p.accept(kindComparator)
	if err != nil {
		return nil, err
	}
	if comparator == nil {
		return &Restriction{Comparable: comparable}, nil
	}
	arg, err := p.arg()
	if err != nil {
		return nil, err
	}
	if arg == nil {
		return nil, fmt.Errorf("expected arg after %s", comparator.value)
	}
	return &Restriction{Comparable: comparable, Comparator: comparator.value, Arg: arg}, nil
}

func (p *parser) comparable() (*Comparable, error) {
	m, err := p.member()
	if err != nil {
		return nil, err
	}
	if m != nil {
		return &Comparable{Member: m}, nil
	}
	// TODO(mwarton): This is whitespace sensitive, so update the lexer
	// whitespace matters here: func(arg) is a function call, field (field) is two AND joined factors
	f, err := p.function()
	if err != nil {
		return nil, err
	}
	if f == nil {
		return nil, nil
	}
	return &Comparable{Function: f}, nil
}

func (p *parser) member() (*Member, error) {
	v, err := p.accept(kindText)
	if err != nil {
		return nil, err
	}
	if v == nil {
		v, err = p.accept(kindString)
		if err != nil {
			return nil, err
		}
		if v == nil {
			return nil, nil
		}
		v.value, err = strconv.Unquote(v.value)
		if err != nil {
			return nil, fmt.Errorf("error unquoting string: %w", err)
		}
	}
	m := &Member{Value: v.value}
	for {
		dot, err := p.accept(kindDot)
		if err != nil {
			return nil, err
		}
		if dot == nil {
			break
		}
		f, err := p.accept(kindText)
		if err != nil {
			return nil, err
		}
		if f == nil {
			return nil, fmt.Errorf("expected field name after .")
		}
		m.Fields = append(m.Fields, f.value)
	}
	return m, nil
}

func (p *parser) function() (*Function, error) {
	name, err := p.accept(kindText)
	if err != nil {
		return nil, err
	}
	if name == nil {
		return nil, nil
	}
	f := &Function{Names: []string{name.value}}
	for {
		dot, err := p.accept(kindDot)
		if err != nil {
			return nil, err
		}
		if dot == nil {
			break
		}
		name, err := p.accept(kindText)
		if err != nil {
			return nil, err
		}
		if name == nil {
			return nil, fmt.Errorf("expected name after .")
		}
		f.Names = append(f.Names, name.value)
	}

	if err := p.expect(kindLParen); err != nil {
		return nil, err
	}

	for {
		arg, err := p.arg()
		if err != nil {
			return nil, err
		}
		if arg == nil {
			// note this accepts trailing commas on arguments which is not in the EBNF.
			break
		}
		f.Args = append(f.Args, arg)
		comma, err := p.accept(kindComma)
		if err != nil {
			return nil, err
		}
		if comma == nil {
			break
		}
	}

	if err := p.expect(kindRParen); err != nil {
		return nil, err
	}
	return f, nil
}

func (p *parser) composite() (*Expression, error) {
	lparen, err := p.accept(kindLParen)
	if err != nil {
		return nil, err
	}
	if lparen == nil {
		return nil, nil
	}
	e, err := p.expression()
	if err != nil {
		return nil, err
	}
	if e == nil {
		return nil, fmt.Errorf("expected expression")
	}
	return e, p.expect(kindRParen)
}

func (p *parser) arg() (*Arg, error) {
	comparable, err := p.comparable()
	if err != nil {
		return nil, err
	}
	if comparable != nil {
		return &Arg{Comparable: comparable}, nil
	}
	composite, err := p.composite()
	if err != nil {
		return nil, err
	}
	if composite != nil {
		return &Arg{Composite: composite}, nil
	}
	return nil, nil
}
