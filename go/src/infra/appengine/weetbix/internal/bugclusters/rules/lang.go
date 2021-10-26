// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package rules parses failure association rule predicates. The predicate
// syntax defined here is intended to be a subset of BigQuery Standard SQL's
// Expression syntax, to ensure well-defined semantics and simplify debugging
// (by allowing developers to directly copy- paste expressions into BigQuery
// if needed).
//
// Rules permitted by this package look similiar to:
//  reason LIKE "% exited with code 5 %" AND NOT
//    ( test = "arc.Boot" OR test = "arc.StartStop" )
//
// The grammar for the language in Extended Backus-Naur form follows. The
// top-level production is BoolExpr.
//
// BoolExpr = BoolTerm , ( "OR" , BoolTerm )* ;
// BoolTerm = BoolFactor , ( "AND" , BoolFactor )* ;
// BoolFactor = [ "NOT" ] BoolPrimary ;
// BoolPrimary = BoolItem | BoolPredicate ;
// BoolItem = BoolConst | "(" , BoolExpr , ")" | BoolFunc ;
// BoolConst = "TRUE" | "FALSE" ;
// BoolFunc = Identifier , "(" , StringExpr , ( "," , StringExpr )* , ")" ;
// BoolPredicate = StringExpr , BoolTest ;
// BoolTest = CompPredicate | NegatablePredicate ;
// CompPredicate = Operator , StringExpr ;
// Operator = "!=" | "<>" | "="
// NegatablePredicate = [ "NOT" ] , ( InPredicate | LikePredicate ) ;
// InPredicate = "IN" , "(" , StringExpr , ( "," , StringExpr )* , ")" ;
// LikePredicate = "LIKE" , String ;
// StringExpr = String | Identifier ;
//
// Where:
// - Identifier represents the production rule for identifiers.
// - String is the production for a double-quoted string literal.
// The precise definitions of which are ommitted here but found in the
// implementation.
package rules

import (
	"bytes"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	participle "github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
	"go.chromium.org/luci/common/errors"
)

type validator struct {
	identifierSet map[string]struct{}
	errors        []error
}

func newValidator(allowedIdentifiers []string) *validator {
	identifierSet := make(map[string]struct{})
	for _, ident := range allowedIdentifiers {
		identifierSet[ident] = struct{}{}
	}
	return &validator{
		identifierSet: identifierSet,
	}
}

// useIdentifier assets that the expression uses the specifeid identifier.
// If it is not a declared (allowed) identifier, an error is reported.
func (v *validator) useIdentifier(identifier string) {
	if _, ok := v.identifierSet[identifier]; !ok {
		v.reportError(fmt.Errorf("undeclared identifier %q", identifier))
	}
}

// ReportError reports a validation error.
func (v *validator) reportError(err error) {
	v.errors = append(v.errors, err)
}

// Error returns all validation errors that were encountered.
func (v *validator) error() error {
	if len(v.errors) > 0 {
		return errors.NewMultiError(v.errors...)
	}
	return nil
}

type varAccessor map[string]string
type boolEval func(varAccessor) bool
type stringEval func(varAccessor) string
type predicateEval func(varAccessor, string) bool

// Expr represents a predicate for a failure association rule.
type Expr struct {
	expr *boolExpr
	eval boolEval
}

// String returns the predicate as a string, with normalised formatting.
func (e *Expr) String() string {
	var buf bytes.Buffer
	e.expr.format(&buf)
	return buf.String()
}

// Evaluate evaluates the given expression, using the given values
// for variables used in the expression.
func (e *Expr) Evaluate(vals map[string]string) bool {
	return e.eval(vals)
}

type boolExpr struct {
	Terms []*boolTerm `parser:"@@ ( 'OR' @@ )*"`
}

func (e *boolExpr) format(w io.Writer) {
	for i, t := range e.Terms {
		if i > 0 {
			io.WriteString(w, " OR ")
		}
		t.format(w)
	}
}

func (e *boolExpr) evaluator(v *validator) boolEval {
	var terms []boolEval
	for _, t := range e.Terms {
		terms = append(terms, t.evaluator(v))
	}
	if len(terms) == 1 {
		return terms[0]
	}
	return func(va varAccessor) bool {
		for _, term := range terms {
			if term(va) {
				return true
			}
		}
		return false
	}
}

type boolTerm struct {
	Factors []*boolFactor `parser:"@@ ( 'AND' @@ )*"`
}

