package fetcher

import (
	"context"
	"fmt"
	"log"
	"reflect"
	"strings"

	"go.chromium.org/infra/fleet_pipeline/internal/clients"
	"go.chromium.org/infra/fleet_pipeline/internal/pipelinedata"
	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
	ufsUtil "go.chromium.org/infra/unifiedfleet/app/util"
	"google.golang.org/grpc/metadata"
)

// UFS implements the Driver interface for the Unified Fleet System.
type UFS struct {
	client    ufsAPI.FleetClient
	namespace string
	listReq   resourceListReq
}

// NewUFS creates a new UFS fetcher.
func NewUFS(ctx context.Context, dev bool, namespace, resource string, fields []string) (*UFS, error) {
	c, err := clients.NewUFS(ctx, dev)
	if err != nil {
		return nil, fmt.Errorf("new ufs fetcher: %w", err)
	}
	u := &UFS{
		client:    c,
		namespace: namespace,
	}
	switch resource {
	case "machinelse", "dut", "labstation", "host":
		u.listReq = &machineLSEListReq{
			req:    &ufsAPI.ListMachineLSEsRequest{PageSize: 1000},
			fields: fields,
		}
	}
	log.Printf("Fetcher: New UFS %#v", u)
	return u, nil
}

func (u *UFS) Fetch(ctx context.Context) (*pipelinedata.Table, error) {
	md := metadata.Pairs(ufsUtil.Namespace, u.namespace)
	ctx = metadata.NewOutgoingContext(ctx, md)

	t, err := u.listReq.fire(ctx, u.client)
	if err != nil {
		return nil, fmt.Errorf("UFS fetcher fetch: %w", err)
	}
	log.Printf("UFS fetcher %#v fetched %d rows", u, len(t.Rows))
	log.Printf("The first row: %#v", t.Rows[0])
	return t, nil
}

type resourceListReq interface {
	fire(context.Context, ufsAPI.FleetClient) (*pipelinedata.Table, error)
}

type machineLSEListReq struct {
	req    *ufsAPI.ListMachineLSEsRequest
	fields []string
}

func (r *machineLSEListReq) fire(ctx context.Context, client ufsAPI.FleetClient) (*pipelinedata.Table, error) {
	table := pipelinedata.NewTable(r.fields)
	for {
		rsp, err := client.ListMachineLSEs(ctx, r.req)
		if err != nil {
			return nil, fmt.Errorf("machineLSE list req: %w", err)
		}
		for _, lse := range rsp.GetMachineLSEs() {
			row := make(pipelinedata.PipelineTableRow)
			for _, field := range r.fields {
				val, ok := getNestedField(lse, field)

				// FIXME make removing collection name as an option
				if field == "Name" {
					val = val.(string)[len("machineLSEs/"):]
				}

				if ok {
					row[field] = val
				} else {
					row[field] = nil
				}
			}
			table.Rows = append(table.Rows, row)
		}
		pt := rsp.GetNextPageToken()
		if pt == "" {
			break
		}
		r.req.PageToken = pt
	}
	return table, nil
}

// getNestedField extracts a nested field from a struct using reflection.
func getNestedField(obj interface{}, fieldMask string) (interface{}, bool) {
	val := reflect.ValueOf(obj)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	fields := strings.Split(fieldMask, ".")
	for _, field := range fields {
		if val.Kind() != reflect.Struct {
			return nil, false
		}

		fieldVal := val.FieldByName(field)
		if !fieldVal.IsValid() {
			return nil, false
		}

		val = fieldVal
	}

	return val.Interface(), true
}
