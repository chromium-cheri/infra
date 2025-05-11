package transformer

import (
	"fmt"

	"go.chromium.org/infra/fleet_pipeline/config"
	"go.chromium.org/infra/fleet_pipeline/internal/pipelinedata"
)

func Case(table *pipelinedata.Table, newField string, whens []*config.When, elseVal interface{}, keepOld bool) (*pipelinedata.Table, error) {
	if table == nil {
		return nil, fmt.Errorf("transformer.Case: table is nil")
	}

	// Check if the new column already exists.
	for _, col := range table.Columns {
		if col == newField {
			return nil, fmt.Errorf("transformer.Case: new column '%s' already exists", newField)
		}
	}

	// Create a new table instance
	newTable := &pipelinedata.Table{
		Columns: make([]string, len(table.Columns)),
		Rows:    make([]pipelinedata.PipelineTableRow, len(table.Rows)),
	}

	copy(newTable.Columns, table.Columns)
	newTable.Columns = append(newTable.Columns, newField)

	for i, row := range table.Rows {
		newRow := make(pipelinedata.PipelineTableRow)
		for k, v := range row {
			newRow[k] = v
		}

		newValue := elseVal // Default to elseVal if no match
		foundMatch := false

		for _, when := range whens {
			oldValue, ok := row[when.SourceField]
			if !ok {
				continue // Skip this 'when' if source field is missing
			}

			switch eq := when.Eq.(type) {
			case *config.When_EqStr:
				if oldValue.(string) == eq.EqStr {
					foundMatch = true
				}
			case *config.When_EqBool:
				if oldValue.(bool) == eq.EqBool {
					foundMatch = true
				}
			}

			if foundMatch {
				switch result := when.Result.(type) {
				case *config.When_ResultStr:
					newValue = result.ResultStr
				case *config.When_ResultBool:
					newValue = result.ResultBool
				}
				break // Match found, no need to check other 'whens'
			}
		}

		if newValue != nil {
			newRow[newField] = newValue
		}

		newTable.Rows[i] = newRow
	}

	if !keepOld {
		newColumns := make([]string, 0, len(newTable.Columns))
		sourceFields := make(map[string]bool)
		for _, when := range whens {
			sourceFields[when.SourceField] = true
		}
		for _, col := range newTable.Columns {
			if !sourceFields[col] {
				newColumns = append(newColumns, col)
			}
		}
		newTable.Columns = newColumns

		for _, row := range newTable.Rows {
			for sourceField := range sourceFields {
				delete(row, sourceField)
			}
		}
	}

	return newTable, nil
}