func (t *boolTerm) format(w io.Writer) {
	for i, f := range t.Factors {
		if i > 0 {
			io.WriteString(w, " AND ")
		}
		f.format(w)
	}
}

func (t *boolTerm) evaluator(v *validator) boolEval {
	var factors []boolEval
	for _, f := range t.Factors {
		factors = append(factors, f.evaluator(v))
	}
	if len(factors) == 1 {
		return factors[0]
	}
	return func(va varAccessor) bool {
		for _, factor := range factors {
			if !factor(va) {
				return false
			}
		}
		return true
	}
}

type boolFactor struct {
	Not     bool         `parser:"( @'NOT' )?"`
	Primary *boolPrimary `parser:"@@"`
}

func (f *boolFactor) format(w io.Writer) {
	if f.Not {
		io.WriteString(w, "NOT ")
	}
	f.Primary.format(w)
}

func (f *boolFactor) evaluator(v *validator) boolEval {
	predicate := f.Primary.evaluator(v)
	if f.Not {
		return func(va varAccessor) bool {
			return !predicate(va)
		}
	}
	return predicate
}

type boolPrimary struct {
	Item *boolItem      `parser:"@@"`
	Test *boolPredicate `parser:"| @@"`
}

func (p *boolPrimary) format(w io.Writer) {
	if p.Item != nil {
		p.Item.format(w)
	}
	if p.Test != nil {
		p.Test.format(w)
	}
}

func (p *boolPrimary) evaluator(v *validator) boolEval {
	if p.Item != nil {
		return p.Item.evaluator(v)
	}
	return p.Test.evaluator(v)
}

type boolItem struct {
	Const *boolConst    `parser:"@@"`
	Expr  *boolExpr     `parser:"| '(' @@ ')'"`
	Func  *boolFunction `parser:"| @@"`
}

func (i *boolItem) format(w io.Writer) {
	if i.Const != nil {
		i.Const.format(w)
	}
	if i.Expr != nil {
		io.WriteString(w, "(")
		i.Expr.format(w)
		io.WriteString(w, ")")
	}
	if i.Func != nil {
		i.Func.format(w)
	}
}

func (p *boolItem) evaluator(v *validator) boolEval {
	if p.Const != nil {
		return p.Const.evaluator(v)
	}
	if p.Expr != nil {
		return p.Expr.evaluator(v)
	}
	if p.Func != nil {
		return p.Func.evaluator(v)
	}
	return nil
}

type boolConst struct {
	Value string `parser:"@( 'TRUE' | 'FALSE' )"`
}

func (c *boolConst) format(w io.Writer) {
	io.WriteString(w, c.Value)
}

func (c *boolConst) evaluator(v *validator) boolEval {
	value := c.Value == "TRUE"
	return func(va varAccessor) bool {
		return value
	}
}

type boolFunction struct {
	Function string        `parser:"@Ident"`
	Args     []*stringExpr `parser:"'(' @@ ( ',' @@ )* ')'"`
}

func (f *boolFunction) format(w io.Writer) {
	io.WriteString(w, f.Function)
	io.WriteString(w, "(")
	for i, arg := range f.Args {
		if i > 0 {
			io.WriteString(w, ", ")
		}
		arg.format(w)
	}
	io.WriteString(w, ")")
}

func (f *boolFunction) evaluator(v *validator) boolEval {
	switch strings.ToLower(f.Function) {
	case "regexp_contains":
		if len(f.Args) != 2 {
			v.reportError(fmt.Errorf("invalid number of arguments to REGEXP_CONTAINS: got %v, want 2", len(f.Args)))
			return nil
		}
		valueEval := f.Args[0].evaluator(v)
		pattern, ok := f.Args[1].asConstant(v)
		if !ok {
			// For efficiency reasons, we require the second argument to be a
			// constant so that we can pre-compile the regular expression.
			v.reportError(fmt.Errorf("expected second argument to REGEXP_CONTAINS to be a constant pattern"))
			return nil
		}
		re, err := regexp.Compile(pattern)
		if err != nil {
			v.reportError(fmt.Errorf("invalid regular expression %q", pattern))
			return nil
		}

		return func(va varAccessor) bool {
			value := valueEval(va)
			return re.MatchString(value)
		}
	default:
		v.reportError(fmt.Errorf("undefined function: %q", f.Function))
		return nil
	}
}

type boolPredicate struct {
	Value *stringExpr `parser:"@@"`
	Test  *boolTest   `parser:"@@"`
}

func (t *boolPredicate) format(w io.Writer) {
	t.Value.format(w)
	t.Test.format(w)
}

