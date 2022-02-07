package bqfilter

import (
	"fmt"
	"infra/appengine/weetbix/frontend/handlers/filter"
	"strconv"
	"strings"

	"cloud.google.com/go/bigquery"
)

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

func New(parameterNamePrefix string) *BQFilter {
	return &BQFilter{namePrefix: parameterNamePrefix}
}

func (q *BQFilter) WithColumn(name string, id string, isImplicit bool) *BQFilter {
	q.columns = append(q.columns, column{name: name, id: id, isImplicit: isImplicit})
	return q
}

func (q *BQFilter) WhereClause(filter *filter.Filter) (string, []bigquery.QueryParameter, error) {
	if filter.Expression == nil {
		return "", []bigquery.QueryParameter{}, nil
	}

	clause, err := q.expressionQuery(filter.Expression)
	if err != nil {
		return "", []bigquery.QueryParameter{}, err
	}
	fmt.Println(clause)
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
	if restriction.Comparable.Function != nil {
		return "", fmt.Errorf("functions not implemented yet")
	}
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
		identifier := ""
		for _, column := range q.columns {
			if strings.ToLower(restriction.Comparable.Member.Value) == strings.ToLower(column.name) {
				identifier = column.name
			}
		}
		return fmt.Sprintf("%s = %s ", identifier, parameterName), nil
	} else if restriction.Comparator == "!=" {
		arg, err := q.argValue(restriction.Arg)
		if err != nil {
			return "", err
		}
		parameterName := q.bind(arg)
		identifier := ""
		for _, column := range q.columns {
			if strings.ToLower(restriction.Comparable.Member.Value) == strings.ToLower(column.name) {
				identifier = column.name
			}
		}
		return fmt.Sprintf("%s <> %s ", identifier, parameterName), nil
	} else if restriction.Comparator == ":" {
		arg, err := q.argValue(restriction.Arg)
		if err != nil {
			return "", err
		}
		parameterName := q.bind("%" + quoteLike(arg) + "%")
		identifier := ""
		for _, column := range q.columns {
			if strings.ToLower(restriction.Comparable.Member.Value) == strings.ToLower(column.name) {
				identifier = column.name
			}
		}
		return fmt.Sprintf("%s LIKE %s ", identifier, parameterName), nil
	} else {
		return "", fmt.Errorf("comparator operator not implemented yet")
	}
}

func (q *BQFilter) argValue(arg *filter.Arg) (string, error) {
	if arg.Composite != nil {
		return "", fmt.Errorf("composite expressions in arguments not implemented yet")
	}
	if arg.Comparable == nil {
		return "", fmt.Errorf("missing comparable in argument")
	}
	if arg.Comparable.Function != nil {
		return "", fmt.Errorf("functions not implemented yet")
	}
	if arg.Comparable.Member == nil {
		return "", fmt.Errorf("invalid comparable")
	}
	if len(arg.Comparable.Member.Fields) > 0 {
		return "", fmt.Errorf("fields not implemented yet")
	}
	return arg.Comparable.Member.Value, nil
}

func quoteLike(value string) string {
	// TODO(mwarton): actually implement this
	return value
}
