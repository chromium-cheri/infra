package main

import (
	"context"
	"fmt"

	"go.chromium.org/infra/fleet_pipeline/config"
	"go.chromium.org/infra/fleet_pipeline/internal/pipelinedata"
	"go.chromium.org/infra/fleet_pipeline/internal/transformer"
)

// processTransformers applies a sequence of transformers to a table.
func processTransformers(ctx context.Context, pipelineName string, transformers []*config.Transformer, table *pipelinedata.Table) (*pipelinedata.Table, error) {
	currentTable := table // Start with the initial table
	for _, transformer := range transformers {
		select {
		case <-ctx.Done():
			return nil, ctx.Err() // Return if context is cancelled.
		default:
			fmt.Printf("Pipeline: %s, Transformer: %s\n", pipelineName, transformer)
			newTable, err := applyTransformer(ctx, transformer, currentTable)
			if err != nil {
				return nil, fmt.Errorf("pipeline: %s, transformer: %s, error: %w", pipelineName, transformer, err)
			}
			currentTable = newTable // Update the current table
		}
	}
	return currentTable, nil
}

// applyTransformer applies a single transformer to a table.
func applyTransformer(ctx context.Context, transformer *config.Transformer, table *pipelinedata.Table) (*pipelinedata.Table, error) {
	switch t := transformer.Transformer.(type) {
	case *config.Transformer_GroupBy:
		return applyGroupBy(ctx, t.GroupBy, table)
	case *config.Transformer_Limit:
		return applyLimit(ctx, t.Limit, table)
	case *config.Transformer_Join:
		return applyJoin(ctx, t.Join, table)
	case *config.Transformer_Filter:
		return applyFilter(ctx, t.Filter, table)
	case *config.Transformer_Case:
		return applyCase(ctx, t.Case, table)
	default:
		return nil, fmt.Errorf("unknown transformer type")
	}
}

// Placeholder functions for each transformer type, now returning a *Table.
func applyGroupBy(ctx context.Context, groupBy *config.GroupBy, table *pipelinedata.Table) (*pipelinedata.Table, error) {
	fmt.Println("Applying GroupBy:", groupBy)
	// Implement GroupBy logic here and modify the input table.
	// Example: Modify the input table directly.
	return table, nil
}

func applyLimit(ctx context.Context, limit int64, table *pipelinedata.Table) (*pipelinedata.Table, error) {
	fmt.Println("Applying Limit:", limit)
	// Implement Limit logic here and modify the input table.
	// Example: Modify the input table directly.
	return table, nil
}

func applyJoin(ctx context.Context, join *config.Join, table *pipelinedata.Table) (*pipelinedata.Table, error) {
	fmt.Println("Applying Join:", join)
	rightFetcher, err := createFetcher(ctx, "", join.GetRight())
	if err != nil {
		return nil, fmt.Errorf("apply join: %s", err)
	}
	if rightFetcher == nil {
		return nil, nil
	}

	rightTable, err := rightFetcher.Fetch(ctx)
	if err != nil {
		return nil, fmt.Errorf("apply join: %s", err)
	}
	newTable := transformer.Join(transformer.JoinType(join.GetType()), table, rightTable, join.GetLeftKey(), join.GetRightKey())
	return newTable, nil
}

func applyFilter(ctx context.Context, filter *config.Filter, table *pipelinedata.Table) (*pipelinedata.Table, error) {
	fmt.Println("Applying Filter:", filter)
	// Implement Filter logic here and modify the input table.
	// Example: Modify the input table directly.
	return table, nil
}

func applyCase(ctx context.Context, caseCfg *config.Case, table *pipelinedata.Table) (*pipelinedata.Table, error) {
	var elseVal interface{}
	switch v := caseCfg.Else.(type) {
	case *config.Case_ElseBool:
		elseVal = v.ElseBool
	case *config.Case_ElseStr:
		elseVal = v.ElseStr
	default:
		return nil, fmt.Errorf("apply transformer.Case: unsupport type of else value: %v", v)
	}
	t, err := transformer.Case(table, caseCfg.NewField, caseCfg.When, elseVal, caseCfg.KeepOld)
	if err != nil {
		return nil, fmt.Errorf("apply transfomer.Case: %w", err)
	}
	return t, nil
}
