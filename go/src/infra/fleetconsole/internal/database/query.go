package database

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.chromium.org/luci/common/logging"
)

// BuildQueryFilter builds a WHERE clause based on a filter string.
//
// Parse filter from string. Assume filters are separated by "AND" based on
// AIP-160.
func BuildQueryFilter(ctx context.Context, filter string) (string, []interface{}) {
	var (
		filterExprs []string
		filterArgs  []interface{}
		queryFilter string
	)
	logging.Infof(ctx, "Filter initially: %s", filter)
	pattern := `([\w\.\-]+) = (\(([\w\-\s]+)\)|[\w\-]+)`
	re := regexp.MustCompile(pattern)
	matches := re.FindAllStringSubmatch(filter, -1)

	for _, match := range matches {
		logging.Infof(ctx, "Some of the matches: %s, %s", match[1], match[2])
		keyParsed := strings.Split(match[1], ".")
		values := strings.Split(strings.TrimSuffix(strings.TrimPrefix(match[2], "("), ")"), "AND")

		isLabel := len(keyParsed) > 1

		logging.Infof(ctx, "Filter field: %s", keyParsed)
		field := keyParsed[0]
		key := ""
		if isLabel {
			key = keyParsed[1]
		}
		for _, value := range values {
			position := fmt.Sprintf("$%d", len(filterArgs)+1)
			if isLabel {
				filterExprs = append(filterExprs, fmt.Sprintf("%s @> jsonb_build_object('%s', jsonb_build_object('%s', jsonb_build_object('values', array[%s])))", field, field, key, position))
			} else {
				if strings.EqualFold(field, "state") || strings.EqualFold(field, "type") {
					field = "device_" + field
				}
				filterExprs = append(filterExprs, fmt.Sprintf("%s = %s", field, position))
			}
			filterArgs = append(filterArgs, strings.TrimSpace(value))
		}

	}

	if len(filterExprs) > 0 {
		queryFilter += `
		WHERE ` + strings.Join(filterExprs, " AND ")
	}
	logging.Infof(ctx, "BuildQueryFilter: filter: %s, args: %s", queryFilter, filterArgs)

	return queryFilter, filterArgs
}

func BuildQuerySort(ctx context.Context, orderBy string) (string, error) {
	var (
		orderByExprs []string
		queryOrderBy string
	)

	fieldsToSort := slices.DeleteFunc(strings.Split(orderBy, ","), func(s string) bool { return strings.TrimSpace(s) == "" })

	for _, field := range fieldsToSort {
		isDesc := false
		parts := strings.Fields(field) //should be either "<field>" or "<field> desc"
		if len(parts) > 2 {
			return "", fmt.Errorf("unexpected field sorting descriptor. Expected 1 or 2 parts. %s", field)
		}
		if len(parts) > 1 {
			if !strings.EqualFold(parts[1], "desc") {
				return "", fmt.Errorf("unexpected sorting direction. Expected \"desc\". Got: %s", parts[1])
			}
			field = parts[0]
			isDesc = true
		}

		key := ""
		fieldParsed := strings.Split(field, ".")
		isLabel := len(fieldParsed) > 1
		if isLabel {
			field = fieldParsed[0]
			key = fieldParsed[1]
		}

		orderByExpr := ""
		if isLabel {
			orderByExpr = fmt.Sprintf("(SELECT jsonb_array_elements(%s -> '%s' -> '%s' -> 'values') ORDER BY length(jsonb_array_elements) DESC LIMIT 1)", field, field, key)
		} else {
			orderByExpr = field
		}

		if isDesc {
			orderByExpr = fmt.Sprintf("%s DESC", orderByExpr)
		}
		orderByExprs = append(orderByExprs, orderByExpr)
	}

	if len(orderByExprs) > 0 {
		queryOrderBy += `
		ORDER BY ` + strings.Join(orderByExprs, ", ")
	}
	logging.Infof(ctx, "BuildQuerySort: sort: %s", queryOrderBy)

	return queryOrderBy, nil
}
