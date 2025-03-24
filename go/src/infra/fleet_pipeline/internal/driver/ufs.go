// internal/driver/driver.go
package driver

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"go.chromium.org/infra/fleet_pipeline/internal/pipelinedata"
	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models"
	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
	ufsUtil "go.chromium.org/infra/unifiedfleet/app/util"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server/auth"
	"google.golang.org/genproto/protobuf/field_mask"
	"google.golang.org/grpc/metadata"
)

const (
	devInstance  = "staging.ufs.api.cr.dev"
	prodInstance = "ufs.api.cr.dev"
)

// Driver defines the interface for data drivers.
type Driver interface {
	Drive(ctx context.Context, table *pipelinedata.Table) error
}

// UFS implements the Driver interface for the Unified Fleet System.
type UFS struct {
	client         ufsAPI.FleetClient
	namespace      string
	requestBuilder func(string) resourceUpdateReq
	resourceKey    string
	attributeMap   map[string]string
}

// NewUFS creates a new UFS driver.
func NewUFS(ctx context.Context, dev bool, namespace, resource, resourceKey string, attributeMap map[string]string) (*UFS, error) {
	c, err := newUFSClient(ctx, dev)
	if err != nil {
		return nil, fmt.Errorf("new ufs driver: %w", err)
	}
	u := &UFS{
		client:       c,
		namespace:    namespace,
		resourceKey:  resourceKey,
		attributeMap: attributeMap,
	}
	switch resource {
	case "machinelse", "dut", "labstation", "host":
		u.requestBuilder = newMachineLSERequest
	}
	log.Printf("Driver: New UFS %#v", u)
	return u, nil
}

type resourceUpdateReq interface {
	amend(string, interface{}) error
	fire(context.Context, ufsAPI.FleetClient) (interface{}, error)
}

type machineLSEUpdateReq struct {
	req *ufsAPI.UpdateMachineLSERequest
}

func newMachineLSERequest(name string) resourceUpdateReq {
	lse := &ufspb.MachineLSE{Name: ufsUtil.AddPrefix(ufsUtil.MachineLSECollection, name)}
	req := &ufsAPI.UpdateMachineLSERequest{
		MachineLSE: lse,
		UpdateMask: &field_mask.FieldMask{},
	}
	return &machineLSEUpdateReq{req: req}
}

func (r *machineLSEUpdateReq) amend(attribute string, val interface{}) error {
	switch attribute {
	case "state", "dut_state":
		r.req.MachineLSE.ResourceState = ufsUtil.ToUFSState(val.(string))
		r.req.UpdateMask.Paths = append(r.req.UpdateMask.GetPaths(), "resourceState")
		return nil
	}
	return nil
}

func (r *machineLSEUpdateReq) fire(ctx context.Context, client ufsAPI.FleetClient) (interface{}, error) {
	rsp, err := client.UpdateMachineLSE(ctx, r.req)
	if err != nil {
		return nil, fmt.Errorf("fire update machine lse req (%v): %w", rsp, err)
	}
	return nil, nil
}

// Drive implements the Drive method for UFS.
func (u *UFS) Drive(ctx context.Context, table *pipelinedata.Table) error {
	// Get the update function based on the resource and attributes in the map.
	md := metadata.Pairs(ufsUtil.Namespace, u.namespace)
	ctx = metadata.NewOutgoingContext(ctx, md)

	var multiErr errors.MultiError
	for _, row := range table.Rows {
		fmt.Printf("Processing row: %v\n", row)
		key, err := row.GetValue(u.resourceKey)
		if err != nil {
			return fmt.Errorf("error getting value for column %s: %w", u.resourceKey, err)
		}
		req := u.requestBuilder(key.(string))
		for attribute, colName := range u.attributeMap {
			val, err := row.GetValue(colName)
			if err != nil {
				multiErr = append(multiErr, fmt.Errorf("error getting value for column %s: %w", colName, err))
				continue
			}
			if err := req.amend(attribute, val); err != nil {
				multiErr = append(multiErr, fmt.Errorf("drive ufs row(%v): %w", row, err))
				continue
			}
		}
		rsp, err := req.fire(ctx, u.client)
		if err != nil {
			multiErr = append(multiErr, fmt.Errorf("ufs driver (rsp: %v): %s", rsp, err))
		}
	}

	if len(multiErr) > 0 {
		return errors.Join(multiErr)
	}
	return nil
}
func newUFSClient(ctx context.Context, dev bool) (ufsAPI.FleetClient, error) {
	t, err := auth.GetRPCTransport(ctx, auth.AsSelf, auth.WithScopes(auth.CloudOAuthScopes...))
	if err != nil {
		return nil, fmt.Errorf("newUFSClient: %w", err)
	}
	host := prodInstance
	if dev {
		host = devInstance
	}
	return ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C: &http.Client{
			Transport: t,
		},
		Host: host,
	}), nil
}
