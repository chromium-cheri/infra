// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package dataframe provides a data structure and methods for representing
// and manipulating tabular data.
package dataframe

import (
	"fmt"
)

// DataFrame represents a table with arbitrary columns.
// It allows for storing and retrieving rows of data with
// arbitrary columns. It's designed to be used as an internal data
// representation within a larger data processing system.
type DataFrame interface {
	// AddRow adds a Row to the data frame.
	AddRow(Row) error
	// GetRow retrieves a row from the DataFrame by its index.
	GetRow(index int) (map[string]any, error)
	// GetValue retrieves a value from a specific cell in the DataFrame.
	GetValue(rowIndex int, columnName string) (any, error)
	// IterateRows iterates over each row in the DataFrame, applying the provided
	// callback function.
	IterateRows(callback func(row map[string]any))
	// DropColumn removes a column from the DataFrame.
	DropColumn(columnName string)
}

type Row interface {
	GetValue(columnName string) (any, error)
}

type FlatTable struct {
	Columns []string
	Rows    []SimpleRow
}

// SimpleRow represents a single row in a table
type SimpleRow map[string]any

// NewFlatTable creates a new flat tble with specified column names.
func NewFlatTable(columns []string) *FlatTable {
	return &FlatTable{
		Columns: columns,
		Rows:    []SimpleRow{},
	}
}

// AddRow adds a new row to the DataFrame.
func (t *FlatTable) AddRow(row map[string]any) error {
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
func (t *FlatTable) GetRow(index int) (map[string]any, error) {
	if index < 0 || index >= len(t.Rows) {
		return nil, fmt.Errorf("index out of range")
	}
	return t.Rows[index], nil
}

// GetValue retrieves a value from a row and column.
func (t *FlatTable) GetValue(rowIndex int, columnName string) (any, error) {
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

// IterateRows iterates over all rows in the DataFrame.
func (t *FlatTable) IterateRows(callback func(row map[string]any)) {
	for _, row := range t.Rows {
		callback(row)
	}
}

// GetValue retrieves a value from a Row by column name.
func (row SimpleRow) GetValue(columnName string) (any, error) {
	value, ok := row[columnName]
	if !ok {
		return nil, fmt.Errorf("column '%s' not found in row", columnName)
	}
	return value, nil
}

// DropColumn removes a specified column from the FlatTable.
func (t *FlatTable) DropColumn(columnName string) {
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