func (t *boolPredicate) evaluator(v *validator) boolEval {
	value := t.Value.evaluator(v)
	test := t.Test.evaluator(v)
	return func(va varAccessor) bool {
		return test(va, value(va))
	}
}

type boolTest struct {
	Comp      *compPredicate      `parser:"@@"`
	Negatable *negatablePredicate `parser:"| @@"`
}

func (t *boolTest) format(w io.Writer) {
	if t.Comp != nil {
		t.Comp.format(w)
	}
	if t.Negatable != nil {
		t.Negatable.format(w)
	}
}

func (t *boolTest) evaluator(v *validator) predicateEval {
	if t.Comp != nil {
		return t.Comp.evaluator(v)
	}
	return t.Negatable.evaluator(v)
}

type negatablePredicate struct {
	Not  bool           `parser:"( @'NOT' )?"`
	In   *inPredicate   `parser:"( @@"`
	Like *likePredicate `parser:"| @@ )"`
}

func (p *negatablePredicate) format(w io.Writer) {
	if p.Not {
		io.WriteString(w, " NOT")
	}
	if p.In != nil {
		p.In.format(w)
	}
	if p.Like != nil {
		p.Like.format(w)
	}
}

func (p *negatablePredicate) evaluator(v *validator) predicateEval {
	var predicate predicateEval
	if p.In != nil {
		predicate = p.In.evaluator(v)
	}
	if p.Like != nil {
		predicate = p.Like.evaluator(v)
	}
	if p.Not {
		return func(va varAccessor, s string) bool {
			return !predicate(va, s)
		}
	}
	return predicate
}

type compPredicate struct {
	Op    string      `parser:"@( '=' | '!=' | '<>' )"`
	Value *stringExpr `parser:"@@"`
}

func (p *compPredicate) format(w io.Writer) {
	fmt.Fprintf(w, " %s ", p.Op)
	p.Value.format(w)
}

func (p *compPredicate) evaluator(v *validator) predicateEval {
	val := p.Value.evaluator(v)
	switch p.Op {
	case "=":
		return func(va varAccessor, s string) bool {
			return s == val(va)
		}
	case "!=", "<>":
		return func(va varAccessor, s string) bool {
			return s != val(va)
		}
	default:
		panic("invalid op")
	}
}

type inPredicate struct {
	List []*stringExpr `parser:"'IN' '(' @@ ( ',' @@ )* ')'"`
}

func (p *inPredicate) format(w io.Writer) {
	io.WriteString(w, " IN (")
	for i, v := range p.List {
		if i > 0 {
			io.WriteString(w, ", ")
		}
		v.format(w)
	}
	io.WriteString(w, ")")
}

func (p *inPredicate) evaluator(v *validator) predicateEval {
	var list []stringEval
	for _, item := range p.List {
		list = append(list, item.evaluator(v))
	}
	return func(va varAccessor, s string) bool {
		for _, item := range list {
			if item(va) == s {
				return true
			}
		}
		return false
	}
}

type likePredicate struct {
	Pattern *string `parser:"'LIKE' @String"`
}

func (p *likePredicate) format(w io.Writer) {
	io.WriteString(w, " LIKE ")
	io.WriteString(w, *p.Pattern)
}

// Rewrites LIKE syntax (% for arbitrary string match and _ for arbitrary
// single character match) in terms of a regular expression syntax.
var likeRewriter = strings.NewReplacer("%", ".*", "_", ".")

func (p *likePredicate) evaluator(v *validator) predicateEval {
	pattern, err := unescapeLiteral(*p.Pattern)
	if err != nil {
		v.reportError(err)
		return nil
	}

	// Escape the original match string to ensure it is interpreted as a
	// literal text.
	matchPattern := regexp.QuoteMeta(pattern)

	// Then rewrite the embedded LIKE syntax (% for arbitrary string match
	// and _ for arbitrary single character match) in terms of a regular
	// expression syntax.
	matchPattern = likeRewriter.Replace(matchPattern)

	matchRegexp := fmt.Sprintf("^%s$", matchPattern)

	re, err := regexp.Compile(matchRegexp)
	if err != nil {
		v.reportError(fmt.Errorf("invalid LIKE expression: %s", pattern))
		return nil
	}
	return func(va varAccessor, s string) bool {
		return re.MatchString(s)
	}
}

type stringExpr struct {
	Literal *string `parser:"@String"`
	Ident   *string `parser:"| @Ident"`
}

