// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package bqfilter

import (
	"fmt"
	"strconv"
	"strings"

	"cloud.google.com/go/bigquery"

	"infra/appengine/weetbix/frontend/handlers/filter"
)

// BQFilter constructs BigQuery WHERE clause parts from
// column definitions and a parsed AIP160 filter.
type BQFilter struct {
	columns       []column
	parameters    []bigquery.QueryParameter
	namePrefix    string
	nextValueName int
}

type column struct {
	name       string
	id         string
	isImplicit bool
}

// New creates a new BQFilter.
// You must add columns to the BQFilter before calling WhereClause.
func New(parameterNamePrefix string) *BQFilter {
	return &BQFilter{namePrefix: parameterNamePrefix}
}

// Add a column definition to the BQFilter.
// This will let users use this column in their AIP160 filters.
// name is the name the user can refer to the column by in the filter string.
// id is the name of the column in the bigquery table.
// isImplicit determines whether this column should be used for implicit matching, ie. if a filter
// has a clause without a field name, should it be searched in this column implicitly or not.  For a
// good user experience at least one, but not more than 3 of the most important columns should be
// specified as implicit.
func (q *BQFilter) WithColumn(name string, id string, isImplicit bool) *BQFilter {
	q.columns = append(q.columns, column{name: name, id: id, isImplicit: isImplicit})
	return q
}

// Create a WHERE clause fragment for the given filter.
// The fragment will be enclosed in parentheses and does not include the "WHERE" keyword.
// For example: (column LIKE @param1)
// Also returns the query parameters which need to be given to BigQuery.
// All user input strings are passed via query parameters, so the returned query is SQL injection safe.
func (q *BQFilter) WhereClause(filter *filter.Filter) (string, []bigquery.QueryParameter, error) {
	if filter.Expression == nil {
		return "", []bigquery.QueryParameter{}, nil
	}

	clause, err := q.expressionQuery(filter.Expression)
	if err != nil {
		return "", []bigquery.QueryParameter{}, err
	}
	return clause, q.parameters, nil
}

func (q *BQFilter) bind(value string) string {
	name := q.namePrefix + strconv.Itoa(q.nextValueName)
	q.nextValueName += 1
	q.parameters = append(q.parameters, bigquery.QueryParameter{Name: name, Value: value})
	return "@" + name
}

func (q *BQFilter) expressionQuery(expression *filter.Expression) (string, error) {
	factors := []string{}
	for _, sequence := range expression.Sequences {
		for _, factor := range sequence.Factors {
			f, err := q.factorQuery(factor)
			if err != nil {
				return "", err
			}
			factors = append(factors, f)
		}
	}
	if len(factors) == 1 {
		return factors[0], nil
	}
	return "( " + strings.Join(factors, " )\nAND ( ") + " )", nil
}

func (q *BQFilter) factorQuery(factor *filter.Factor) (string, error) {
	terms := []string{}
	for _, term := range factor.Terms {
		tq, err := q.termQuery(term)
		if err != nil {
			return "", err
		}
		terms = append(terms, tq)
	}
	if len(terms) == 1 {
		return terms[0], nil
	}
	return "( " + strings.Join(terms, " )\nOR ( ") + " )", nil
}

func (q *BQFilter) termQuery(term *filter.Term) (string, error) {
	simple, err := q.simpleQuery(term.Simple)
	if err != nil {
		return "", err
	}
	if term.Negated {
		return fmt.Sprintf("NOT ( %s )", simple), nil
	}
	return simple, nil
}

func (q *BQFilter) simpleQuery(simple *filter.Simple) (string, error) {
	if simple.Restriction != nil {
		return q.restrictionQuery(simple.Restriction)
	} else if simple.Composite != nil {
		return q.expressionQuery(simple.Composite)
	} else {
		return "", fmt.Errorf("invalid 'simple' clause in query filter")
	}
}

func (q *BQFilter) restrictionQuery(restriction *filter.Restriction) (string, error) {
	if restriction.Comparable.Member == nil {
		return "", fmt.Errorf("invalid comparable")
	}
	if len(restriction.Comparable.Member.Fields) > 0 {
		return "", fmt.Errorf("fields not implemented yet")
	}
	if restriction.Comparator == "" {
		// This is a value that should be substring matched against important columns
		parameterName := q.bind("%" + quoteLike(restriction.Comparable.Member.Value) + "%")
		clauses := []string{}
		for _, column := range q.columns {
			if column.isImplicit {
				clauses = append(clauses, column.id+" LIKE "+parameterName)
			}
		}
		return strings.Join(clauses, " OR "), nil
	} else if restriction.Comparator == "=" {
		arg, err := q.argValue(restriction.Arg)
		if err != nil {
			return "", err
		}
		parameterName := q.bind(arg)
		identifier, err := columnIdentifier(restriction.Comparable.Member.Value, q.columns)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s = %s ", identifier, parameterName), nil
	} else if restriction.Comparator == "!=" {
		arg, err := q.argValue(restriction.Arg)
		if err != nil {
			return "", err
		}
		parameterName := q.bind(arg)
		identifier, err := columnIdentifier(restriction.Comparable.Member.Value, q.columns)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s <> %s ", identifier, parameterName), nil
	} else if restriction.Comparator == ":" {
		arg, err := q.argValue(restriction.Arg)
		if err != nil {
			return "", err
		}
		parameterName := q.bind("%" + quoteLike(arg) + "%")
		identifier, err := columnIdentifier(restriction.Comparable.Member.Value, q.columns)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s LIKE %s ", identifier, parameterName), nil
	} else {
		return "", fmt.Errorf("comparator operator not implemented yet")
	}
}

func columnIdentifier(name string, columns []column) (string, error) {
	identifier := ""
	for _, column := range columns {
		if strings.EqualFold(name, column.name) {
			return identifier, nil
		}
	}

	columnNames := []string{}
	for _, column := range columns {
		columnNames = append(columnNames, column.name)
	}
	return "", fmt.Errorf("no field named %s, valid fields are %s", name, strings.Join(columnNames, ", "))
}

func (q *BQFilter) argValue(arg *filter.Arg) (string, error) {
	if arg.Composite != nil {
		return "", fmt.Errorf("composite expressions in arguments not implemented yet")
	}
	if arg.Comparable == nil {
		return "", fmt.Errorf("missing comparable in argument")
	}
	if arg.Comparable.Member == nil {
		return "", fmt.Errorf("invalid comparable")
	}
	if len(arg.Comparable.Member.Fields) > 0 {
		return "", fmt.Errorf("fields not implemented yet")
	}
	return arg.Comparable.Member.Value, nil
}

// quoteLike turns a literal string into an escaped like expression.
// This means strings like test_name will only match as expected, rahter than also matching test3name.
func quoteLike(value string) string {
	value = strings.ReplaceAll(value, "\\", "\\\\")
	value = strings.ReplaceAll(value, "%", "\\%")
	value = strings.ReplaceAll(value, "_", "\\_")
	return value
}
