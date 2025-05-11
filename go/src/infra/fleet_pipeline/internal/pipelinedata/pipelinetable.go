// Package pipelinetable provides a data structure and methods for representing
// and manipulating tabular data.
//
// The PipelineTable struct allows for storing and retrieving rows of data with
// arbitrary columns. It's designed to be used as an internal data
// representation within a larger pipeline system.
package pipelinedata

import (
	"fmt"
)

// Table represents a table with arbitrary columns.
type Table struct {
	Columns []string
	Rows    []PipelineTableRow
}

// PipelineTableRow represents a single row in the PipelineTable.
type PipelineTableRow map[string]interface{}

// NewTable creates a new PipelineTable with specified column names.
func NewTable(columns []string) *Table {
	return &Table{
		Columns: columns,
		Rows:    []PipelineTableRow{},
	}
}

// AddRow adds a new row to the PipelineTable.
func (t *Table) AddRow(row map[string]interface{}) error {
	// Validation: Ensure the row's keys match the table's columns.
	for key := range row {
		found := false
		for _, col := range t.Columns {
			if key == col {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("column '%s' not found in table schema", key)
		}
	}

	t.Rows = append(t.Rows, row)
	return nil
}

// GetRow retrieves a row by index.
func (t *Table) GetRow(index int) (map[string]interface{}, error) {
	if index < 0 || index >= len(t.Rows) {
		return nil, fmt.Errorf("index out of range")
	}
	return t.Rows[index], nil
}

// GetValue retrieves a value from a row and column.
func (t *Table) GetValue(rowIndex int, columnName string) (interface{}, error) {
	row, err := t.GetRow(rowIndex)
	if err != nil {
		return nil, err
	}
	value, ok := row[columnName]
	if !ok {
		return nil, fmt.Errorf("column '%s' not found in row", columnName)
	}
	return value, nil
}

// IterateRows iterates over all rows in the PipelineTable.
func (t *Table) IterateRows(callback func(row map[string]interface{})) {
	for _, row := range t.Rows {
		callback(row)
	}
}

// GetValue retrieves a value from a PipelineTableRow by column name.
func (row PipelineTableRow) GetValue(columnName string) (interface{}, error) {
	value, ok := row[columnName]
	if !ok {
		return nil, fmt.Errorf("column '%s' not found in row", columnName)
	}
	return value, nil
}

func (t *Table) DropColumn(columnName string) {
	if t == nil {
		return
	}

	// Find the index of the column to drop
	columnIndex := -1
	for i, col := range t.Columns {
		if col == columnName {
			columnIndex = i
			break
		}
	}

	// If the column doesn't exist, do nothing
	if columnIndex == -1 {
		return
	}

	// Remove the column from the Columns slice
	t.Columns = append(t.Columns[:columnIndex], t.Columns[columnIndex+1:]...)

	// Remove the column from each row
	for _, row := range t.Rows {
		delete(row, columnName)
	}
}