func (e *stringExpr) format(w io.Writer) {
	if e.Literal != nil {
		io.WriteString(w, *e.Literal)
	}
	if e.Ident != nil {
		io.WriteString(w, *e.Ident)
	}
}

// asConstant attempts to evaluate stringExpr as a compile-time constant.
// Returns the string value (assuming it is valid and constant) and
// whether it is a constant.
func (e *stringExpr) asConstant(v *validator) (value string, ok bool) {
	if e.Literal != nil {
		literal, err := unescapeLiteral(*e.Literal)
		if err != nil {
			v.reportError(err)
			return "", true
		}
		return literal, true
	}
	return "", false
}

func (e *stringExpr) evaluator(v *validator) stringEval {
	if e.Literal != nil {
		literal, err := unescapeLiteral(*e.Literal)
		if err != nil {
			v.reportError(err)
			return nil
		}
		return func(a varAccessor) string { return literal }
	}
	if e.Ident != nil {
		varName := *e.Ident
		v.useIdentifier(varName)
		return func(a varAccessor) string { return a[varName] }
	}
	return nil
}

// unescapeLiteral derives the unescaped string value from an escaped
// SQL string literal.
func unescapeLiteral(s string) (string, error) {
	// Interpret the string as a double-quoted go string
	// literal, decoding any escape sequences. Except for '\?' and
	// '\`', which are not supported in golang (but are not needed for
	// expressiveness), this matches the escape sequences in Standard SQL.
	// Refer to:
	// https://golang.org/ref/spec#Rune_literals
	// https://cloud.google.com/bigquery/docs/reference/standard-sql/lexical
	// In case of an attempt to encode Unicode surrogate values D800-DFFF,
	// which are illegal in UTF-8 and Standard SQL, strconv inserts
	// utf8.RuneError (aka "Unicode replacement character").
	value, err := strconv.Unquote(s)
	if err != nil {
		// In most cases invalid strings should have already been
		// rejected by the lexer.
		return "", fmt.Errorf("invalid string literal: %s", s)
	}
	for _, r := range value {
		if r == utf8.RuneError {
			return "", fmt.Errorf("string literal contains invalid unicode code point: %s", s)
		}
	}
	if !utf8.ValidString(value) {
		// Check string is UTF-8.
		// https://cloud.google.com/bigquery/docs/reference/standard-sql/data-types#string_type
		return "", fmt.Errorf("string literal is not valid UTF-8: %q", s)
	}
	return value, nil
}

var (
	lex = lexer.MustSimple([]lexer.Rule{
		{Name: "whitespace", Pattern: `\s+`, Action: nil},
		{Name: "Keyword", Pattern: `(?i)(TRUE|FALSE|AND|OR|NOT|LIKE|IN)\b`, Action: nil},
		{Name: "Ident", Pattern: `([a-zA-Z_][a-zA-Z0-9_]*)\b`, Action: nil},
		// Matches double-quoted string literals supported by golang, which
		// are a subset of those supported by Standard SQL. Handles standard escape
		// sequences (\r, \n, etc.), plus octal, hex and unicode sequences.
		// Refer to:
		// https://golang.org/ref/spec#Rune_literals
		// https://cloud.google.com/bigquery/docs/reference/standard-sql/lexical
		// Single-quoted string literals are currently not supported.
		{Name: "String", Pattern: `"([^\\"]|\\[abfnrtv\\"]|\\[0-7]{3}|\\x[0-9a-fA-F]{2}|\\u[0-9a-fA-F]{4}|\\U[0-9a-fA-F]{8})*"`, Action: nil},
		{Name: "Operators", Pattern: `!=|<>|[,()=]`, Action: nil},
	})

	parser = participle.MustBuild(
		&boolExpr{},
		participle.Lexer(lex),
		participle.Upper("Keyword"),
		participle.Map(lowerMapper, "Ident"),
		participle.CaseInsensitive("Keyword"))
)

func lowerMapper(token lexer.Token) (lexer.Token, error) {
	token.Value = strings.ToLower(token.Value)
	return token, nil
}

// Parse parses a failure association rule from the specified text.
// idents is the set of identifiers that are recognised by the application.
func Parse(text string, idents ...string) (*Expr, error) {
	expr := &boolExpr{}
	if err := parser.ParseString("", text, expr); err != nil {
		return nil, errors.Annotate(err, "syntax error").Err()
	}

	v := newValidator(idents)
	eval := expr.evaluator(v)
	if err := v.error(); err != nil {
		return nil, err
	}
	return &Expr{
		expr: expr,
		eval: eval,
	}, nil
}
