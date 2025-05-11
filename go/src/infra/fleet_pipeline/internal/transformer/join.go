package transformer

import (
	"fmt"
	"log"

	"go.chromium.org/infra/fleet_pipeline/internal/pipelinedata"
)

// JoinType represents the type of join operation.
type JoinType int

const (
	InnerJoin JoinType = iota
	LeftJoin
	RightJoin
	CrossJoin
	LeftExclusiveJoin // Added LeftExclusiveJoin
)

// String returns the string representation of a JoinType.
func (jt JoinType) String() string {
	switch jt {
	case InnerJoin:
		return "inner"
	case LeftJoin:
		return "left"
	case RightJoin:
		return "right"
	case CrossJoin:
		return "cross"
	case LeftExclusiveJoin: // Added LeftExclusiveJoin case
		return "left_exclusive"
	default:
		return "unknown"
	}
}

// Join performs a join operation on two tables.
func Join(joinType JoinType, left *pipelinedata.Table, right *pipelinedata.Table, joinColumnsLeft string, joinColumnsRight string) *pipelinedata.Table {
	log.Printf("Join %s tables", joinType)
	newColumns := combineAndUniqueColumns(left.Columns, right.Columns)
	resultTable := pipelinedata.NewTable(newColumns)

	for _, leftRow := range left.Rows {
		hasMatch := false // Flag to track if a match was found for LeftExclusiveJoin
		for _, rightRow := range right.Rows {
			if shouldJoin(joinType, leftRow, rightRow, joinColumnsLeft, joinColumnsRight) {
				newRow := combineRows(leftRow, rightRow, left.Columns, right.Columns)
				if joinType != LeftExclusiveJoin {
					resultTable.AddRow(newRow)
				}
				hasMatch = true
			}
		}
		if joinType == LeftJoin {
			if !hasMatchingRow(leftRow, right, joinColumnsLeft, joinColumnsRight) {
				newRow := combineRows(leftRow, nil, left.Columns, nil)
				resultTable.AddRow(newRow)
			}
		}
		if joinType == LeftExclusiveJoin {
			if !hasMatch {
				newRow := combineRows(leftRow, nil, left.Columns, nil)
				resultTable.AddRow(newRow)
			}
		}
	}

	if joinType == RightJoin {
		for _, rightRow := range right.Rows {
			if !hasMatchingRow(rightRow, left, joinColumnsRight, joinColumnsLeft) {
				newRow := combineRows(nil, rightRow, nil, right.Columns)
				resultTable.AddRow(newRow)
			}
		}
	}

	return resultTable
}

// combineAndUniqueColumns combines two slices of strings and returns a unique slice.
func combineAndUniqueColumns(cols1, cols2 []string) []string {
	newColumns := append(cols1, cols2...)
	newColumnsMap := make(map[string]bool)
	uniqueNewColumns := []string{}

	for _, col := range newColumns {
		if !newColumnsMap[col] {
			newColumnsMap[col] = true
			uniqueNewColumns = append(uniqueNewColumns, col)
		}
	}
	return uniqueNewColumns
}

// shouldJoin determines if two rows should be joined based on the join type and join columns.
func shouldJoin(joinType JoinType, leftRow, rightRow pipelinedata.PipelineTableRow, joinColumnsLeft, joinColumnsRight string) bool {
	leftVal, leftOk := leftRow[joinColumnsLeft]
	rightVal, rightOk := rightRow[joinColumnsRight]

	if joinType == CrossJoin {
		return true
	}

	if leftOk && rightOk && leftVal == rightVal {
		return true
	}

	if joinType == LeftJoin && leftOk && !rightOk {
		return false
	}

	if joinType == RightJoin && !leftOk && rightOk {
		return false
	}

	return false
}

// combineRows combines two rows into a new row.
func combineRows(leftRow, rightRow pipelinedata.PipelineTableRow, leftCols, rightCols []string) pipelinedata.PipelineTableRow {
	newRow := make(pipelinedata.PipelineTableRow)

	if leftRow != nil {
		for _, col := range leftCols {
			newRow[col] = leftRow[col]
		}
	}

	if rightRow != nil {
		for _, col := range rightCols {
			newRow[col] = rightRow[col]
		}
	}

	return newRow
}

// hasMatchingRow checks if a row has a matching row in the other table based on join columns.
func hasMatchingRow(row pipelinedata.PipelineTableRow, otherTable *pipelinedata.Table, rowJoinCol, otherJoinCol string) bool {
	rowVal, rowOk := row[rowJoinCol]
	if !rowOk {
		return false
	}
	for _, otherRow := range otherTable.Rows {
		otherVal, otherOk := otherRow[otherJoinCol]
		if otherOk && rowVal == otherVal {
			return true
		}
	}
	return false
}

// PrintTable prints the table.
func PrintTable(t *pipelinedata.Table) {
	for _, col := range t.Columns {
		fmt.Print(col, "\t")
	}
	fmt.Println()

	for _, row := range t.Rows {
		for _, col := range t.Columns {
			val, ok := row[col]
			if ok {
				fmt.Print(val, "\t")
			} else {
				fmt.Print("NULL\t")
			}
		}
		fmt.Println()
	}
}
