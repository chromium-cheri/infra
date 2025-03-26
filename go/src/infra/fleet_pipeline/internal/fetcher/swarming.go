package fetcher

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"reflect"

	"go.chromium.org/infra/fleet_pipeline/internal/pipelinedata"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server/auth"
	swarmingpb "go.chromium.org/luci/swarming/proto/api_v2"
)

// Swarming struct
type Swarming struct {
	client  swarmingpb.BotsClient
	host    string
	filters map[string]string
	fields  []string
	options *prpc.Options
}

// NewSwarming Constructor
func NewSwarming(host string, filters map[string]string, fields []string, options *prpc.Options) *Swarming {
	return &Swarming{
		host:    host,
		filters: filters,
		fields:  fields,
		options: options,
	}
}

// Initialize the Swarming client
func (s *Swarming) initClient(ctx context.Context) error {
	t, err := auth.GetRPCTransport(ctx, auth.AsSelf, auth.WithScopes(auth.CloudOAuthScopes...))
	if err != nil {
		return fmt.Errorf("Swarming init client: %s", err)
	}
	prpcClient := prpc.Client{
		C: &http.Client{
			Transport: t,
		},
		Host: "chromium-swarm.appspot.com", // Replace with your service host
	}
	s.client = swarmingpb.NewBotsClient(&prpcClient)
	return nil
}

// Fetch function to get bot data and store in table
func (s *Swarming) Fetch(ctx context.Context) (*pipelinedata.Table, error) {
	if s.client == nil {
		err := s.initClient(ctx)
		if err != nil {
			return nil, err
		}
	}

	// Construct the ListBotsRequest
	req := &swarmingpb.BotsRequest{}

	// Build dimensions and set special fields
	var stringListPairs []*swarmingpb.StringPair
	for key, value := range s.filters {
		switch key {
		case "isDead":
			req.IsDead = swarmingpb.NullableBool(swarmingpb.NullableBool_value[value])
		case "quarantined":
			req.Quarantined = swarmingpb.NullableBool(swarmingpb.NullableBool_value[value])
		default:
			stringListPairs = append(stringListPairs, &swarmingpb.StringPair{
				Key:   key,
				Value: value,
			})
		}
	}
	req.Dimensions = stringListPairs

	table := &pipelinedata.Table{
		Columns: s.fields,
	}

	var resp *swarmingpb.BotInfoListResponse
	var err error
	for {
		resp, err = s.client.ListBots(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("failed to list bots: %w", err)
		}
		if err := appendBotsToTable(s.fields, resp, table); err != nil {
			return nil, fmt.Errorf("Swarming fetch (%s): %w", s.host, err)
		}
		if c := resp.GetCursor(); c != "" {
			req.Cursor = c
			continue
		}
		break
	}
	log.Printf("Swarming fetcher %#v fetched %d rows", s, len(table.Rows))
	return table, nil
}

func appendBotsToTable(requestedField []string, resp *swarmingpb.BotInfoListResponse, table *pipelinedata.Table) error {
	for _, bot := range resp.Items {
		row := make(pipelinedata.PipelineTableRow)

		// Use reflection to iterate over the fields in the bot struct
		val := reflect.ValueOf(*bot)
		for i := 0; i < val.NumField(); i++ {
			field := val.Type().Field(i)
			fieldName := field.Name
			// Check if the field is in the desired fields slice
			if isFieldRequested(requestedField, fieldName) {
				fieldValue := val.Field(i).Interface()
				// Handle different types of field values
				switch v := fieldValue.(type) {
				case bool, string, int:
					row[fieldName] = v
				case *string:
					if v != nil {
						row[fieldName] = *v
					}
				case []string:
					if len(v) > 0 {
						row[fieldName] = v
					}
				case []*swarmingpb.StringListPair:
					if len(v) > 0 {
						// Convert StringListPair to a map for easier access
						dimensionMap := make(map[string]string)
						for _, pair := range v {
							if len(pair.Value) > 0 {
								dimensionMap[pair.Key] = pair.Value[0]
							} else {
								dimensionMap[pair.Key] = ""
							}
						}
						row[fieldName] = dimensionMap
					}

				default:
					// Log unsupported types
					return fmt.Errorf("unsupported type: %T for field %s", v, fieldName)
				}
			}
		}
		table.Rows = append(table.Rows, row)
	}
	return nil
}
func isFieldRequested(fields []string, fieldName string) bool {
	for _, field := range fields {
		if field == fieldName {
			return true
		}
	}
	return false
}
